package google

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

type tokenTransport struct{}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func (tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","refresh_token":"refresh","token_type":"Bearer"}`)), Request: req}, nil
}

func TestAuthorize_SavesToken(t *testing.T) {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: tokenTransport{}})
	cfg := &oauth2.Config{ClientID: "test", ClientSecret: "secret", Endpoint: oauth2.Endpoint{AuthURL: "https://example.test/auth", TokenURL: "https://example.test/token"}}
	path := filepath.Join(t.TempDir(), "token.json")
	repository := NewOAuthRepository()
	reader, writer := io.Pipe()
	defer reader.Close()
	done := make(chan error, 1)
	go func() {
		token, err := repository.Authorize(ctx, cfg, writer)
		if err == nil {
			err = repository.SaveToken(path, token)
		}
		done <- err
		writer.Close()
	}()
	scanner := bufio.NewScanner(reader)
	if !scanner.Scan() || !scanner.Scan() {
		t.Fatal("missing authorization URL")
	}
	authURL, err := url.Parse(scanner.Text())
	if err != nil {
		t.Fatal(err)
	}
	callback, err := url.Parse(authURL.Query().Get("redirect_uri"))
	if err != nil {
		t.Fatal(err)
	}
	query := callback.Query()
	query.Set("code", "code")
	query.Set("state", "incorrect")
	callback.RawQuery = query.Encode()
	invalidResponse, err := http.Get(callback.String())
	if err != nil {
		t.Fatal(err)
	}
	invalidResponse.Body.Close()
	if invalidResponse.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid state status: %d", invalidResponse.StatusCode)
	}
	query.Set("state", authURL.Query().Get("state"))
	callback.RawQuery = query.Encode()
	resp, err := http.Get(callback.String())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("callback status: %d", resp.StatusCode)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	token, err := repository.ReadToken(path)
	if err != nil || token.AccessToken != "access" || token.RefreshToken != "refresh" {
		t.Fatalf("token: %#v, %v", token, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0077 != 0 {
		t.Fatalf("token permissions: %v", info.Mode())
	}
}

func TestReadToken_RejectsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token.json")
	if err := os.WriteFile(path, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewOAuthRepository().ReadToken(path); err == nil {
		t.Fatal("expected empty token error")
	}
	if _, err := NewOAuthRepository().ReadToken(path + ".missing"); err == nil {
		t.Fatal("expected missing token error")
	}
	if err := os.WriteFile(path, []byte(`{`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewOAuthRepository().ReadToken(path); err == nil {
		t.Fatal("expected malformed token error")
	}
}

func TestOAuthRepository_Authorize_CancelAndOutputError(t *testing.T) {
	cfg := &oauth2.Config{Endpoint: oauth2.Endpoint{AuthURL: "https://example.test/auth"}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewOAuthRepository().Authorize(ctx, cfg, io.Discard); err == nil {
		t.Fatal("expected cancellation error")
	}
	if _, err := NewOAuthRepository().Authorize(context.Background(), cfg, failingWriter{}); err == nil {
		t.Fatal("expected output error")
	}
}

func TestOAuthRepository_LoadConfig_Normal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	credentials := `{"installed":{"client_id":"test-client","client_secret":"test-secret","auth_uri":"https://example.test/auth","token_uri":"https://example.test/token","redirect_uris":["http://localhost"]}}`
	if err := os.WriteFile(path, []byte(credentials), 0600); err != nil {
		t.Fatal(err)
	}
	repository := NewOAuthRepository()
	cfg, err := repository.LoadConfig(path)
	if err != nil || cfg.ClientID != "test-client" {
		t.Fatalf("config: %#v, %v", cfg, err)
	}
	if _, err := repository.LoadConfig(path + ".missing"); err == nil {
		t.Fatal("expected missing credentials error")
	}
	if err := os.WriteFile(path, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.LoadConfig(path); err == nil {
		t.Fatal("expected invalid credentials error")
	}
}

func TestSaveToken_RejectsMissingRefreshToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token.json")
	repository := NewOAuthRepository()
	if err := repository.SaveToken(path, &oauth2.Token{AccessToken: "old", RefreshToken: "refresh"}); err != nil {
		t.Fatal(err)
	}
	if err := repository.SaveToken(path, &oauth2.Token{AccessToken: "new"}); err == nil {
		t.Fatal("expected missing refresh token error")
	}
	token, err := repository.ReadToken(path)
	if err != nil || token.AccessToken != "old" || token.RefreshToken != "refresh" {
		t.Fatalf("token: %#v, %v", token, err)
	}
	missing := filepath.Join(t.TempDir(), "missing.json")
	if err := repository.SaveToken(missing, &oauth2.Token{AccessToken: "new"}); err == nil {
		t.Fatal("expected missing refresh token error")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("unexpected token file: %v", err)
	}
	if err := repository.SaveToken(filepath.Join(t.TempDir(), "missing", "token.json"), &oauth2.Token{RefreshToken: "refresh"}); err == nil {
		t.Fatal("expected missing directory error")
	}
}
