package board

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

type StatusWatcher struct {
	TicketID    TicketID
	ForemanPath string
	LastStatus  TicketStatus
}

func NewStatusWatcher(ticketID TicketID, foremanPath string) *StatusWatcher {
	return &StatusWatcher{
		TicketID:    ticketID,
		ForemanPath: foremanPath,
		LastStatus:  StatusTodo,
	}
}

func (w *StatusWatcher) Path() string {
	return filepath.Join(w.ForemanPath, "tasks", string(w.TicketID), "status.md")
}

func ParseStatusFromFile(path string) (TicketStatus, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return ParseStatusFromContent(string(content)), nil
}

func ParseStatusFromContent(content string) TicketStatus {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "status:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				status := strings.TrimSpace(parts[1])
				status = strings.Trim(status, "\"")
				return MapStatusFromMarkdown(status)
			}
		}
	}
	return ""
}

func MapStatusFromMarkdown(mdStatus string) TicketStatus {
	switch mdStatus {
	case "in-progress", "in_progress":
		return StatusInProgress
	case "review":
		return StatusReview
	case "completed":
		return StatusDone
	case "todo":
		return StatusTodo
	default:
		return ""
	}
}

func ExtractQuestionsFromContent(content string) bool {
	lines := strings.Split(content, "\n")
	inFrontmatter := false
	frontmatterEnd := 0

	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			if !inFrontmatter {
				inFrontmatter = true
			} else {
				frontmatterEnd = i
				break
			}
		}
	}

	body := ""
	if frontmatterEnd > 0 && frontmatterEnd < len(lines) {
		body = strings.Join(lines[frontmatterEnd+1:], " ")
	} else {
		body = strings.Join(lines, " ")
	}

	questionPatterns := []string{
		"?",
		"question:",
		"questions:",
		"has_questions:",
		"[ ]",
		"todo",
		"unresolved",
		"open question",
	}

	bodyLower := strings.ToLower(body)
	for _, pattern := range questionPatterns {
		if strings.Contains(bodyLower, pattern) {
			return true
		}
	}

	return false
}

type StatusUpdate struct {
	TicketID     TicketID
	Status       TicketStatus
	HasQuestions bool
	Timestamp    time.Time
}
