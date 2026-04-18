package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/techdufus/openkanban/internal/board"
)

func TestRenderParseTaskMD_Roundtrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	fm := TaskFrontmatter{
		ID:        board.TicketID("test-123"),
		ProjectID: "project-1",
		Title:     "Test Task",
		Status:    board.StatusBacklog,
		Worktree:  ".foreman/worktrees/test-123",
		Agent:     "opencode",
		Base:      "main",
		Labels:    []string{"bug", "urgent"},
		CreatedAt: now,
		UpdatedAt: now,
	}

	body := "This is the task description.\n\nIt has multiple paragraphs."

	data, err := RenderTaskMD(fm, body)
	if err != nil {
		t.Fatalf("RenderTaskMD error: %v", err)
	}

	parsedFM, parsedBody, err := ParseTaskMD(data)
	if err != nil {
		t.Fatalf("ParseTaskMD error: %v", err)
	}

	if parsedFM.ID != fm.ID {
		t.Errorf("ID = %q; want %q", parsedFM.ID, fm.ID)
	}
	if parsedFM.ProjectID != fm.ProjectID {
		t.Errorf("ProjectID = %q; want %q", parsedFM.ProjectID, fm.ProjectID)
	}
	if parsedFM.Title != fm.Title {
		t.Errorf("Title = %q; want %q", parsedFM.Title, fm.Title)
	}
	if parsedFM.Status != fm.Status {
		t.Errorf("Status = %q; want %q", parsedFM.Status, fm.Status)
	}
	if parsedFM.Worktree != fm.Worktree {
		t.Errorf("Worktree = %q; want %q", parsedFM.Worktree, fm.Worktree)
	}
	if parsedFM.Agent != fm.Agent {
		t.Errorf("Agent = %q; want %q", parsedFM.Agent, fm.Agent)
	}
	if parsedFM.Base != fm.Base {
		t.Errorf("Base = %q; want %q", parsedFM.Base, fm.Base)
	}
	if len(parsedFM.Labels) != len(fm.Labels) {
		t.Errorf("Labels length = %d; want %d", len(parsedFM.Labels), len(fm.Labels))
	}
	for i, label := range parsedFM.Labels {
		if label != fm.Labels[i] {
			t.Errorf("Labels[%d] = %q; want %q", i, label, fm.Labels[i])
		}
	}
	if !parsedFM.CreatedAt.Equal(fm.CreatedAt) {
		t.Errorf("CreatedAt = %v; want %v", parsedFM.CreatedAt, fm.CreatedAt)
	}
	if !parsedFM.UpdatedAt.Equal(fm.UpdatedAt) {
		t.Errorf("UpdatedAt = %v; want %v", parsedFM.UpdatedAt, fm.UpdatedAt)
	}
	if parsedBody != body {
		t.Errorf("Body = %q; want %q", parsedBody, body)
	}
}

func TestRenderParseTaskMD_EmptyBody(t *testing.T) {
	fm := TaskFrontmatter{
		ID:        board.TicketID("minimal-task"),
		ProjectID: "project-1",
		Title:     "Minimal",
		Status:    board.StatusInProgress,
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		UpdatedAt: time.Now().UTC().Truncate(time.Second),
	}

	data, err := RenderTaskMD(fm, "")
	if err != nil {
		t.Fatalf("RenderTaskMD error: %v", err)
	}

	parsedFM, parsedBody, err := ParseTaskMD(data)
	if err != nil {
		t.Fatalf("ParseTaskMD error: %v", err)
	}

	if parsedFM.ID != fm.ID {
		t.Errorf("ID = %q; want %q", parsedFM.ID, fm.ID)
	}
	if parsedBody != "" {
		t.Errorf("Body should be empty; got %q", parsedBody)
	}
}

func TestRenderParseStatusMD_Roundtrip(t *testing.T) {
	sf := StatusFrontmatter{
		Status:    board.StatusInProgress,
		BlockedBy: []board.TicketID{"task-1", "task-2"},
	}

	data, err := RenderStatusMD(sf)
	if err != nil {
		t.Fatalf("RenderStatusMD error: %v", err)
	}

	parsedSF, err := ParseStatusMD(data)
	if err != nil {
		t.Fatalf("ParseStatusMD error: %v", err)
	}

	if parsedSF.Status != sf.Status {
		t.Errorf("Status = %q; want %q", parsedSF.Status, sf.Status)
	}
	if len(parsedSF.BlockedBy) != len(sf.BlockedBy) {
		t.Errorf("BlockedBy length = %d; want %d", len(parsedSF.BlockedBy), len(sf.BlockedBy))
	}
}

func TestMarkdownTaskStore_CRUD(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewMarkdownTaskStore(tmpDir)

	ticket := board.NewTicket("Test Task", "project-1")
	ticket.Description = "Task description"
	ticket.WorktreePath = ".foreman/worktrees/test"
	ticket.AgentType = "opencode"
	ticket.BaseBranch = "main"
	ticket.Labels = []string{"bug", "frontend"}
	ticket.BlockedBy = []board.TicketID{"other-1"}

	if err := store.Create(ticket); err != nil {
		t.Fatalf("Create error: %v", err)
	}

	retrieved, err := store.Get(ticket.ID)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}

	if retrieved.Title != ticket.Title {
		t.Errorf("Title = %q; want %q", retrieved.Title, ticket.Title)
	}
	if retrieved.Description != ticket.Description {
		t.Errorf("Description = %q; want %q", retrieved.Description, ticket.Description)
	}
	if retrieved.WorktreePath != ticket.WorktreePath {
		t.Errorf("WorktreePath = %q; want %q", retrieved.WorktreePath, ticket.WorktreePath)
	}
	if retrieved.AgentType != ticket.AgentType {
		t.Errorf("AgentType = %q; want %q", retrieved.AgentType, ticket.AgentType)
	}
	if retrieved.BaseBranch != ticket.BaseBranch {
		t.Errorf("BaseBranch = %q; want %q", retrieved.BaseBranch, ticket.BaseBranch)
	}
	if len(retrieved.Labels) != len(ticket.Labels) {
		t.Errorf("Labels length = %d; want %d", len(retrieved.Labels), len(ticket.Labels))
	}
	if len(retrieved.BlockedBy) != len(ticket.BlockedBy) {
		t.Errorf("BlockedBy length = %d; want %d", len(retrieved.BlockedBy), len(ticket.BlockedBy))
	}

	ticket.Title = "Updated Title"
	ticket.Status = board.StatusInProgress
	if err := store.Update(ticket); err != nil {
		t.Fatalf("Update error: %v", err)
	}

	updated, err := store.Get(ticket.ID)
	if err != nil {
		t.Fatalf("Get after update error: %v", err)
	}
	if updated.Title != "Updated Title" {
		t.Errorf("Title after update = %q; want %q", updated.Title, "Updated Title")
	}
	if updated.Status != board.StatusInProgress {
		t.Errorf("Status after update = %q; want %q", updated.Status, board.StatusInProgress)
	}

	tickets, err := store.List()
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(tickets) != 1 {
		t.Errorf("List count = %d; want 1", len(tickets))
	}

	if err := store.Delete(ticket.ID); err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	_, err = store.Get(ticket.ID)
	if err != board.ErrTicketNotFound {
		t.Errorf("Get after delete: error = %v; want ErrTicketNotFound", err)
	}

	tickets, err = store.List()
	if err != nil {
		t.Fatalf("List after delete error: %v", err)
	}
	if len(tickets) != 0 {
		t.Errorf("List count after delete = %d; want 0", len(tickets))
	}
}

func TestMarkdownTaskStore_GetNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewMarkdownTaskStore(tmpDir)

	_, err := store.Get(board.TicketID("nonexistent"))
	if err != board.ErrTicketNotFound {
		t.Errorf("Get nonexistent: error = %v; want ErrTicketNotFound", err)
	}
}

func TestMarkdownTaskStore_DeleteNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewMarkdownTaskStore(tmpDir)

	err := store.Delete(board.TicketID("nonexistent"))
	if err != board.ErrTicketNotFound {
		t.Errorf("Delete nonexistent: error = %v; want ErrTicketNotFound", err)
	}
}

func TestMarkdownTaskStore_MultipleTasks(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewMarkdownTaskStore(tmpDir)

	for i := 0; i < 5; i++ {
		ticket := board.NewTicket("Task "+string(rune('A'+i)), "project-1")
		ticket.Status = board.StatusBacklog
		if err := store.Create(ticket); err != nil {
			t.Fatalf("Create task %d error: %v", i, err)
		}
	}

	tickets, err := store.List()
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(tickets) != 5 {
		t.Errorf("List count = %d; want 5", len(tickets))
	}
}

func TestLegacyJSONTicketStore_LoadProject(t *testing.T) {
	tmpDir := t.TempDir()
	ticketsDir := filepath.Join(tmpDir, "tickets")
	os.MkdirAll(ticketsDir, 0755)

	jsonData := `{"project_id":"project-1","tickets":{"T-001":{"id":"T-001","project_id":"project-1","title":"Old Ticket","status":"backlog","use_worktree":true,"priority":3,"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","agent_status":"none","labels":["bug"]}}}`
	ticketPath := filepath.Join(ticketsDir, "project-1.json")
	if err := os.WriteFile(ticketPath, []byte(jsonData), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	legacy := NewLegacyJSONTicketStore(tmpDir)
	tickets, err := legacy.LoadProject("project-1")
	if err != nil {
		t.Fatalf("LoadProject error: %v", err)
	}

	if len(tickets) != 1 {
		t.Fatalf("expected 1 ticket; got %d", len(tickets))
	}

	if tickets[0].Title != "Old Ticket" {
		t.Errorf("Title = %q; want %q", tickets[0].Title, "Old Ticket")
	}
	if tickets[0].Status != board.StatusBacklog {
		t.Errorf("Status = %q; want %q", tickets[0].Status, board.StatusBacklog)
	}
}

func TestLegacyJSONTicketStore_ArchiveProject(t *testing.T) {
	tmpDir := t.TempDir()
	ticketsDir := filepath.Join(tmpDir, "tickets")
	os.MkdirAll(ticketsDir, 0755)

	jsonData := `{"project_id":"project-1","tickets":{}}`
	ticketPath := filepath.Join(ticketsDir, "project-1.json")
	if err := os.WriteFile(ticketPath, []byte(jsonData), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	legacy := NewLegacyJSONTicketStore(tmpDir)
	if err := legacy.ArchiveProject("project-1"); err != nil {
		t.Fatalf("ArchiveProject error: %v", err)
	}

	if _, err := os.Stat(ticketPath); !os.IsNotExist(err) {
		t.Error("original file should be removed after archiving")
	}

	legacyDir := filepath.Join(tmpDir, ".foreman", "_legacy")
	archivedPath := filepath.Join(legacyDir, "project-1.json")
	if _, err := os.Stat(archivedPath); os.IsNotExist(err) {
		t.Error("archived file should exist")
	}
}

func TestLegacyJSONTicketStore_HasLegacyData(t *testing.T) {
	t.Run("with legacy data", func(t *testing.T) {
		tmpDir := t.TempDir()
		ticketsDir := filepath.Join(tmpDir, "tickets")
		os.MkdirAll(ticketsDir, 0755)
		os.WriteFile(filepath.Join(ticketsDir, "project-1.json"), []byte("{}"), 0644)

		legacy := NewLegacyJSONTicketStore(tmpDir)
		has, err := legacy.HasLegacyData()
		if err != nil {
			t.Fatalf("HasLegacyData error: %v", err)
		}
		if !has {
			t.Error("expected HasLegacyData to return true")
		}
	})

	t.Run("without legacy data", func(t *testing.T) {
		tmpDir := t.TempDir()

		legacy := NewLegacyJSONTicketStore(tmpDir)
		has, err := legacy.HasLegacyData()
		if err != nil {
			t.Fatalf("HasLegacyData error: %v", err)
		}
		if has {
			t.Error("expected HasLegacyData to return false")
		}
	})
}

func TestTicketToTaskFrontmatter_Roundtrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	ticket := &board.Ticket{
		ID:           board.TicketID("test-456"),
		ProjectID:    "project-2",
		Title:        "Frontmatter Test",
		Description:  "Body content here",
		Status:       board.StatusInProgress,
		WorktreePath: ".foreman/worktrees/test-456",
		AgentType:    "opencode",
		BaseBranch:   "main",
		Labels:       []string{"feature"},
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	fm := TicketToTaskFrontmatter(ticket)
	reconstructed := TaskFrontmatterToTicket(fm, ticket.Description)

	if reconstructed.ID != ticket.ID {
		t.Errorf("ID mismatch: got %q, want %q", reconstructed.ID, ticket.ID)
	}
	if reconstructed.Title != ticket.Title {
		t.Errorf("Title mismatch: got %q, want %q", reconstructed.Title, ticket.Title)
	}
	if reconstructed.Description != ticket.Description {
		t.Errorf("Description mismatch: got %q, want %q", reconstructed.Description, ticket.Description)
	}
	if reconstructed.WorktreePath != ticket.WorktreePath {
		t.Errorf("WorktreePath mismatch: got %q, want %q", reconstructed.WorktreePath, ticket.WorktreePath)
	}
	if reconstructed.AgentType != ticket.AgentType {
		t.Errorf("AgentType mismatch: got %q, want %q", reconstructed.AgentType, ticket.AgentType)
	}
	if reconstructed.BaseBranch != ticket.BaseBranch {
		t.Errorf("BaseBranch mismatch: got %q, want %q", reconstructed.BaseBranch, ticket.BaseBranch)
	}
}
