# Google Drive Authorization

Run this command once before starting the Google Drive MCP server:

```sh
go run ./cmd/cli/gdrive-auth -credentials /path/to/client-credentials.json
```

Open the printed URL and authorize the application. The command receives the redirect on a temporary loopback port. The default token file is `token.json`; use `-token` to choose another output path. The MCP server currently reads `token.json` in its working directory.

If the provider does not return a refresh token, the existing token file is left unchanged. Revoke the application's access in the Google account and authorize again to obtain a new refresh token.
