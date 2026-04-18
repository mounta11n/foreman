package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/techdufus/openkanban/internal/board"
	"gopkg.in/yaml.v3"
)

const (
	TaskDirPrefix = ".foreman"
	TasksSubdir   = "tasks"
	LegacySubdir  = "_legacy"
	TaskFile      = "task.md"
	StatusFile    = "status.md"
)

type TaskFrontmatter struct {
	ID        board.TicketID     `yaml:"id"`
	ProjectID string             `yaml:"project_id"`
	Title     string             `yaml:"title"`
	Status    board.TicketStatus `yaml:"status"`
	Worktree  string             `yaml:"worktree,omitempty"`
	Agent     string             `yaml:"agent,omitempty"`
	Base      string             `yaml:"base,omitempty"`
	Labels    []string           `yaml:"labels,omitempty"`
	CreatedAt time.Time          `yaml:"created_at"`
	UpdatedAt time.Time          `yaml:"updated_at"`
}

type StatusFrontmatter struct {
	Status    board.TicketStatus `yaml:"status"`
	BlockedBy []board.TicketID   `yaml:"blocked_by,omitempty"`
}

var tasksBaseDirOverride string

func SetTasksBaseDir(dir string) {
	tasksBaseDirOverride = dir
}

func TasksBaseDir() (string, error) {
	if tasksBaseDirOverride != "" {
		return tasksBaseDirOverride, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	return filepath.Join(cwd, TaskDirPrefix, TasksSubdir), nil
}

func TaskDir(id board.TicketID) (string, error) {
	base, err := TasksBaseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, string(id)), nil
}

func TaskPath(id board.TicketID) (string, error) {
	dir, err := TaskDir(id)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, TaskFile), nil
}

func StatusPath(id board.TicketID) (string, error) {
	dir, err := TaskDir(id)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, StatusFile), nil
}

func TicketToTaskFrontmatter(t *board.Ticket) TaskFrontmatter {
	return TaskFrontmatter{
		ID:        t.ID,
		ProjectID: t.ProjectID,
		Title:     t.Title,
		Status:    t.Status,
		Worktree:  t.WorktreePath,
		Agent:     t.AgentType,
		Base:      t.BaseBranch,
		Labels:    t.Labels,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

func TaskFrontmatterToTicket(fm TaskFrontmatter, body string) *board.Ticket {
	return &board.Ticket{
		ID:           fm.ID,
		ProjectID:    fm.ProjectID,
		Title:        fm.Title,
		Description:  body,
		Status:       fm.Status,
		WorktreePath: fm.Worktree,
		AgentType:    fm.Agent,
		BaseBranch:   fm.Base,
		Labels:       fm.Labels,
		CreatedAt:    fm.CreatedAt,
		UpdatedAt:    fm.UpdatedAt,
	}
}

func RenderTaskMD(fm TaskFrontmatter, body string) ([]byte, error) {
	var sb strings.Builder
	sb.WriteString("---\n")

	data, err := yaml.Marshal(fm)
	if err != nil {
		return nil, fmt.Errorf("marshal frontmatter: %w", err)
	}
	sb.Write(data)
	sb.WriteString("---\n")

	if body != "" {
		sb.WriteString("\n")
		sb.WriteString(body)
		sb.WriteString("\n")
	}

	return []byte(sb.String()), nil
}

func ParseTaskMD(data []byte) (TaskFrontmatter, string, error) {
	content := string(data)

	if !strings.HasPrefix(content, "---\n") {
		return TaskFrontmatter{}, "", fmt.Errorf("task file must start with YAML frontmatter")
	}

	endIdx := strings.Index(content[4:], "\n---")
	if endIdx == -1 {
		return TaskFrontmatter{}, "", fmt.Errorf("missing closing frontmatter delimiter")
	}

	fmStr := content[4 : 4+endIdx]
	body := strings.TrimPrefix(content[4+endIdx+5:], "\n")
	body = strings.TrimRight(body, "\n")

	var fm TaskFrontmatter
	if err := yaml.Unmarshal([]byte(fmStr), &fm); err != nil {
		return TaskFrontmatter{}, "", fmt.Errorf("parse frontmatter: %w", err)
	}

	return fm, body, nil
}

func RenderStatusMD(sf StatusFrontmatter) ([]byte, error) {
	var sb strings.Builder
	sb.WriteString("---\n")

	data, err := yaml.Marshal(sf)
	if err != nil {
		return nil, fmt.Errorf("marshal status frontmatter: %w", err)
	}
	sb.Write(data)
	sb.WriteString("---\n")

	return []byte(sb.String()), nil
}

func ParseStatusMD(data []byte) (StatusFrontmatter, error) {
	content := string(data)

	if !strings.HasPrefix(content, "---\n") {
		return StatusFrontmatter{}, fmt.Errorf("status file must start with YAML frontmatter")
	}

	endIdx := strings.Index(content[4:], "\n---")
	if endIdx == -1 {
		return StatusFrontmatter{}, fmt.Errorf("missing closing frontmatter delimiter")
	}

	fmStr := content[4 : 4+endIdx]

	var sf StatusFrontmatter
	if err := yaml.Unmarshal([]byte(fmStr), &sf); err != nil {
		return StatusFrontmatter{}, fmt.Errorf("parse status frontmatter: %w", err)
	}

	return sf, nil
}
