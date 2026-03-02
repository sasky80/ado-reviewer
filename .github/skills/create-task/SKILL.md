````skill
---
name: create-task
description: >
  Create an Azure DevOps Task work item with a title and description, then link
  it as a child of a given User Story.
---

# Create Task

## Platform Note

- Clean-install path: use the Go command from `.github/tools/skills-go`.

## Arguments

| # | Name | Required | Description |
|---|------|----------|-------------|
| 1 | organization | Yes | Azure DevOps organization |
| 2 | project | Yes | Project name or ID |
| 3 | userStoryId | Yes | Parent User Story work item ID |
| 4 | title | Yes | Task title |
| 5 | description | Yes | Task description |
| 6 | originalEstimate | No | Original estimate in hours (non-negative number) |

## Example

```bash
go run ./.github/tools/skills-go/cmd/skills-go create-task myorg MyProject 2 "Implement endpoint validation" "Add input validation and error handling for the endpoint."

# With original estimate
go run ./.github/tools/skills-go/cmd/skills-go create-task myorg MyProject 2 "Implement endpoint validation" "Add input validation and error handling for the endpoint." 6
```

## Output

Returns JSON with the created Task work item fields including `id`, `rev`, `fields`, and `relations`.

````
