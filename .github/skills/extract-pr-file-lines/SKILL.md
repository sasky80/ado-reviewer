---
name: extract-pr-file-lines
description: Extract an exact line range from a PR source-branch file to build evidence snippets without ad-hoc scripting.
---

# Extract PR File Lines

## Platform Note

- Use the Go runner from `.github/tools/skills-go`.

## Arguments

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | organization | Yes | Azure DevOps organization |
| 2 | project | Yes | Project name or ID |
| 3 | repositoryId | Yes | Repository name or ID |
| 4 | pullRequestId | Yes | Pull request ID |
| 5 | filePath | Yes | Repository-relative file path (for example `/src/app.ts`) |
| 6 | startLine | Yes | 1-based inclusive start line |
| 7 | endLine | Yes | 1-based inclusive end line |
| 8 | iterationId | No | Iteration ID; when omitted, latest iteration is used |

## Example

```bash
go run ./.github/tools/skills-go/cmd/skills-go extract-pr-file-lines myorg MyProject MyRepo 42 /src/app.ts 10 20 13
```

## Output

Returns JSON with:

- PR context: `pullRequestId`, `iterationId`, `sourceBranch`, `filePath`
- Requested and resolved line range: `requestedStart`, `requestedEnd`, `actualStart`, `actualEnd`
- `lines[]` entries as `{ "line": <number>, "text": "..." }`
