package workitems

import "testing"

func TestCreateTask_Validation(t *testing.T) {
	t.Setenv("ADO_PAT_testorg", "token")

	testCases := []struct {
		name             string
		org              string
		project          string
		storyID          string
		title            string
		desc             string
		originalEstimate string
		wantErr          string
	}{
		{
			name:             "project required",
			org:              "testorg",
			project:          "",
			storyID:          "2",
			title:            "Task title",
			desc:             "Task description",
			originalEstimate: "",
			wantErr:          "project is required",
		},
		{
			name:             "user story id required",
			org:              "testorg",
			project:          "AdoApi",
			storyID:          "",
			title:            "Task title",
			desc:             "Task description",
			originalEstimate: "",
			wantErr:          "userStoryId is required",
		},
		{
			name:             "user story id must be positive integer",
			org:              "testorg",
			project:          "AdoApi",
			storyID:          "abc",
			title:            "Task title",
			desc:             "Task description",
			originalEstimate: "",
			wantErr:          "userStoryId must be a positive integer",
		},
		{
			name:             "title required",
			org:              "testorg",
			project:          "AdoApi",
			storyID:          "2",
			title:            "",
			desc:             "Task description",
			originalEstimate: "",
			wantErr:          "title is required",
		},
		{
			name:             "description required",
			org:              "testorg",
			project:          "AdoApi",
			storyID:          "2",
			title:            "Task title",
			desc:             "",
			originalEstimate: "",
			wantErr:          "description is required",
		},
		{
			name:             "original estimate must be non-negative number",
			org:              "testorg",
			project:          "AdoApi",
			storyID:          "2",
			title:            "Task title",
			desc:             "Task description",
			originalEstimate: "-1",
			wantErr:          "originalEstimate must be a non-negative number",
		},
		{
			name:             "original estimate must be number",
			org:              "testorg",
			project:          "AdoApi",
			storyID:          "2",
			title:            "Task title",
			desc:             "Task description",
			originalEstimate: "abc",
			wantErr:          "originalEstimate must be a non-negative number",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := CreateTask(testCase.org, testCase.project, testCase.storyID, testCase.title, testCase.desc, testCase.originalEstimate)
			if err == nil || err.Error() != testCase.wantErr {
				t.Fatalf("expected error %q, got: %v", testCase.wantErr, err)
			}
		})
	}
}
