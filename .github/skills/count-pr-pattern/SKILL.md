---
name: count-pr-pattern
description: Count occurrences of a literal or regex pattern across changed PR files without returning every snippet.
---

# Count PR Pattern

## Platform Note

- Use the Go runner from `.github/tools/skills-go`.

## Arguments

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | organization | Yes | Azure DevOps organization |
| 2 | project | Yes | Project name or ID |
| 3 | repositoryId | Yes | Repository name or ID |
| 4 | pullRequestId | Yes | Pull request ID |
| 5 | pattern | Yes | Literal text or regex pattern |
| 6 | iterationId | No | Iteration ID; when omitted, latest iteration is used |
| 7 | isRegexp | No | `true` to treat `pattern` as regex (default: `false`) |
| 8 | caseSensitive | No | `true` for case-sensitive matching (default: `false`) |

## Example

```bash
go run ./.github/tools/skills-go/cmd/skills-go count-pr-pattern myorg MyProject MyRepo 42 'TODO' 13 false false
```

## Output

Returns JSON with:

- PR context and scan summary
- `totalMatches` and `filesWithMatches`
- `files[]` with per-file match counts
