package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

type fakeServer struct {
	state         string
	environmentID any
	missingTool   bool
	reloadResult  any
	reloadSet     bool
	reloadError   bool
	statusReplies []any
	statusCalls   int
	requests      []map[string]any
	done          chan error
}

func (f *fakeServer) dial(_ string) (net.Conn, error) {
	client, server := net.Pipe()
	f.done = make(chan error, 1)
	go func() { f.done <- f.serve(server) }()
	return client, nil
}

func (f *fakeServer) serve(conn net.Conn) error {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	req, err := http.ReadRequest(reader)
	if err != nil {
		return err
	}
	key := req.Header.Get("Sec-Websocket-Key")
	sum := sha1.Sum([]byte(key + websocketGUID))
	if _, err := fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:])); err != nil {
		return err
	}
	for {
		payload, err := readClientFrame(reader)
		if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		var request map[string]any
		if err := json.Unmarshal(payload, &request); err != nil {
			return err
		}
		f.requests = append(f.requests, request)
		id, exists := request["id"]
		if !exists {
			continue
		}
		response := map[string]any{"id": id, "result": map[string]any{}}
		switch request["method"] {
		case "config/mcpServer/reload":
			if f.reloadError {
				response = map[string]any{"id": id, "error": map[string]any{"message": "secret-value"}}
			} else if f.reloadSet {
				response["result"] = f.reloadResult
			}
		case "mcpServerStatus/list":
			if len(f.statusReplies) > 0 {
				index := f.statusCalls
				if index >= len(f.statusReplies) {
					index = len(f.statusReplies) - 1
				}
				response["result"] = f.statusReplies[index]
				f.statusCalls++
			} else {
				tools := map[string]any{"list_issues": map[string]any{}}
				if !f.missingTool {
					tools["check_connection"] = map[string]any{}
				}
				response["result"] = map[string]any{"data": []any{map[string]any{"name": "forgejo", "environmentId": f.environmentID, "runtimeStatus": f.state, "tools": tools}}, "nextCursor": nil}
			}
		}
		data, err := json.Marshal(response)
		if err != nil {
			return err
		}
		if err := sendServerFrame(conn, data); err != nil {
			return err
		}
	}
}

func readClientFrame(r io.Reader) ([]byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	if header[0] != 0x81 || header[1]&0x80 == 0 {
		return nil, errors.New("expected masked text frame")
	}
	length := uint64(header[1] & 127)
	if length == 126 {
		var b [2]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, err
		}
		length = uint64(binary.BigEndian.Uint16(b[:]))
	} else if length == 127 {
		var b [8]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return nil, err
		}
		length = binary.BigEndian.Uint64(b[:])
	}
	if length > maxMessageSize {
		return nil, errors.New("frame too large")
	}
	var mask [4]byte
	if _, err := io.ReadFull(r, mask[:]); err != nil {
		return nil, err
	}
	data := make([]byte, int(length))
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}
	for i := range data {
		data[i] ^= mask[i%4]
	}
	return data, nil
}

func sendServerFrame(w io.Writer, payload []byte) error {
	return sendServerFrameWithOpcode(w, true, 1, payload)
}

func sendServerFrameWithOpcode(w io.Writer, final bool, opcode byte, payload []byte) error {
	first := opcode
	if final {
		first |= 0x80
	}
	header := []byte{first}
	if len(payload) < 126 {
		header = append(header, byte(len(payload)))
	} else {
		header = append(header, 126, byte(len(payload)>>8), byte(len(payload)))
	}
	return writeAll(w, append(header, payload...))
}

func execute(t *testing.T, server *fakeServer, args ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	getenv := func(key string) string {
		if key == "CODEX_THREAD_ID" {
			return "thread-123"
		}
		return ""
	}
	err := run(args, getenv, server.dial, &output)
	if server.done != nil {
		if serverErr := <-server.done; serverErr != nil {
			t.Fatalf("fake app-server: %v", serverErr)
		}
	}
	return output.String(), err
}

func TestAppServer_Reload_Normal(t *testing.T) {
	server := &fakeServer{}
	output, err := execute(t, server, "reload")
	if err != nil || !strings.Contains(output, "開き直して") {
		t.Fatalf("output = %q, err = %v", output, err)
	}
	if len(server.requests) != 3 || server.requests[2]["method"] != "config/mcpServer/reload" {
		t.Fatalf("requests = %#v", server.requests)
	}
}

func TestAppServer_Status_Normal(t *testing.T) {
	server := &fakeServer{state: "connected", environmentID: "env-1"}
	output, err := execute(t, server, "status", "--server", "forgejo", "--tool", "check_connection", "--environment-id", "env-1")
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Server        string   `json:"server"`
		EnvironmentID string   `json:"environmentId"`
		Status        string   `json:"status"`
		Tools         []string `json:"tools"`
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatal(err)
	}
	if result.Server != "forgejo" || result.EnvironmentID != "env-1" || result.Status != "connected" || len(result.Tools) != 2 || result.Tools[0] != "check_connection" {
		t.Fatalf("result = %#v", result)
	}
	params := server.requests[2]["params"].(map[string]any)
	if params["threadId"] != "thread-123" || params["serverName"] != "forgejo" || params["environmentId"] != "env-1" {
		t.Fatalf("params = %#v", params)
	}
}

func TestAppServer_Status_Invalid(t *testing.T) {
	for _, tc := range []struct {
		name   string
		server fakeServer
		args   []string
	}{
		{"missing tool", fakeServer{state: "connected", missingTool: true}, []string{"status", "--server", "forgejo", "--tool", "check_connection"}},
		{"wrong environment", fakeServer{state: "connected", environmentID: "env-1"}, []string{"status", "--server", "forgejo", "--environment-id", "env-2"}},
		{"failed", fakeServer{state: "failed"}, []string{"status", "--server", "forgejo"}},
		{"unknown", fakeServer{}, []string{"status", "--server", "forgejo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := execute(t, &tc.server, tc.args...); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestAppServer_Reload_Invalid(t *testing.T) {
	for _, server := range []*fakeServer{{reloadError: true}, {reloadSet: true, reloadResult: "invalid"}, {reloadSet: true}} {
		output, err := execute(t, server, "reload")
		if err == nil || strings.Contains(err.Error(), "secret-value") || strings.Contains(output, "受け付けました") {
			t.Fatalf("output = %q, err = %v", output, err)
		}
	}
}

func TestRun_Arguments(t *testing.T) {
	for _, args := range [][]string{{}, {"status", "--tool", "name"}, {"status", "--environment-id", "env"}, {"reload", "extra"}} {
		var output bytes.Buffer
		err := run(args, func(string) string { return "" }, func(string) (net.Conn, error) {
			t.Fatal("invalid arguments must not connect")
			return nil, nil
		}, &output)
		if err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestRun_ConnectionErrorDoesNotLeakDetails(t *testing.T) {
	var output bytes.Buffer
	err := run([]string{"reload"}, func(string) string { return "" }, func(string) (net.Conn, error) {
		return nil, errors.New("sensitive connection details")
	}, &output)
	if err == nil || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("err = %v", err)
	}
}

func TestAppServer_Handshake_Invalid(t *testing.T) {
	client, peer := net.Pipe()
	done := make(chan error, 1)
	go func() {
		defer peer.Close()
		if _, err := http.ReadRequest(bufio.NewReader(peer)); err != nil {
			done <- err
			return
		}
		_, err := io.WriteString(peer, "HTTP/1.1 101 Switching Protocols\r\nSec-WebSocket-Accept: invalid\r\n\r\n")
		done <- err
	}()
	_, err := connect("unused", func(string) (net.Conn, error) { return client, nil })
	if err == nil {
		t.Fatal("invalid WebSocket handshake was accepted")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestAppServer_Receive_FragmentedAndNotification(t *testing.T) {
	client, peer := net.Pipe()
	defer client.Close()
	done := make(chan error, 1)
	go func() {
		defer peer.Close()
		for _, frame := range []struct {
			final   bool
			opcode  byte
			payload string
		}{
			{true, 1, `{"method":"notice"}`},
			{false, 1, `{"id":2,"result":`},
			{true, 0, `{"ok":true}}`},
		} {
			if err := sendServerFrameWithOpcode(peer, frame.final, frame.opcode, []byte(frame.payload)); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	server := &appServer{conn: client, in: bufio.NewReader(client)}
	result, err := server.receive(2)
	if err != nil || string(result) != `{"ok":true}` {
		t.Fatalf("result = %s, err = %v", result, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestAppServer_Receive_Ping(t *testing.T) {
	client, peer := net.Pipe()
	defer client.Close()
	done := make(chan error, 1)
	go func() {
		defer peer.Close()
		payload := []byte("ping")
		if err := sendServerFrameWithOpcode(peer, true, 9, payload); err != nil {
			done <- err
			return
		}
		var header [2]byte
		if _, err := io.ReadFull(peer, header[:]); err != nil {
			done <- err
			return
		}
		if header[0] != 0x8a || header[1] != 0x80|byte(len(payload)) {
			done <- errors.New("invalid pong frame")
			return
		}
		var mask [4]byte
		if _, err := io.ReadFull(peer, mask[:]); err != nil {
			done <- err
			return
		}
		pong := make([]byte, len(payload))
		if _, err := io.ReadFull(peer, pong); err != nil {
			done <- err
			return
		}
		for i := range pong {
			pong[i] ^= mask[i%len(mask)]
		}
		if !bytes.Equal(pong, payload) {
			done <- errors.New("pong payload differs")
			return
		}
		done <- sendServerFrame(peer, []byte(`{"id":2,"result":{}}`))
	}()
	server := &appServer{conn: client, in: bufio.NewReader(client)}
	result, err := server.receive(2)
	if err != nil || string(result) != `{}` {
		t.Fatalf("result = %s, err = %v", result, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestAppServer_Status_Pagination(t *testing.T) {
	entry := map[string]any{"name": "forgejo", "runtimeStatus": "connected", "tools": map[string]any{"check_connection": map[string]any{}}}
	server := &fakeServer{statusReplies: []any{
		map[string]any{"data": []any{}, "nextCursor": "next"},
		map[string]any{"data": []any{entry}, "nextCursor": nil},
	}}
	output, err := execute(t, server, "status", "--server", "forgejo", "--tool", "check_connection")
	if err != nil || !strings.Contains(output, "check_connection") || server.statusCalls != 2 {
		t.Fatalf("output = %q, calls = %d, err = %v", output, server.statusCalls, err)
	}
	params := server.requests[3]["params"].(map[string]any)
	if params["cursor"] != "next" {
		t.Fatalf("second page params = %#v", params)
	}
}

func TestAppServer_Status_RepeatedCursor(t *testing.T) {
	server := &fakeServer{statusReplies: []any{map[string]any{"data": []any{}, "nextCursor": "same"}}}
	_, err := execute(t, server, "status", "--server", "forgejo")
	if err == nil || !strings.Contains(err.Error(), "繰り返されました") || server.statusCalls != 2 {
		t.Fatalf("calls = %d, err = %v", server.statusCalls, err)
	}
}

func TestAppServer_Status_AmbiguousEnvironment(t *testing.T) {
	server := &fakeServer{statusReplies: []any{map[string]any{"data": []any{
		map[string]any{"name": "forgejo", "environmentId": "a", "runtimeStatus": "connected", "tools": map[string]any{"check_connection": map[string]any{}}},
		map[string]any{"name": "forgejo", "environmentId": "b", "runtimeStatus": "connected", "tools": map[string]any{}},
	}, "nextCursor": nil}}}
	_, err := execute(t, server, "status", "--server", "forgejo", "--tool", "check_connection")
	if err == nil || !strings.Contains(err.Error(), "環境を指定") {
		t.Fatalf("err = %v", err)
	}
}

func TestToolNames_ArrayAndInvalid(t *testing.T) {
	names, err := toolNames(json.RawMessage(`[{"name":"z"},{"name":"a"}]`))
	if err != nil || len(names) != 2 || names[0] != "a" || names[1] != "z" {
		t.Fatalf("names = %#v, err = %v", names, err)
	}
	if _, err := toolNames(json.RawMessage(`null`)); err == nil {
		t.Fatal("expected an error for null tools")
	}
}

func TestAppServer_ReadFrame(t *testing.T) {
	for _, size := range []int{0, 125, 126, 65536} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			payload := bytes.Repeat([]byte{'x'}, size)
			frame := []byte{0x81}
			switch {
			case size < 126:
				frame = append(frame, byte(size))
			case size <= 65535:
				frame = append(frame, 126, byte(size>>8), byte(size))
			default:
				frame = append(frame, 127)
				frame = binary.BigEndian.AppendUint64(frame, uint64(size))
			}
			s := &appServer{in: bufio.NewReader(bytes.NewReader(append(frame, payload...)))}
			final, opcode, got, err := s.readFrame()
			if err != nil || !final || opcode != 1 || !bytes.Equal(got, payload) {
				t.Fatalf("final = %v, opcode = %d, len = %d, err = %v", final, opcode, len(got), err)
			}
		})
	}
	frame := binary.BigEndian.AppendUint64([]byte{0x81, 127}, maxMessageSize+1)
	s := &appServer{in: bufio.NewReader(bytes.NewReader(frame))}
	if _, _, _, err := s.readFrame(); err == nil {
		t.Fatal("expected oversized frame to fail")
	}
}
