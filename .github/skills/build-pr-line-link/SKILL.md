---
name: build-pr-line-link
description: >
  Build a URL-encoded Azure DevOps PR files-view deep link for an exact file
  line or line range, suitable for evidence references in review findings.
---

# Build PR Line Link

## Platform Note

- Clean-install path: use the Go command from `.github/tools/skills-go`.

## Arguments

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | organization | Yes | Azure DevOps organization |
| 2 | project | Yes | Project name or ID |
| 3 | repositoryId | Yes | Repository name or ID |
| 4 | pullRequestId | Yes | Pull request ID |
| 5 | filePath | Yes | File path in repository (for example `/src/app.ts`) |
| 6 | line | Yes | 1-based line number |
| 7 | lineEnd | No | End line (defaults to `line`) |

## Examples

```bash
go run ./.github/tools/skills-go/cmd/skills-go build-pr-line-link myorg MyProject MyRepo 42 /src/app.ts 120
```

```bash
go run ./.github/tools/skills-go/cmd/skills-go build-pr-line-link myorg MyProject MyRepo 42 /src/app.ts 120 128
```

## Output

Returns JSON with:

- `organization`, `project`, `repositoryId`, `pullRequestId`
- `filePath`, `line`, `lineEnd`
- `url` — deep link to PR files view at exact line/range
