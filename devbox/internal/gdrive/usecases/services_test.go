package usecases

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/landmaster135/devbox/internal/gdrive/infrastructures/google"
	"github.com/landmaster135/devbox/internal/gdrive/infrastructures/google/testutil"
	"golang.org/x/oauth2"
)

func TestService_Authorize_Normal(t *testing.T) {
	ctx := context.Background()
	cfg := &oauth2.Config{ClientID: "test"}
	token := &oauth2.Token{AccessToken: "access", RefreshToken: "refresh"}
	var saved bool
	auth := &testutil.AuthRepository{
		LoadConfigFunc: func(path string) (*oauth2.Config, error) {
			if path != "credentials.json" {
				t.Fatalf("credentials path: %s", path)
			}
			return cfg, nil
		},
		AuthorizeFunc: func(_ context.Context, got *oauth2.Config, output io.Writer) (*oauth2.Token, error) {
			if got != cfg {
				t.Fatal("incorrect configuration")
			}
			_, _ = io.WriteString(output, "authorization")
			return token, nil
		},
		SaveTokenFunc: func(path string, got *oauth2.Token) error {
			if path != "token.json" || got != token {
				t.Fatal("incorrect token")
			}
			saved = true
			return nil
		},
	}
	var output strings.Builder
	if err := NewService(auth, nil).Authorize(ctx, "credentials.json", "token.json", &output); err != nil {
		t.Fatal(err)
	}
	if !saved || output.String() != "authorization" {
		t.Fatalf("saved=%v output=%q", saved, output.String())
	}
}

func TestService_Authorize_Error(t *testing.T) {
	want := errors.New("configuration error")
	auth := &testutil.AuthRepository{LoadConfigFunc: func(string) (*oauth2.Config, error) { return nil, want }}
	if err := NewService(auth, nil).Authorize(context.Background(), "missing", "token", io.Discard); !errors.Is(err, want) {
		t.Fatalf("error: %v", err)
	}
}

func TestService_Authorize_ExchangeError(t *testing.T) {
	want := errors.New("exchange error")
	auth := &testutil.AuthRepository{
		LoadConfigFunc: func(string) (*oauth2.Config, error) { return &oauth2.Config{}, nil },
		AuthorizeFunc:  func(context.Context, *oauth2.Config, io.Writer) (*oauth2.Token, error) { return nil, want },
	}
	if err := NewService(auth, nil).Authorize(context.Background(), "credentials", "token", io.Discard); !errors.Is(err, want) {
		t.Fatalf("error: %v", err)
	}
}

func TestService_Connect_Normal(t *testing.T) {
	cfg := &oauth2.Config{ClientID: "test"}
	token := &oauth2.Token{AccessToken: "access"}
	auth := &testutil.AuthRepository{
		LoadConfigFunc: func(path string) (*oauth2.Config, error) { return cfg, nil },
		ReadTokenFunc: func(path string) (*oauth2.Token, error) {
			if path != "token.json" {
				t.Fatalf("token path: %s", path)
			}
			return token, nil
		},
		ClientFunc: func(ctx context.Context, gotConfig *oauth2.Config, gotToken *oauth2.Token) *http.Client {
			if gotConfig != cfg || gotToken != token {
				t.Fatal("unexpected OAuth parameters")
			}
			return &http.Client{}
		},
	}
	service := NewService(auth, nil)
	if err := service.Connect(context.Background(), "credentials.json", "token.json"); err != nil {
		t.Fatal(err)
	}
	if service.files == nil {
		t.Fatal("Drive repository was not initialized")
	}
}

func TestService_Connect_MissingToken(t *testing.T) {
	want := errors.New("token missing")
	auth := &testutil.AuthRepository{
		LoadConfigFunc: func(string) (*oauth2.Config, error) { return &oauth2.Config{}, nil },
		ReadTokenFunc:  func(string) (*oauth2.Token, error) { return nil, want },
	}
	err := NewService(auth, nil).Connect(context.Background(), "credentials.json", "token.json")
	if !errors.Is(err, want) || !strings.Contains(err.Error(), "gdrive-auth") {
		t.Fatalf("error: %v", err)
	}
}

func TestService_Connect_InvalidCredentials(t *testing.T) {
	want := errors.New("invalid credentials")
	auth := &testutil.AuthRepository{LoadConfigFunc: func(string) (*oauth2.Config, error) { return nil, want }}
	if err := NewService(auth, nil).Connect(context.Background(), "credentials", "token"); !errors.Is(err, want) {
		t.Fatalf("error: %v", err)
	}
}

func TestService_SearchAndRead_Normal(t *testing.T) {
	files := &testutil.FileRepository{
		SearchFunc: func(_ context.Context, query string) ([]google.File, error) {
			if query != "query" {
				t.Fatalf("query: %s", query)
			}
			return []google.File{{Name: "sample", MIMEType: "text/plain"}}, nil
		},
		ReadFunc: func(_ context.Context, id string) ([]byte, string, error) {
			switch id {
			case "text":
				return []byte("hello"), "text/plain", nil
			case "binary":
				return []byte{0, 1}, "application/octet-stream", nil
			default:
				return nil, "", errors.New("missing")
			}
		},
	}
	service := NewService(nil, files)
	result, err := service.Search(context.Background(), "query")
	if err != nil || result != "Found 1 files:\nsample (text/plain)\n" {
		t.Fatalf("search: %q, %v", result, err)
	}
	for _, tc := range []struct {
		uri, text string
		blob      []byte
	}{
		{"gdrive:///text", "hello", nil}, {"gdrive:///binary", "", []byte{0, 1}},
	} {
		got, err := service.ReadResource(context.Background(), tc.uri)
		if err != nil || got.Text != tc.text || string(got.Blob) != string(tc.blob) {
			t.Fatalf("read %s: %#v, %v", tc.uri, got, err)
		}
	}
	if _, err := service.ReadResource(context.Background(), "gdrive:///a/b"); err == nil {
		t.Fatal("expected invalid URI error")
	}
	if _, err := service.ReadResource(context.Background(), "https://example.com/file"); err == nil {
		t.Fatal("expected invalid scheme error")
	}
	if _, err := service.ReadResource(context.Background(), "gdrive:///missing"); err == nil {
		t.Fatal("expected repository error")
	}
}

func TestService_Search_RepositoryError(t *testing.T) {
	want := errors.New("search failed")
	files := &testutil.FileRepository{SearchFunc: func(context.Context, string) ([]google.File, error) { return nil, want }}
	if _, err := NewService(nil, files).Search(context.Background(), "query"); !errors.Is(err, want) {
		t.Fatalf("error: %v", err)
	}
}

func TestService_Unconnected_Error(t *testing.T) {
	service := NewService(nil, nil)
	if _, err := service.Search(context.Background(), "query"); err == nil {
		t.Fatal("expected unconnected error")
	}
	if _, err := service.ReadResource(context.Background(), "gdrive:///x"); err == nil {
		t.Fatal("expected unconnected error")
	}
}
