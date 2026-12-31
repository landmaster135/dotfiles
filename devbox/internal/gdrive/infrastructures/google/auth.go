package google

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	oauthgoogle "golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
)

// AuthRepository provides OAuth configuration, authorization and token storage.
type AuthRepository interface {
	LoadConfig(path string) (*oauth2.Config, error)
	ReadToken(path string) (*oauth2.Token, error)
	Authorize(ctx context.Context, cfg *oauth2.Config, output io.Writer) (*oauth2.Token, error)
	SaveToken(path string, token *oauth2.Token) error
	Client(ctx context.Context, cfg *oauth2.Config, token *oauth2.Token) *http.Client
}

type OAuthRepository struct{}

func NewOAuthRepository() *OAuthRepository { return &OAuthRepository{} }

func (*OAuthRepository) LoadConfig(path string) (*oauth2.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read credentials: %w", err)
	}
	cfg, err := oauthgoogle.ConfigFromJSON(data, drive.DriveReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("parse credentials: %w", err)
	}
	return cfg, nil
}

func (*OAuthRepository) ReadToken(path string) (*oauth2.Token, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var token oauth2.Token
	if err := json.NewDecoder(f).Decode(&token); err != nil {
		return nil, err
	}
	if token.AccessToken == "" && token.RefreshToken == "" {
		return nil, fmt.Errorf("token contains no access or refresh token")
	}
	return &token, nil
}

func (*OAuthRepository) Authorize(ctx context.Context, cfg *oauth2.Config, output io.Writer) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("start OAuth callback: %w", err)
	}
	defer listener.Close()
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		return nil, fmt.Errorf("generate OAuth state: %w", err)
	}
	state := base64.RawURLEncoding.EncodeToString(stateBytes)
	verifier := oauth2.GenerateVerifier()
	configCopy := *cfg
	configCopy.RedirectURL = "http://" + listener.Addr().String() + "/callback"
	type callback struct {
		code string
		err  error
	}
	callbacks := make(chan callback, 1)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		result := callback{code: r.URL.Query().Get("code")}
		if reason := r.URL.Query().Get("error"); reason != "" {
			result.err = fmt.Errorf("authorization rejected: %s", reason)
		}
		if result.code == "" && result.err == nil {
			result.err = fmt.Errorf("authorization code missing")
		}
		select {
		case callbacks <- result:
		default:
		}
		fmt.Fprint(w, "Authorization response received. You may close this window.")
	})
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	authorizationURL := configCopy.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier))
	if _, err := fmt.Fprintf(output, "Open this URL to authorize Google Drive:\n%s\n", authorizationURL); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var result callback
	select {
	case result = <-callbacks:
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for OAuth callback: %w", ctx.Err())
	}
	if result.err != nil {
		return nil, result.err
	}
	token, err := configCopy.Exchange(ctx, result.code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("exchange authorization code: %w", err)
	}
	return token, nil
}

func (*OAuthRepository) Client(ctx context.Context, cfg *oauth2.Config, token *oauth2.Token) *http.Client {
	return cfg.Client(ctx, token)
}

func (*OAuthRepository) SaveToken(tokenPath string, token *oauth2.Token) error {
	if token.RefreshToken == "" {
		return fmt.Errorf("authorization did not return a refresh token; existing token was not changed; revoke the app's access and authorize again")
	}
	f, err := os.CreateTemp(filepath.Dir(tokenPath), ".gdrive-token-*")
	if err != nil {
		return fmt.Errorf("create token file: %w", err)
	}
	defer os.Remove(f.Name())
	if err := json.NewEncoder(f).Encode(token); err != nil {
		f.Close()
		return fmt.Errorf("write token: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close token file: %w", err)
	}
	if err := os.Rename(f.Name(), tokenPath); err != nil {
		return fmt.Errorf("replace token file: %w", err)
	}
	return nil
}
