# GitHub

Provides GitHub repository, issue, pull request, and search operations.

When creating a pull request, HTML comments are removed from the body and `none.` is inserted under each `#`-style Markdown heading with no direct content, even if it has subsections. Comment markers in code blocks and inline code are preserved. An empty body is left unchanged.

## Installation

```json
{
  "mcpServers": {
    "github": {
      "command": "/home/user/devbox/pkg/bin/mcp/linux_amd64/devbox-mcp-tools",
      "args": [
        "github"
      ],
      "env": {
        "GITHUB_PERSONAL_ACCESS_TOKEN": "YOUR_GITHUB_PAT"
      },
      "disabled": false,
      "autoApprove": []
    }
  }
}
```

## License

Follows this repository.
