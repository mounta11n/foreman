package diff

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type LineType int

const (
	LineContext LineType = iota
	LineAdd
	LineDel
)

type DiffLine struct {
	Type    LineType
	Content string
	OldLine int
	NewLine int
}

type Hunk struct {
	Header   string
	OldStart int
	OldCount int
	NewStart int
	NewCount int
	Lines    []DiffLine
}

type FileDiff struct {
	Path     string
	IsBinary bool
	Hunks    []Hunk
	AddCount int
	DelCount int
}

var hunkHeaderRe = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

func LoadDiff(worktreePath, baseRef string) ([]FileDiff, error) {
	if baseRef == "" {
		baseRef = "main"
	}

	cmd := exec.Command("git", "-C", worktreePath, "diff", "--no-color", baseRef)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git diff failed: %s: %w", strings.TrimSpace(string(output)), err)
	}

	if len(output) == 0 {
		return nil, nil
	}

	return ParseUnifiedDiff(string(output)), nil
}

func DiffSize(worktreePath, baseRef string) (int, error) {
	if baseRef == "" {
		baseRef = "main"
	}

	cmd := exec.Command("git", "-C", worktreePath, "diff", "--no-color", baseRef)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("git diff failed: %s: %w", strings.TrimSpace(string(output)), err)
	}

	return len(output), nil
}

func ParseUnifiedDiff(raw string) []FileDiff {
	var files []FileDiff
	var current *FileDiff
	var currentHunk *Hunk
	var oldLine, newLine int

	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "diff --git ") {
			if current != nil {
				if currentHunk != nil {
					current.Hunks = append(current.Hunks, *currentHunk)
					currentHunk = nil
				}
				files = append(files, *current)
			}
			current = &FileDiff{}
			currentHunk = nil
			continue
		}

		if current == nil {
			continue
		}

		switch {
		case strings.HasPrefix(line, "--- a/"):
			current.Path = strings.TrimPrefix(line, "--- a/")
		case strings.HasPrefix(line, "--- /dev/null"):
			current.Path = ""
		case strings.HasPrefix(line, "+++ b/"):
			if current.Path == "" {
				current.Path = strings.TrimPrefix(line, "+++ b/")
			}
		case strings.HasPrefix(line, "+++ /dev/null"):
		case strings.HasPrefix(line, "Binary files "):
			current.IsBinary = true
		case strings.HasPrefix(line, "@@"):
			if currentHunk != nil {
				current.Hunks = append(current.Hunks, *currentHunk)
			}
			currentHunk = &Hunk{Header: line}
			matches := hunkHeaderRe.FindStringSubmatch(line)
			if len(matches) >= 5 {
				currentHunk.OldStart, _ = strconv.Atoi(matches[1])
				currentHunk.OldCount, _ = strconv.Atoi(matches[2])
				currentHunk.NewStart, _ = strconv.Atoi(matches[3])
				currentHunk.NewCount, _ = strconv.Atoi(matches[4])
				if currentHunk.OldCount == 0 {
					currentHunk.OldCount = 1
				}
				if currentHunk.NewCount == 0 {
					currentHunk.NewCount = 1
				}
			}
			oldLine = currentHunk.OldStart
			newLine = currentHunk.NewStart
		default:
			if currentHunk == nil {
				continue
			}
			dl := parseDiffLine(line, &oldLine, &newLine)
			currentHunk.Lines = append(currentHunk.Lines, dl)
			switch dl.Type {
			case LineAdd:
				current.AddCount++
			case LineDel:
				current.DelCount++
			}
		}
	}

	if current != nil {
		if currentHunk != nil {
			current.Hunks = append(current.Hunks, *currentHunk)
		}
		files = append(files, *current)
	}

	return files
}

func parseDiffLine(line string, oldLine, newLine *int) DiffLine {
	if len(line) == 0 {
		dl := DiffLine{Type: LineContext, OldLine: *oldLine, NewLine: *newLine}
		*oldLine++
		*newLine++
		return dl
	}

	switch line[0] {
	case '+':
		dl := DiffLine{Type: LineAdd, Content: line[1:], NewLine: *newLine}
		*newLine++
		return dl
	case '-':
		dl := DiffLine{Type: LineDel, Content: line[1:], OldLine: *oldLine}
		*oldLine++
		return dl
	default:
		content := line
		if len(line) > 0 && line[0] == ' ' {
			content = line[1:]
		}
		dl := DiffLine{Type: LineContext, Content: content, OldLine: *oldLine, NewLine: *newLine}
		*oldLine++
		*newLine++
		return dl
	}
}
