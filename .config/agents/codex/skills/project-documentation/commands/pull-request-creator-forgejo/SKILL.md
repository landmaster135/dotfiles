---
name: pull-request-creator-forgejo
description: Creates Forgejo pull requests with properly formatted titles that pass the check-pr-title CI validation. Use when creating PRs, submitting changes for review, or when the user says /pr or asks to create a pull request.
allowed-tools: Bash(git:*), Read, Grep, Glob, check_connection, create_pull_request_with_current_branch, list_pull_requests
---

# Create Pull Request

Creates Forgejo PRs with titles.

## Pre-flight Checklist

1. **Push confirmation**: At the very start, explicitly ask the user whether the current branch still needs to be pushed (or force-pushed) before opening the PR.
2. **Repository target**: Confirm the repository name and base branch where the pull request must be opened. The Forgejo MCP server uses `FORGEJO_HOST` and `FORGEJO_USERNAME` for the host and owner; do not ask for the repository URL or username.
3. **CHANGELOG baseline**: Ask whether there is an existing CHANGELOG entry/file/version to use as the primary source for PR summary. If yes, request the concrete path/version heading to reference.
4. **Commit history start point (fallback)**: Only when no CHANGELOG baseline is provided, request the date/time of the first Git commit to include in the PR as an absolute string (ISO 8601 or `YYYY-MM-DD HH:MM TZ`).
5. **Commit window confirmation (fallback)**: Only when no CHANGELOG baseline is provided, confirm that the PR summary will be based on commits at or after the provided start date/time from the current directory. Include all commits at the boundary timestamp.
6. **Template baseline**: Confirm that the PR description will be composed from `.github/PULL_REQUEST_TEMPLATE/default.md` in the project root.
7. **Clarifications**: Present all clarification questions together in a single ordered list, including conditional questions, to minimize back-and-forth. As the final information-gathering checkpoint, if users provide the following ambiguous scopes, ask about all remaining ambiguities together until the scope is concrete. Do not proceed without:
  - push decision
  - repository name and base branch
  - changelog decision (`use changelog` or `use git commits`)
  - changelog scope (file path/version heading) if changelog is used
  - commit-window agreement if git commits are used
  - date/time values if git commits are used

## PR Title Format

```
<type>: <summary>
```

### Types (required)

| Type       | Description                         | Changelog |
|------------|-------------------------------------|-----------|
| `feat`     | New feature                         | Yes       |
| `fix`      | Bug fix                             | Yes       |
| `perf`     | Performance improvement             | Yes       |
| `test`     | Adding/correcting tests             | No        |
| `docs`     | Documentation only                  | No        |
| `refactor` | Code change (no bug fix or feature) | No        |
| `build`    | Build system or dependencies        | No        |
| `ci`       | CI configuration                    | No        |
| `chore`    | Routine tasks, maintenance          | No        |

### Summary Rules

- Use imperative present tense: "Add" not "Added"
- Capitalize first letter
- No period at the end
- No ticket IDs (e.g., N8N-1234)
- Add `(no-changelog)` suffix to exclude from changelog

### Summary Section
- Describe what the PR does
- Explain how to test the changes
- Include screenshots/videos for UI changes
- If a CHANGELOG baseline is provided, prioritize it as the summary source and use git history only for supplemental verification
- Reference the chosen CHANGELOG headings or git history window in prose if it adds clarity

### Validation

The PR title must match this pattern:
```
^(feat|fix|perf|test|docs|refactor|build|ci|chore): [A-Z].+[^.]$
```

## PR Body

### Template Preservation Rules
- Add content only where the template has a placeholder.

### Commit Classification Rules
- Classify each tool/service area by its dominant type in the selected CHANGELOG entries or, when using Git history, in the selected commit window.
- When a CHANGELOG baseline is used, do not ask for a commit window. Classify the selected CHANGELOG entries, using commits in the base-to-current-branch diff only for supplemental verification when available.
- Do not duplicate a tool across sections when it is already represented as `feat` in the same PR summary.
- If a tool has `feat:` entries in the selected source, list it under feature-related sections only, and do not also list it as `refactor` or `test`.
- Use `refactor` and `test` sections for tools that are not primarily introduced as `feat` in that PR window.

### Related Links Section
- Link to Forgejo issues using keywords to auto-close:
  - `closes #123` / `fixes #123` / `resolves #123`

## PR Creation
1. Use the Forgejo MCP `create_pull_request_with_current_branch` tool to create a new pull request. Pass `repo`, `title`, `base`, absolute `repo_path`, and optional `body`; do not pass `owner`, `head`, or `draft`. If a draft is requested, explain that the tool does not support it and do not create a normal PR instead.
2. Use the Forgejo MCP `list_pull_requests` tool to verify that the pull request was created successfully. Check the returned PR number and paginate until found or an empty page is returned. If verification fails, report the created PR and the failure without creating a duplicate.

Before pushing or creating the PR, call the Forgejo MCP `check_connection` tool. If it returns `connected: false`, stop and report that the API connection failed. It reports only connectivity, not token validity, permissions, or server or account identity; do not claim that it verifies the target. The MCP server uses its configured host and owner without exposing them. Do not ask for or retrieve the host or username. Use the user's push confirmation to decide whether to push before creating the PR. If a required push fails, or an existing check shows that the target remote branch differs from local HEAD, stop and report the blocker before creating the PR. Do not require `git ls-remote` or SSH access to create a PR; if the remote commit has not been independently checked, do not claim it matches local HEAD. Do not display credentials from remote URLs or push or force-push without authorization. If HEAD is detached or the Forgejo MCP tools are unavailable, stop and report the blocker; do not substitute GitHub tools. Do not repeat questions or request authorization already answered in the conversation, including reconfirming a repository name already provided.

If the create call times out or its response is lost, its outcome is unknown. Do not retry creation automatically. List PRs for the target repository with `state: all`, paging until an empty page, and compare head and base branches and other available details. A matching PR may have existed before the call; report it as a match without claiming this call created it unless independent evidence establishes that. If no match is found or the check is inconclusive, report the unknown outcome without claiming creation failed or retrying blindly.
