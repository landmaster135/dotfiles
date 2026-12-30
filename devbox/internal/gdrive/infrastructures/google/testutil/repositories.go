// Package testutil provides test doubles for Google Drive repositories.
package testutil

import (
	"context"
	"io"
	"net/http"

	"github.com/landmaster135/devbox/internal/gdrive/infrastructures/google"
	"golang.org/x/oauth2"
)

type AuthRepository struct {
	LoadConfigFunc func(string) (*oauth2.Config, error)
	ReadTokenFunc  func(string) (*oauth2.Token, error)
	AuthorizeFunc  func(context.Context, *oauth2.Config, io.Writer) (*oauth2.Token, error)
	SaveTokenFunc  func(string, *oauth2.Token) error
	ClientFunc     func(context.Context, *oauth2.Config, *oauth2.Token) *http.Client
}

func (r *AuthRepository) LoadConfig(path string) (*oauth2.Config, error) {
	return r.LoadConfigFunc(path)
}
func (r *AuthRepository) ReadToken(path string) (*oauth2.Token, error) { return r.ReadTokenFunc(path) }
func (r *AuthRepository) Authorize(ctx context.Context, cfg *oauth2.Config, output io.Writer) (*oauth2.Token, error) {
	return r.AuthorizeFunc(ctx, cfg, output)
}
func (r *AuthRepository) SaveToken(path string, token *oauth2.Token) error {
	return r.SaveTokenFunc(path, token)
}
func (r *AuthRepository) Client(ctx context.Context, cfg *oauth2.Config, token *oauth2.Token) *http.Client {
	return r.ClientFunc(ctx, cfg, token)
}

type FileRepository struct {
	SearchFunc func(context.Context, string) ([]google.File, error)
	ReadFunc   func(context.Context, string) ([]byte, string, error)
}

func (r *FileRepository) Search(ctx context.Context, query string) ([]google.File, error) {
	return r.SearchFunc(ctx, query)
}
func (r *FileRepository) Read(ctx context.Context, id string) ([]byte, string, error) {
	return r.ReadFunc(ctx, id)
}
