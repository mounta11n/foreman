package storage

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/techdufus/openkanban/internal/board"
)

type TaskStore interface {
	List() ([]*board.Ticket, error)
	Get(id board.TicketID) (*board.Ticket, error)
	Create(ticket *board.Ticket) error
	Update(ticket *board.Ticket) error
	Delete(id board.TicketID) error
}

type MarkdownTaskStore struct {
	baseDir string
}

func NewMarkdownTaskStore(baseDir string) *MarkdownTaskStore {
	return &MarkdownTaskStore{baseDir: baseDir}
}

func (s *MarkdownTaskStore) ensureDir(id board.TicketID) error {
	dir := filepath.Join(s.baseDir, string(id))
	return os.MkdirAll(dir, 0755)
}

func (s *MarkdownTaskStore) List() ([]*board.Ticket, error) {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read tasks directory: %w", err)
	}

	var tickets []*board.Ticket
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		taskFile := filepath.Join(s.baseDir, entry.Name(), TaskFile)
		data, err := os.ReadFile(taskFile)
		if err != nil {
			continue
		}

		fm, body, err := ParseTaskMD(data)
		if err != nil {
			log.Printf("warning: skipping task %s: %v", entry.Name(), err)
			continue
		}

		ticket := TaskFrontmatterToTicket(fm, body)

		statusFile := filepath.Join(s.baseDir, entry.Name(), StatusFile)
		sData, err := os.ReadFile(statusFile)
		if err == nil {
			sf, err := ParseStatusMD(sData)
			if err == nil {
				ticket.Status = sf.Status
				ticket.BlockedBy = sf.BlockedBy
			}
		}

		tickets = append(tickets, ticket)
	}
	return tickets, nil
}

func (s *MarkdownTaskStore) Get(id board.TicketID) (*board.Ticket, error) {
	taskFile := filepath.Join(s.baseDir, string(id), TaskFile)
	data, err := os.ReadFile(taskFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, board.ErrTicketNotFound
		}
		return nil, fmt.Errorf("read task file: %w", err)
	}

	fm, body, err := ParseTaskMD(data)
	if err != nil {
		return nil, fmt.Errorf("parse task file: %w", err)
	}

	ticket := TaskFrontmatterToTicket(fm, body)

	statusFile := filepath.Join(s.baseDir, string(id), StatusFile)
	sData, err := os.ReadFile(statusFile)
	if err == nil {
		sf, err := ParseStatusMD(sData)
		if err == nil {
			ticket.Status = sf.Status
			ticket.BlockedBy = sf.BlockedBy
		}
	}

	return ticket, nil
}

func (s *MarkdownTaskStore) Create(ticket *board.Ticket) error {
	if err := s.ensureDir(ticket.ID); err != nil {
		return fmt.Errorf("create task directory: %w", err)
	}
	return s.writeTicket(ticket)
}

func (s *MarkdownTaskStore) Update(ticket *board.Ticket) error {
	taskFile := filepath.Join(s.baseDir, string(ticket.ID), TaskFile)
	if _, err := os.Stat(taskFile); os.IsNotExist(err) {
		return board.ErrTicketNotFound
	}
	return s.writeTicket(ticket)
}

func (s *MarkdownTaskStore) Delete(id board.TicketID) error {
	dir := filepath.Join(s.baseDir, string(id))
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return board.ErrTicketNotFound
	}
	return os.RemoveAll(dir)
}

func (s *MarkdownTaskStore) writeTicket(ticket *board.Ticket) error {
	fm := TicketToTaskFrontmatter(ticket)
	body := ticket.Description

	data, err := RenderTaskMD(fm, body)
	if err != nil {
		return fmt.Errorf("render task markdown: %w", err)
	}

	taskFile := filepath.Join(s.baseDir, string(ticket.ID), TaskFile)
	if err := os.WriteFile(taskFile, data, 0644); err != nil {
		return fmt.Errorf("write task file: %w", err)
	}

	sf := StatusFrontmatter{
		Status:    ticket.Status,
		BlockedBy: ticket.BlockedBy,
	}
	statusData, err := RenderStatusMD(sf)
	if err != nil {
		return fmt.Errorf("render status markdown: %w", err)
	}

	statusFile := filepath.Join(s.baseDir, string(ticket.ID), StatusFile)
	if err := os.WriteFile(statusFile, statusData, 0644); err != nil {
		return fmt.Errorf("write status file: %w", err)
	}

	return nil
}

type LegacyJSONTicketStore struct {
	configDir string
}

type jsonTicketStore struct {
	ProjectID string                           `json:"project_id"`
	Tickets   map[board.TicketID]*board.Ticket `json:"tickets"`
	UpdatedAt time.Time                        `json:"updated_at"`
}

func NewLegacyJSONTicketStore(configDir string) *LegacyJSONTicketStore {
	return &LegacyJSONTicketStore{configDir: configDir}
}

func (s *LegacyJSONTicketStore) filePath(projectID string) string {
	return filepath.Join(s.configDir, "tickets", projectID+".json")
}

func (s *LegacyJSONTicketStore) LoadAll() (map[string][]*board.Ticket, error) {
	ticketsDir := filepath.Join(s.configDir, "tickets")
	entries, err := os.ReadDir(ticketsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read tickets directory: %w", err)
	}

	result := make(map[string][]*board.Ticket)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		data, err := os.ReadFile(filepath.Join(ticketsDir, entry.Name()))
		if err != nil {
			continue
		}

		var store jsonTicketStore
		if err := json.Unmarshal(data, &store); err != nil {
			continue
		}

		var tickets []*board.Ticket
		for _, t := range store.Tickets {
			tickets = append(tickets, t)
		}
		result[store.ProjectID] = tickets
	}
	return result, nil
}

func (s *LegacyJSONTicketStore) LoadProject(projectID string) ([]*board.Ticket, error) {
	data, err := os.ReadFile(s.filePath(projectID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read legacy file: %w", err)
	}

	var store jsonTicketStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("parse legacy file: %w", err)
	}

	var tickets []*board.Ticket
	for _, t := range store.Tickets {
		if t.Status == "backlog" {
			t.Status = "todo"
		}
		tickets = append(tickets, t)
	}
	return tickets, nil
}

func (s *LegacyJSONTicketStore) ArchiveProject(projectID string) error {
	srcPath := s.filePath(projectID)
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return nil
	}

	legacyDir := filepath.Join(s.configDir, TaskDirPrefix, LegacySubdir)
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		return fmt.Errorf("create legacy directory: %w", err)
	}

	dstPath := filepath.Join(legacyDir, projectID+".json")
	if _, err := os.Stat(dstPath); err == nil {
		dstPath = filepath.Join(legacyDir, fmt.Sprintf("%s_%d.json", projectID, time.Now().Unix()))
	}

	return os.Rename(srcPath, dstPath)
}

func (s *LegacyJSONTicketStore) HasLegacyData() (bool, error) {
	ticketsDir := filepath.Join(s.configDir, "tickets")
	entries, err := os.ReadDir(ticketsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			return true, nil
		}
	}
	return false, nil
}
