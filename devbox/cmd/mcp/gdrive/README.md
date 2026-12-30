# Google Drive

Provides Google Drive file access and content retrieval tools.

## Authorization

Before starting the MCP server, authorize the Google Drive client from the `devbox` directory:

```sh
go run ./cmd/cli/gdrive-auth -credentials /path/to/client-credentials.json
```

The command writes `token.json` in the current directory. Start the MCP server from the same directory and set `GDRIVE_CREDENTIALS_PATH` to the credentials file. The server does not ask for an authorization code over its MCP standard input.

The `search` tool searches files. The `gdrive:///{fileID}` resource template reads a file; `gdrive:///` describes the root.

## Installation

```json
{
  "mcpServers": {
    "google_drive": {
      "command": "/home/user/devbox/pkg/bin/mcp/linux_amd64/devbox-mcp-tools",
      "args": [
        "gdrive"
      ],
      "env": {
        "GDRIVE_CREDENTIALS_PATH": "YOUR_PATH"
      },
      "disabled": false,
      "autoApprove": []
    }
  }
}
```

## License

Follows this repository.
