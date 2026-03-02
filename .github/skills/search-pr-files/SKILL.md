---
name: search-pr-files
description: Search text or regex patterns across changed PR files in a selected iteration and return exact match locations.
---

# Search PR Files

## Platform Note

- Use the Go runner from `.github/tools/skills-go`.

## Arguments

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | organization | Yes | Azure DevOps organization |
| 2 | project | Yes | Project name or ID |
| 3 | repositoryId | Yes | Repository name or ID |
| 4 | pullRequestId | Yes | Pull request ID |
| 5 | pattern | Yes | Literal text or regex pattern to search |
| 6 | iterationId | No | Iteration ID; when omitted, latest iteration is used |
| 7 | isRegexp | No | `true` to interpret `pattern` as regex (default: `false`) |
| 8 | caseSensitive | No | `true` for case-sensitive matching (default: `false`) |

## Example

```bash
go run ./.github/tools/skills-go/cmd/skills-go search-pr-files myorg MyProject MyRepo 42 'PAT_VAR="ADO_PAT_${ORG}"' 13 false true
```

## Output

Returns JSON with:

- PR context: `pullRequestId`, `iterationId`, `sourceBranch`
- Scan summary: `changedFiles`, `availableFiles`, `missingFiles`, `filesWithMatches`, `totalMatches`
- Match entries in `matches[]` with `path`, `line`, `column`, `match`, and `snippet`
