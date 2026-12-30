package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/landmaster135/devbox/internal/gdrive/usecases"
)

func main() {
	defaultCredentials := os.Getenv("GDRIVE_CREDENTIALS_PATH")
	if defaultCredentials == "" {
		defaultCredentials = ".gdrive-server-credentials.json"
	}
	credentials := flag.String("credentials", defaultCredentials, "OAuth client credentials JSON")
	tokenPath := flag.String("token", "token.json", "OAuth token file")
	flag.Parse()
	err := usecases.NewService(nil, nil).Authorize(context.Background(), *credentials, *tokenPath, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Google Drive authorization: %v\n", err)
		os.Exit(1)
	}
}
