package google

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type File struct {
	Name     string
	MIMEType string
}

type FileRepository interface {
	Search(ctx context.Context, query string) ([]File, error)
	Read(ctx context.Context, fileID string) ([]byte, string, error)
}

type DriveRepository struct {
	service *drive.Service
}

func NewDriveRepository(ctx context.Context, client *http.Client) (*DriveRepository, error) {
	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("create Drive client: %w", err)
	}
	return NewDriveRepositoryWithService(service), nil
}

func NewDriveRepositoryWithService(service *drive.Service) *DriveRepository {
	return &DriveRepository{service: service}
}

func (r *DriveRepository) Search(ctx context.Context, query string) ([]File, error) {
	escaped := strings.ReplaceAll(strings.ReplaceAll(query, "\\", "\\\\"), "'", "\\'")
	files, err := r.service.Files.List().Q(fmt.Sprintf("fullText contains '%s'", escaped)).PageSize(10).Fields("files(id, name, mimeType, modifiedTime, size)").Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("search files: %w", err)
	}
	result := make([]File, 0, len(files.Files))
	for _, file := range files.Files {
		result = append(result, File{Name: file.Name, MIMEType: file.MimeType})
	}
	return result, nil
}

func (r *DriveRepository) Read(ctx context.Context, fileID string) ([]byte, string, error) {
	file, err := r.service.Files.Get(fileID).Fields("mimeType").Context(ctx).Do()
	if err != nil {
		return nil, "", fmt.Errorf("get file metadata: %w", err)
	}
	mimeType := file.MimeType
	var body io.ReadCloser
	if strings.HasPrefix(mimeType, "application/vnd.google-apps") {
		switch mimeType {
		case "application/vnd.google-apps.document":
			mimeType = "text/markdown"
		case "application/vnd.google-apps.spreadsheet":
			mimeType = "text/csv"
		case "application/vnd.google-apps.presentation":
			mimeType = "text/plain"
		case "application/vnd.google-apps.drawing":
			mimeType = "image/png"
		default:
			mimeType = "text/plain"
		}
		resp, err := r.service.Files.Export(fileID, mimeType).Context(ctx).Download()
		if err != nil {
			return nil, "", fmt.Errorf("export file: %w", err)
		}
		body = resp.Body
	} else {
		resp, err := r.service.Files.Get(fileID).Context(ctx).Download()
		if err != nil {
			return nil, "", fmt.Errorf("download file: %w", err)
		}
		body = resp.Body
	}
	defer body.Close()
	content, err := io.ReadAll(body)
	if err != nil {
		return nil, "", fmt.Errorf("read file: %w", err)
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	return content, mimeType, nil
}
