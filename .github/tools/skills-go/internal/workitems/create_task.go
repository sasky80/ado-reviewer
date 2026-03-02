package workitems

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"ado-reviewer/.github/tools/skills-go/internal/ado"
)

func CreateTask(organization, project, userStoryID, title, description, originalEstimate string) (map[string]any, error) {
	client, err := ado.NewClient(organization)
	if err != nil {
		return nil, err
	}

	projectName := strings.TrimSpace(project)
	storyID := strings.TrimSpace(userStoryID)
	taskTitle := strings.TrimSpace(title)
	taskDescription := strings.TrimSpace(description)

	if projectName == "" {
		return nil, fmt.Errorf("project is required")
	}
	if storyID == "" {
		return nil, fmt.Errorf("userStoryId is required")
	}
	storyIDValue, err := strconv.Atoi(storyID)
	if err != nil || storyIDValue <= 0 {
		return nil, fmt.Errorf("userStoryId must be a positive integer")
	}
	if taskTitle == "" {
		return nil, fmt.Errorf("title is required")
	}
	if taskDescription == "" {
		return nil, fmt.Errorf("description is required")
	}

	originalEstimateValue := 0.0
	hasOriginalEstimate := false
	originalEstimateTrimmed := strings.TrimSpace(originalEstimate)
	if originalEstimateTrimmed != "" {
		originalEstimateValue, err = strconv.ParseFloat(originalEstimateTrimmed, 64)
		if err != nil || originalEstimateValue < 0 {
			return nil, fmt.Errorf("originalEstimate must be a non-negative number")
		}
		hasOriginalEstimate = true
	}

	apiURL := fmt.Sprintf("https://dev.azure.com/%s/%s/_apis/wit/workitems/$Task?api-version=7.2-preview", client.EncodedOrg, url.PathEscape(projectName))
	parentURL := fmt.Sprintf("https://dev.azure.com/%s/_apis/wit/workItems/%d", client.EncodedOrg, storyIDValue)

	payload := []map[string]any{
		{"op": "add", "path": "/fields/System.Title", "value": taskTitle},
		{"op": "add", "path": "/fields/System.Description", "value": taskDescription},
		{"op": "add", "path": "/relations/-", "value": map[string]any{"rel": "System.LinkTypes.Hierarchy-Reverse", "url": parentURL}},
	}
	if hasOriginalEstimate {
		payload = append(payload, map[string]any{"op": "add", "path": "/fields/Microsoft.VSTS.Scheduling.OriginalEstimate", "value": originalEstimateValue})
	}

	response := map[string]any{}
	if err := client.PostJSONPatch(apiURL, payload, &response); err != nil {
		return nil, err
	}

	return response, nil
}
