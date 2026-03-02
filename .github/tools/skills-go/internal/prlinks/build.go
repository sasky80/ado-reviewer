package prlinks

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type BuildResult struct {
	Organization  string `json:"organization"`
	Project       string `json:"project"`
	RepositoryID  string `json:"repositoryId"`
	PullRequestID string `json:"pullRequestId"`
	FilePath      string `json:"filePath"`
	Line          int    `json:"line"`
	LineEnd       int    `json:"lineEnd"`
	URL           string `json:"url"`
}

func BuildPRLineLink(organization, project, repositoryID, pullRequestID, filePath, line, lineEnd string) (BuildResult, error) {
	org := strings.TrimSpace(organization)
	proj := strings.TrimSpace(project)
	repo := strings.TrimSpace(repositoryID)
	pr := strings.TrimSpace(pullRequestID)
	path := strings.TrimSpace(filePath)

	if org == "" || proj == "" || repo == "" || pr == "" || path == "" {
		return BuildResult{}, fmt.Errorf("organization, project, repositoryId, pullRequestId, and filePath are required")
	}

	lineValue, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || lineValue <= 0 {
		return BuildResult{}, fmt.Errorf("line must be a positive integer")
	}

	lineEndInput := strings.TrimSpace(lineEnd)
	lineEndValue := lineValue
	if lineEndInput != "" {
		lineEndValue, err = strconv.Atoi(lineEndInput)
		if err != nil || lineEndValue <= 0 {
			return BuildResult{}, fmt.Errorf("lineEnd must be a positive integer")
		}
	}

	if lineEndValue < lineValue {
		return BuildResult{}, fmt.Errorf("lineEnd must be greater than or equal to line")
	}

	encodedPath := strings.ReplaceAll(url.PathEscape(path), "%2F", "/")
	link := fmt.Sprintf("https://dev.azure.com/%s/%s/_git/%s/pullrequest/%s?_a=files&path=%s&line=%d&lineEnd=%d",
		url.PathEscape(org),
		url.PathEscape(proj),
		url.PathEscape(repo),
		url.PathEscape(pr),
		encodedPath,
		lineValue,
		lineEndValue,
	)

	return BuildResult{
		Organization:  org,
		Project:       proj,
		RepositoryID:  repo,
		PullRequestID: pr,
		FilePath:      path,
		Line:          lineValue,
		LineEnd:       lineEndValue,
		URL:           link,
	}, nil
}
