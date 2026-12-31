package usecases

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/landmaster135/devbox/internal/gdrive/infrastructures/google"
)

type ResourceContent struct {
	URI      string
	MIMEType string
	Text     string
	Blob     []byte
}

var ErrTokenUnavailable = errors.New("Google Drive token unavailable")

type Service struct {
	auth  google.AuthRepository
	files google.FileRepository
}

func NewService(auth google.AuthRepository, files google.FileRepository) *Service {
	if auth == nil {
		auth = google.NewOAuthRepository()
	}
	return &Service{auth: auth, files: files}
}

func (s *Service) Authorize(ctx context.Context, credentialsPath, tokenPath string, output io.Writer) error {
	cfg, err := s.auth.LoadConfig(credentialsPath)
	if err != nil {
		return err
	}
	token, err := s.auth.Authorize(ctx, cfg, output)
	if err != nil {
		return err
	}
	return s.auth.SaveToken(tokenPath, token)
}

func (s *Service) Connect(ctx context.Context, credentialsPath, tokenPath string) error {
	cfg, err := s.auth.LoadConfig(credentialsPath)
	if err != nil {
		return err
	}
	token, err := s.auth.ReadToken(tokenPath)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrTokenUnavailable, err)
	}
	files, err := google.NewDriveRepository(ctx, s.auth.Client(ctx, cfg, token))
	if err != nil {
		return err
	}
	s.files = files
	return nil
}

func (s *Service) Search(ctx context.Context, query string) (string, error) {
	if s.files == nil {
		return "", fmt.Errorf("Google Drive client is not connected")
	}
	files, err := s.files.Search(ctx, query)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	fmt.Fprintf(&result, "Found %d files:\n", len(files))
	for _, file := range files {
		fmt.Fprintf(&result, "%s (%s)\n", file.Name, file.MIMEType)
	}
	return result.String(), nil
}

func (s *Service) ReadResource(ctx context.Context, uri string) (*ResourceContent, error) {
	if s.files == nil {
		return nil, fmt.Errorf("Google Drive client is not connected")
	}
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "gdrive" || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("invalid Google Drive resource URI")
	}
	id := strings.TrimPrefix(u.Path, "/")
	if id == "" || strings.Contains(id, "/") {
		return nil, fmt.Errorf("invalid Google Drive file ID")
	}
	content, mimeType, err := s.files.Read(ctx, id)
	if err != nil {
		return nil, err
	}
	result := &ResourceContent{URI: uri, MIMEType: mimeType}
	if strings.HasPrefix(mimeType, "text/") || mimeType == "application/json" {
		result.Text = string(content)
	} else {
		result.Blob = content
	}
	return result, nil
}
