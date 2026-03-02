package prfiles

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"ado-reviewer/.github/tools/skills-go/internal/ado"
	"ado-reviewer/.github/tools/skills-go/internal/files"
	"ado-reviewer/.github/tools/skills-go/internal/iterations"
	"ado-reviewer/.github/tools/skills-go/internal/pullrequests"
	"ado-reviewer/.github/tools/skills-go/internal/shared"
)

func SearchPRFiles(organization, project, repositoryID, pullRequestID, iterationID, pattern string, isRegexp, caseSensitive bool) (map[string]any, error) {
	ctx, err := loadPRSearchContext(organization, project, repositoryID, pullRequestID, iterationID)
	if err != nil {
		return nil, err
	}

	compiled, literal, err := buildMatcher(pattern, isRegexp, caseSensitive)
	if err != nil {
		return nil, err
	}

	matches := make([]map[string]any, 0)
	filesWithMatches := 0
	totalMatches := 0

	for _, path := range ctx.AvailablePaths {
		content := ctx.ContentByPath[path]
		lineMatches := collectMatches(path, content, compiled, literal, caseSensitive)
		if len(lineMatches) > 0 {
			filesWithMatches++
			totalMatches += len(lineMatches)
			matches = append(matches, lineMatches...)
		}
	}

	return map[string]any{
		"pullRequestId":    pullRequestID,
		"iterationId":      ctx.IterationID,
		"sourceBranch":     ctx.SourceBranch,
		"pattern":          pattern,
		"isRegexp":         isRegexp,
		"caseSensitive":    caseSensitive,
		"changedFiles":     len(ctx.ChangedPaths),
		"availableFiles":   len(ctx.AvailablePaths),
		"missingFiles":     len(ctx.MissingPaths),
		"filesWithMatches": filesWithMatches,
		"totalMatches":     totalMatches,
		"matches":          matches,
	}, nil
}

func CountPRPattern(organization, project, repositoryID, pullRequestID, iterationID, pattern string, isRegexp, caseSensitive bool) (map[string]any, error) {
	ctx, err := loadPRSearchContext(organization, project, repositoryID, pullRequestID, iterationID)
	if err != nil {
		return nil, err
	}

	compiled, literal, err := buildMatcher(pattern, isRegexp, caseSensitive)
	if err != nil {
		return nil, err
	}

	perFile := make([]map[string]any, 0, len(ctx.AvailablePaths))
	totalMatches := 0
	filesWithMatches := 0

	for _, path := range ctx.AvailablePaths {
		content := ctx.ContentByPath[path]
		count := countMatches(content, compiled, literal, caseSensitive)
		if count > 0 {
			filesWithMatches++
		}
		totalMatches += count
		perFile = append(perFile, map[string]any{
			"path":    path,
			"matches": count,
		})
	}

	return map[string]any{
		"pullRequestId":    pullRequestID,
		"iterationId":      ctx.IterationID,
		"sourceBranch":     ctx.SourceBranch,
		"pattern":          pattern,
		"isRegexp":         isRegexp,
		"caseSensitive":    caseSensitive,
		"changedFiles":     len(ctx.ChangedPaths),
		"availableFiles":   len(ctx.AvailablePaths),
		"missingFiles":     len(ctx.MissingPaths),
		"filesWithMatches": filesWithMatches,
		"totalMatches":     totalMatches,
		"files":            perFile,
	}, nil
}

func ExtractPRFileLines(organization, project, repositoryID, pullRequestID, filePath string, startLine, endLine int, iterationID string) (map[string]any, error) {
	if startLine <= 0 || endLine <= 0 {
		return nil, fmt.Errorf("startLine and endLine must be positive integers")
	}
	if startLine > endLine {
		return nil, fmt.Errorf("startLine cannot be greater than endLine")
	}

	normalizedPath, err := ado.NormalizeADOFilePath(filePath)
	if err != nil {
		return nil, err
	}
	if normalizedPath == "" || normalizedPath == "-" {
		return nil, fmt.Errorf("filePath is required")
	}

	sourceBranch, err := getSourceBranch(organization, project, repositoryID, pullRequestID)
	if err != nil {
		return nil, err
	}
	resolvedIteration, err := resolveIterationID(organization, project, repositoryID, pullRequestID, iterationID)
	if err != nil {
		return nil, err
	}

	payload, err := files.GetContent(organization, project, repositoryID, normalizedPath, sourceBranch, "branch")
	if err != nil {
		return nil, err
	}

	content := shared.TrimmedString(payload["content"])
	lines := splitLines(content)
	if len(lines) == 0 {
		return map[string]any{
			"pullRequestId":  pullRequestID,
			"iterationId":    resolvedIteration,
			"sourceBranch":   sourceBranch,
			"filePath":       normalizedPath,
			"requestedStart": startLine,
			"requestedEnd":   endLine,
			"actualStart":    0,
			"actualEnd":      0,
			"lineCount":      0,
			"lines":          []any{},
		}, nil
	}

	actualStart := startLine
	if actualStart > len(lines) {
		actualStart = len(lines)
	}
	actualEnd := endLine
	if actualEnd > len(lines) {
		actualEnd = len(lines)
	}
	if actualEnd < actualStart {
		actualEnd = actualStart
	}

	extracted := make([]map[string]any, 0, actualEnd-actualStart+1)
	for lineNumber := actualStart; lineNumber <= actualEnd; lineNumber++ {
		extracted = append(extracted, map[string]any{
			"line": lineNumber,
			"text": lines[lineNumber-1],
		})
	}

	return map[string]any{
		"pullRequestId":  pullRequestID,
		"iterationId":    resolvedIteration,
		"sourceBranch":   sourceBranch,
		"filePath":       normalizedPath,
		"requestedStart": startLine,
		"requestedEnd":   endLine,
		"actualStart":    actualStart,
		"actualEnd":      actualEnd,
		"lineCount":      len(extracted),
		"lines":          extracted,
	}, nil
}

type searchContext struct {
	IterationID    string
	SourceBranch   string
	ChangedPaths   []string
	AvailablePaths []string
	MissingPaths   []string
	ContentByPath  map[string]string
}

func loadPRSearchContext(organization, project, repositoryID, pullRequestID, iterationID string) (searchContext, error) {
	sourceBranch, err := getSourceBranch(organization, project, repositoryID, pullRequestID)
	if err != nil {
		return searchContext{}, err
	}

	resolvedIteration, err := resolveIterationID(organization, project, repositoryID, pullRequestID, iterationID)
	if err != nil {
		return searchContext{}, err
	}

	changes, err := pullrequests.GetChanges(organization, project, repositoryID, pullRequestID, resolvedIteration)
	if err != nil {
		return searchContext{}, err
	}
	projected := pullrequests.ProjectChangedFiles(changes, pullRequestID, resolvedIteration)
	changedPaths := collectChangedPaths(projected)
	if len(changedPaths) == 0 {
		return searchContext{
			IterationID:    resolvedIteration,
			SourceBranch:   sourceBranch,
			ChangedPaths:   []string{},
			AvailablePaths: []string{},
			MissingPaths:   []string{},
			ContentByPath:  map[string]string{},
		}, nil
	}

	fetched, err := files.GetMultiple(organization, project, repositoryID, sourceBranch, "branch", changedPaths)
	if err != nil {
		return searchContext{}, err
	}
	byPath := files.ContentByPath(fetched)

	available := make([]string, 0, len(byPath))
	missing := make([]string, 0)
	for _, path := range changedPaths {
		if _, ok := byPath[path]; ok {
			available = append(available, path)
		} else {
			missing = append(missing, path)
		}
	}

	return searchContext{
		IterationID:    resolvedIteration,
		SourceBranch:   sourceBranch,
		ChangedPaths:   changedPaths,
		AvailablePaths: available,
		MissingPaths:   missing,
		ContentByPath:  byPath,
	}, nil
}

func getSourceBranch(organization, project, repositoryID, pullRequestID string) (string, error) {
	details, err := pullrequests.GetDetails(organization, project, repositoryID, pullRequestID)
	if err != nil {
		return "", err
	}
	branch := strings.TrimPrefix(shared.TrimmedString(details["sourceRefName"]), "refs/heads/")
	if branch == "" {
		return "", fmt.Errorf("sourceRefName is missing on pull request %s", pullRequestID)
	}
	return branch, nil
}

func resolveIterationID(organization, project, repositoryID, pullRequestID, iterationID string) (string, error) {
	trimmed := strings.TrimSpace(iterationID)
	if trimmed != "" {
		return trimmed, nil
	}

	payload, err := iterations.List(organization, project, repositoryID, pullRequestID)
	if err != nil {
		return "", err
	}
	maxID := maxIterationID(payload)
	if maxID <= 0 {
		return "", fmt.Errorf("no iterations found for pull request %s", pullRequestID)
	}

	return strconv.Itoa(maxID), nil
}

func maxIterationID(payload map[string]any) int {
	maxValue := 0
	values, _ := payload["value"].([]any)
	for _, raw := range values {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if id, ok := item["id"].(float64); ok && int(id) > maxValue {
			maxValue = int(id)
		}
	}
	return maxValue
}

func collectChangedPaths(projected map[string]any) []string {
	seen := map[string]bool{}
	paths := make([]string, 0)
	filesRaw, _ := projected["files"].([]any)
	for _, raw := range filesRaw {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		path := shared.TrimmedString(entry["path"])
		if path == "" || seen[path] {
			continue
		}
		if isFolder, ok := entry["isFolder"].(bool); ok && isFolder {
			continue
		}
		changeType := strings.ToLower(shared.TrimmedString(entry["changeType"]))
		if strings.Contains(changeType, "delete") {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func buildMatcher(pattern string, isRegexp, caseSensitive bool) (*regexp.Regexp, string, error) {
	trimmedPattern := strings.TrimSpace(pattern)
	if trimmedPattern == "" {
		return nil, "", fmt.Errorf("pattern is required")
	}

	if !isRegexp {
		return nil, trimmedPattern, nil
	}

	expression := trimmedPattern
	if !caseSensitive {
		expression = "(?i)" + expression
	}
	compiled, err := regexp.Compile(expression)
	if err != nil {
		return nil, "", fmt.Errorf("invalid regex pattern: %w", err)
	}
	return compiled, "", nil
}

func countMatches(content string, compiled *regexp.Regexp, literal string, caseSensitive bool) int {
	if compiled != nil {
		return len(compiled.FindAllStringIndex(content, -1))
	}
	needle := literal
	haystack := content
	if !caseSensitive {
		needle = strings.ToLower(needle)
		haystack = strings.ToLower(haystack)
	}
	if needle == "" {
		return 0
	}
	count := 0
	offset := 0
	for {
		index := strings.Index(haystack[offset:], needle)
		if index < 0 {
			break
		}
		count++
		offset += index + len(needle)
	}
	return count
}

func collectMatches(path, content string, compiled *regexp.Regexp, literal string, caseSensitive bool) []map[string]any {
	lines := splitLines(content)
	results := make([]map[string]any, 0)
	for lineIndex, line := range lines {
		if compiled != nil {
			locs := compiled.FindAllStringIndex(line, -1)
			for _, loc := range locs {
				results = append(results, map[string]any{
					"path":    path,
					"line":    lineIndex + 1,
					"column":  loc[0] + 1,
					"match":   line[loc[0]:loc[1]],
					"snippet": line,
				})
			}
			continue
		}

		searchLine := line
		needle := literal
		if !caseSensitive {
			searchLine = strings.ToLower(line)
			needle = strings.ToLower(literal)
		}
		if needle == "" {
			continue
		}
		offset := 0
		for {
			index := strings.Index(searchLine[offset:], needle)
			if index < 0 {
				break
			}
			actual := offset + index
			results = append(results, map[string]any{
				"path":    path,
				"line":    lineIndex + 1,
				"column":  actual + 1,
				"match":   line[actual : actual+len(needle)],
				"snippet": line,
			})
			offset = actual + len(needle)
		}
	}
	return results
}

func splitLines(content string) []string {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	if normalized == "" {
		return []string{}
	}
	return strings.Split(normalized, "\n")
}
