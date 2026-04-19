package diff

import (
	"strconv"
	"testing"
)

func TestParseUnifiedDiff(t *testing.T) {
	raw := `diff --git a/main.go b/main.go
--- a/main.go
+++ b/main.go
@@ -1,5 +1,6 @@
 package main
 
 import (
+	"fmt"
 )
 
 func main() {
@@ -10,3 +11,3 @@
 	println("hello")
-	println("world")
+	println("universe")
 }
`

	files := ParseUnifiedDiff(raw)

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	f := files[0]
	if f.Path != "main.go" {
		t.Errorf("expected path 'main.go', got %q", f.Path)
	}
	if f.IsBinary {
		t.Error("expected non-binary file")
	}
	if f.AddCount != 2 {
		t.Errorf("expected 2 additions, got %d", f.AddCount)
	}
	if f.DelCount != 1 {
		t.Errorf("expected 1 deletion, got %d", f.DelCount)
	}
	if len(f.Hunks) != 2 {
		t.Fatalf("expected 2 hunks, got %d", len(f.Hunks))
	}

	h1 := f.Hunks[0]
	if h1.OldStart != 1 {
		t.Errorf("expected old start 1, got %d", h1.OldStart)
	}
	if h1.NewStart != 1 {
		t.Errorf("expected new start 1, got %d", h1.NewStart)
	}
	if len(h1.Lines) != 7 {
		t.Fatalf("expected 7 lines in hunk 1, got %d", len(h1.Lines))
	}

	addLine := h1.Lines[3]
	if addLine.Type != LineAdd {
		t.Errorf("expected add line, got type %d", addLine.Type)
	}
	if addLine.Content != "\t\"fmt\"" {
		t.Errorf("expected content '\\t\"fmt\"', got %q", addLine.Content)
	}

	h2 := f.Hunks[1]
	delLine := h2.Lines[1]
	if delLine.Type != LineDel {
		t.Errorf("expected del line, got type %d", delLine.Type)
	}
	addLine2 := h2.Lines[2]
	if addLine2.Type != LineAdd {
		t.Errorf("expected add line, got type %d", addLine2.Type)
	}
}

func TestParseUnifiedDiffEmpty(t *testing.T) {
	files := ParseUnifiedDiff("")
	if len(files) != 0 {
		t.Errorf("expected 0 files for empty diff, got %d", len(files))
	}
}

func TestParseUnifiedDiffBinary(t *testing.T) {
	raw := `diff --git a/image.png b/image.png
Binary files /dev/null and b/image.png differ
`
	files := ParseUnifiedDiff(raw)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if !files[0].IsBinary {
		t.Error("expected binary file")
	}
}

func TestParseUnifiedDiffMultipleFiles(t *testing.T) {
	raw := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,3 +1,3 @@
 package a
-func Old() {}
+func New() {}

diff --git a/b.go b/b.go
--- a/b.go
+++ b/b.go
@@ -1,3 +1,3 @@
 package b
-func OldB() {}
+func NewB() {}
`

	files := ParseUnifiedDiff(raw)
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}
	if files[0].Path != "a.go" {
		t.Errorf("expected first file 'a.go', got %q", files[0].Path)
	}
	if files[1].Path != "b.go" {
		t.Errorf("expected second file 'b.go', got %q", files[1].Path)
	}
}

func TestParseUnifiedDiffNewFile(t *testing.T) {
	raw := `diff --git a/new_file.go b/new_file.go
--- /dev/null
+++ b/new_file.go
@@ -0,0 +1,5 @@
+package main
+
+func main() {
+	println("hello")
+}
`

	files := ParseUnifiedDiff(raw)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	f := files[0]
	if f.AddCount != 5 {
		t.Errorf("expected 5 additions, got %d", f.AddCount)
	}
	if f.DelCount != 0 {
		t.Errorf("expected 0 deletions, got %d", f.DelCount)
	}
}

func TestHunkHeaderRegex(t *testing.T) {
	tests := []struct {
		input    string
		oldStart int
		oldCount int
		newStart int
		newCount int
	}{
		{"@@ -1,5 +1,6 @@", 1, 5, 1, 6},
		{"@@ -0,0 +1,5 @@", 0, 0, 1, 5},
		{"@@ -10 +10 @@", 10, 0, 10, 0},
	}

	for _, tt := range tests {
		matches := hunkHeaderRe.FindStringSubmatch(tt.input)
		if len(matches) < 5 {
			t.Errorf("failed to match hunk header: %s", tt.input)
			continue
		}
		oldStart, _ := strconv.Atoi(matches[1])
		if oldStart != tt.oldStart {
			t.Errorf("expected oldStart %d, got %d", tt.oldStart, oldStart)
		}
	}
}

func TestDiffLineTypes(t *testing.T) {
	tests := []struct {
		prefix  byte
		want    LineType
		content string
	}{
		{'+', LineAdd, "added line"},
		{'-', LineDel, "deleted line"},
		{' ', LineContext, "context line"},
	}

	for _, tt := range tests {
		oldLine := 1
		newLine := 1
		line := string(tt.prefix) + tt.content
		dl := parseDiffLine(line, &oldLine, &newLine)
		if dl.Type != tt.want {
			t.Errorf("expected type %d for prefix %c, got %d", tt.want, tt.prefix, dl.Type)
		}
		if dl.Content != tt.content {
			t.Errorf("expected content %q, got %q", tt.content, dl.Content)
		}
	}
}
