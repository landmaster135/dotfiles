// mcp_reload talks to the local Codex app-server over its Unix WebSocket.
package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	maxMessageSize = 16 * 1024 * 1024
	requestTimeout = 20 * time.Second
	websocketGUID  = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
)

type appServer struct {
	conn net.Conn
	in   *bufio.Reader
}

type dialFunc func(string) (net.Conn, error)

func dialUnix(path string) (net.Conn, error) {
	return net.DialTimeout("unix", path, requestTimeout)
}

func connect(path string, dial dialFunc) (*appServer, error) {
	conn, err := dial(path)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return nil, errors.New("app-server のソケットへの接続が権限により拒否されました")
		}
		return nil, errors.New("app-server のソケットに接続できません")
	}
	s := &appServer{conn: conn, in: bufio.NewReader(conn)}
	if err := s.handshake(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

func (s *appServer) handshake() error {
	if err := s.conn.SetDeadline(time.Now().Add(requestTimeout)); err != nil {
		return err
	}
	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		return errors.New("WebSocket の初期化に失敗しました")
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)
	request := "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: Upgrade\r\n" +
		"Upgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + key + "\r\n\r\n"
	if err := writeAll(s.conn, []byte(request)); err != nil {
		return errors.New("WebSocket 接続要求に失敗しました")
	}
	var header []byte
	for !bytes.HasSuffix(header, []byte("\r\n\r\n")) {
		b, err := s.in.ReadByte()
		if err != nil {
			return errors.New("WebSocket 接続応答を受信できませんでした")
		}
		header = append(header, b)
		if len(header) > 65536 {
			return errors.New("WebSocket 接続応答が大きすぎます")
		}
	}
	response, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(header)), &http.Request{Method: http.MethodGet})
	if err != nil || response.StatusCode != http.StatusSwitchingProtocols {
		return errors.New("WebSocket 接続を確立できませんでした")
	}
	sum := sha1.Sum([]byte(key + websocketGUID)) // WebSocket handshake interoperability.
	if response.Header.Get("Sec-Websocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		return errors.New("WebSocket 接続応答を検証できませんでした")
	}
	return nil
}

func writeAll(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func (s *appServer) sendFrame(opcode byte, payload []byte) error {
	if len(payload) > maxMessageSize {
		return errors.New("WebSocket メッセージが大きすぎます")
	}
	frame := []byte{0x80 | opcode}
	switch {
	case len(payload) < 126:
		frame = append(frame, 0x80|byte(len(payload)))
	case len(payload) <= 65535:
		frame = append(frame, 0x80|126, byte(len(payload)>>8), byte(len(payload)))
	default:
		frame = append(frame, 0x80|127)
		frame = binary.BigEndian.AppendUint64(frame, uint64(len(payload)))
	}
	mask := make([]byte, 4)
	if _, err := rand.Read(mask); err != nil {
		return errors.New("WebSocket メッセージの準備に失敗しました")
	}
	frame = append(frame, mask...)
	for i, b := range payload {
		frame = append(frame, b^mask[i%len(mask)])
	}
	if err := writeAll(s.conn, frame); err != nil {
		return errors.New("app-server に送信できませんでした")
	}
	return nil
}

func (s *appServer) send(message any) error {
	data, err := json.Marshal(message)
	if err != nil {
		return errors.New("要求を生成できませんでした")
	}
	return s.sendFrame(1, data)
}

func (s *appServer) readFrame() (bool, byte, []byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(s.in, header[:]); err != nil {
		return false, 0, nil, errors.New("app-server の応答を受信できませんでした")
	}
	length := uint64(header[1] & 127)
	switch length {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(s.in, b[:]); err != nil {
			return false, 0, nil, errors.New("WebSocket フレームが不正です")
		}
		length = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(s.in, b[:]); err != nil {
			return false, 0, nil, errors.New("WebSocket フレームが不正です")
		}
		length = binary.BigEndian.Uint64(b[:])
	}
	if length > maxMessageSize {
		return false, 0, nil, errors.New("WebSocket メッセージが大きすぎます")
	}
	var mask [4]byte
	if header[1]&0x80 != 0 {
		if _, err := io.ReadFull(s.in, mask[:]); err != nil {
			return false, 0, nil, errors.New("WebSocket フレームが不正です")
		}
	}
	payload := make([]byte, int(length))
	if _, err := io.ReadFull(s.in, payload); err != nil {
		return false, 0, nil, errors.New("WebSocket フレームが不正です")
	}
	if header[1]&0x80 != 0 {
		for i := range payload {
			payload[i] ^= mask[i%len(mask)]
		}
	}
	return header[0]&0x80 != 0, header[0] & 15, payload, nil
}

func (s *appServer) receive(id int) (json.RawMessage, error) {
	deadline := time.Now().Add(requestTimeout)
	if err := s.conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	var message []byte
	active := false
	for time.Now().Before(deadline) {
		final, opcode, payload, err := s.readFrame()
		if err != nil {
			return nil, err
		}
		switch opcode {
		case 8:
			return nil, errors.New("app-server が接続を閉じました")
		case 9:
			if err := s.sendFrame(10, payload); err != nil {
				return nil, err
			}
			continue
		case 10:
			continue
		case 1:
			if active {
				return nil, errors.New("WebSocket メッセージが不正です")
			}
			active = true
		case 0:
			if !active {
				return nil, errors.New("WebSocket メッセージが不正です")
			}
		default:
			return nil, errors.New("未対応の WebSocket メッセージです")
		}
		if len(message)+len(payload) > maxMessageSize {
			return nil, errors.New("WebSocket メッセージが大きすぎます")
		}
		message = append(message, payload...)
		if !final {
			continue
		}
		var response struct {
			ID     json.RawMessage `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal(message, &response); err != nil {
			return nil, errors.New("app-server の応答が不正です")
		}
		message, active = nil, false
		var responseID int
		if err := json.Unmarshal(response.ID, &responseID); err != nil || responseID != id {
			continue
		}
		if response.Error != nil {
			return nil, errors.New("app-server が要求を拒否しました")
		}
		if response.Result == nil {
			return nil, errors.New("app-server の応答に結果がありません")
		}
		return response.Result, nil
	}
	return nil, errors.New("app-server の応答がタイムアウトしました")
}

func (s *appServer) request(id int, method string, params any) (json.RawMessage, error) {
	if err := s.conn.SetDeadline(time.Now().Add(requestTimeout)); err != nil {
		return nil, err
	}
	message := map[string]any{"id": id, "method": method}
	if params != nil {
		message["params"] = params
	}
	if err := s.send(message); err != nil {
		return nil, err
	}
	return s.receive(id)
}

type serverStatus struct {
	Name          string          `json:"name"`
	EnvironmentID *string         `json:"environmentId"`
	RuntimeStatus string          `json:"runtimeStatus"`
	Tools         json.RawMessage `json:"tools"`
}

func toolNames(raw json.RawMessage) ([]string, error) {
	var entries map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err == nil && entries != nil {
		names := make([]string, 0, len(entries))
		for name := range entries {
			names = append(names, name)
		}
		sort.Strings(names)
		return names, nil
	}
	var entriesList []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &entriesList); err != nil || entriesList == nil {
		return nil, errors.New("ツール一覧の形式が不正です")
	}
	names := make([]string, 0, len(entriesList))
	for _, entry := range entriesList {
		names = append(names, entry.Name)
	}
	sort.Strings(names)
	return names, nil
}

func (s *appServer) status(threadID, serverName, tool, environmentID string, out io.Writer) error {
	params := map[string]any{"threadId": threadID, "detail": "toolsAndAuthOnly", "limit": 100}
	if serverName != "" {
		params["serverName"] = serverName
	}
	if environmentID != "" {
		params["environmentId"] = environmentID
	}
	seen := make(map[string]bool)
	matches := 0
	serverMatches := 0
	connected := false
	for page := 0; page < 100; page++ {
		data, err := s.request(page+2, "mcpServerStatus/list", params)
		if err != nil {
			return err
		}
		var result struct {
			Data       []serverStatus `json:"data"`
			NextCursor string         `json:"nextCursor"`
		}
		if err := json.Unmarshal(data, &result); err != nil || result.Data == nil {
			return errors.New("サーバー一覧の応答が不正です")
		}
		for _, item := range result.Data {
			names, err := toolNames(item.Tools)
			if err != nil {
				return err
			}
			state := item.RuntimeStatus
			switch state {
			case "notStarted", "starting", "connected", "authenticationRequired", "failed", "cancelled", "disabled":
			default:
				state = "unknown"
			}
			line := struct {
				Server        string   `json:"server"`
				EnvironmentID *string  `json:"environmentId"`
				Status        string   `json:"status"`
				Tools         []string `json:"tools"`
			}{item.Name, item.EnvironmentID, state, names}
			if err := json.NewEncoder(out).Encode(line); err != nil {
				return errors.New("一覧を出力できませんでした")
			}
			envMatches := environmentID == "" || (item.EnvironmentID != nil && *item.EnvironmentID == environmentID)
			if item.Name == serverName && envMatches {
				serverMatches++
				for _, name := range names {
					if tool == "" || name == tool {
						matches++
						connected = state == "connected"
						break
					}
				}
				if len(names) == 0 && tool == "" {
					matches++
					connected = state == "connected"
				}
			}
		}
		if result.NextCursor == "" {
			if serverName != "" && matches == 0 {
				return errors.New("指定されたサーバーまたはツールは一覧で確認できませんでした")
			}
			if serverMatches > 1 {
				return errors.New("同名サーバーが複数あるため環境を指定してください")
			}
			if serverName != "" && !connected {
				return errors.New("サーバーの接続状態は確認できませんでした")
			}
			return nil
		}
		if seen[result.NextCursor] {
			return errors.New("サーバー一覧のページ送りが繰り返されました")
		}
		seen[result.NextCursor] = true
		params["cursor"] = result.NextCursor
	}
	return errors.New("サーバー一覧のページ数が上限を超えました")
}

func run(args []string, getenv func(string) string, dial dialFunc, out io.Writer) error {
	root := flag.NewFlagSet("mcp_reload", flag.ContinueOnError)
	root.SetOutput(out)
	socketPath := root.String("socket", "", "app-server control socket")
	if err := root.Parse(args); errors.Is(err, flag.ErrHelp) {
		return nil
	} else if err != nil || root.NArg() == 0 {
		return errors.New("使い方: mcp_reload [--socket PATH] reload|status [options]")
	}
	command, rest := root.Arg(0), root.Args()[1:]
	statusFlags := flag.NewFlagSet("status", flag.ContinueOnError)
	statusFlags.SetOutput(out)
	threadID := statusFlags.String("thread-id", getenv("CODEX_THREAD_ID"), "thread ID")
	serverName := statusFlags.String("server", "", "MCP server")
	tool := statusFlags.String("tool", "", "MCP tool")
	environmentID := statusFlags.String("environment-id", "", "environment ID")
	switch command {
	case "reload":
		if len(rest) != 0 {
			return errors.New("reload に追加引数は指定できません")
		}
	case "status":
		if err := statusFlags.Parse(rest); errors.Is(err, flag.ErrHelp) {
			return nil
		} else if err != nil || statusFlags.NArg() != 0 {
			return errors.New("status の引数が不正です")
		}
		if *threadID == "" {
			return errors.New("CODEX_THREAD_ID または --thread-id が必要です")
		}
		if (*tool != "" || *environmentID != "") && *serverName == "" {
			return errors.New("--tool と --environment-id の指定には --server が必要です")
		}
	default:
		return errors.New("使い方: mcp_reload [--socket PATH] reload|status [options]")
	}
	if *socketPath == "" {
		home := getenv("CODEX_HOME")
		if home == "" || home == "~" || strings.HasPrefix(home, "~/") {
			userHome, err := os.UserHomeDir()
			if err != nil {
				return errors.New("ホームディレクトリを特定できません")
			}
			switch {
			case home == "":
				home = filepath.Join(userHome, ".codex")
			case home == "~":
				home = userHome
			default:
				home = filepath.Join(userHome, home[2:])
			}
		}
		*socketPath = filepath.Join(home, "app-server-control", "app-server-control.sock")
	}
	server, err := connect(*socketPath, dial)
	if err != nil {
		return err
	}
	defer server.conn.Close()
	if _, err := server.request(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "mcp-reload", "version": "1"}, "capabilities": map[string]bool{"experimentalApi": true}}); err != nil {
		return err
	}
	if err := server.send(map[string]any{"method": "initialized", "params": map[string]any{}}); err != nil {
		return err
	}
	if command == "reload" {
		data, err := server.request(2, "config/mcpServer/reload", nil)
		if err != nil {
			return err
		}
		var result map[string]json.RawMessage
		if err := json.Unmarshal(data, &result); err != nil || result == nil || len(result) != 0 {
			return errors.New("再読込の応答が不正です")
		}
		_, err = fmt.Fprintln(out, "再読込を受け付けました。対象スレッドを開き直してから確認してください。")
		return err
	}
	return server.status(*threadID, *serverName, *tool, *environmentID, out)
}

func main() {
	if err := run(os.Args[1:], os.Getenv, dialUnix, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "app-server の操作に失敗しました:", err)
		os.Exit(1)
	}
}
