package prfiles

import "testing"

func TestBuildMatcherLiteral(t *testing.T) {
	re, literal, err := buildMatcher("needle", false, false)
	if err != nil {
		t.Fatalf("buildMatcher returned error: %v", err)
	}
	if re != nil {
		t.Fatalf("expected nil regex for literal mode")
	}
	if literal != "needle" {
		t.Fatalf("expected literal 'needle', got %q", literal)
	}
}

func TestBuildMatcherRegexInvalid(t *testing.T) {
	_, _, err := buildMatcher("[", true, true)
	if err == nil {
		t.Fatalf("expected invalid regex error")
	}
}

func TestCountMatchesLiteralCaseInsensitive(t *testing.T) {
	count := countMatches("Abc abc aBc", nil, "abc", false)
	if count != 3 {
		t.Fatalf("expected 3 matches, got %d", count)
	}
}

func TestCountMatchesRegex(t *testing.T) {
	re, _, err := buildMatcher("a.c", true, false)
	if err != nil {
		t.Fatalf("buildMatcher returned error: %v", err)
	}
	count := countMatches("abc\naxc\na c", re, "", true)
	if count != 3 {
		t.Fatalf("expected 3 regex matches, got %d", count)
	}
}

func TestCollectMatchesLiteral(t *testing.T) {
	matches := collectMatches("/file.txt", "alpha\nalpha", nil, "alpha", true)
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
	if matches[0]["line"].(int) != 1 {
		t.Fatalf("expected first match on line 1")
	}
	if matches[1]["line"].(int) != 2 {
		t.Fatalf("expected second match on line 2")
	}
}

func TestSplitLinesNormalizesCRLF(t *testing.T) {
	lines := splitLines("a\r\nb\r\nc")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	if lines[1] != "b" {
		t.Fatalf("expected second line to be 'b', got %q", lines[1])
	}
}

func TestCollectChangedPathsSkipsDeletedAndFolders(t *testing.T) {
	projected := map[string]any{
		"files": []any{
			map[string]any{"path": "/a.txt", "changeType": "add", "isFolder": false},
			map[string]any{"path": "/b", "changeType": "add", "isFolder": true},
			map[string]any{"path": "/c.txt", "changeType": "delete", "isFolder": false},
			map[string]any{"path": "/a.txt", "changeType": "edit", "isFolder": false},
		},
	}
	paths := collectChangedPaths(projected)
	if len(paths) != 1 || paths[0] != "/a.txt" {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}
