package prlinks

import "testing"

func TestBuildPRLineLink(t *testing.T) {
	result, err := BuildPRLineLink("myorg", "My Project", "MyRepo", "42", "/src/app file.ts", "12", "")
	if err != nil {
		t.Fatalf("BuildPRLineLink returned error: %v", err)
	}

	wantURL := "https://dev.azure.com/myorg/My%20Project/_git/MyRepo/pullrequest/42?_a=files&path=/src/app%20file.ts&line=12&lineEnd=12"
	if result.URL != wantURL {
		t.Fatalf("unexpected URL\nwant: %s\n got: %s", wantURL, result.URL)
	}
	if result.Line != 12 || result.LineEnd != 12 {
		t.Fatalf("unexpected line range: %d-%d", result.Line, result.LineEnd)
	}
}

func TestBuildPRLineLink_LineValidation(t *testing.T) {
	_, err := BuildPRLineLink("myorg", "MyProject", "MyRepo", "42", "/src/app.ts", "0", "")
	if err == nil {
		t.Fatalf("expected validation error for non-positive line")
	}
}

func TestBuildPRLineLink_LineEndValidation(t *testing.T) {
	_, err := BuildPRLineLink("myorg", "MyProject", "MyRepo", "42", "/src/app.ts", "20", "10")
	if err == nil {
		t.Fatalf("expected validation error for lineEnd < line")
	}
}
