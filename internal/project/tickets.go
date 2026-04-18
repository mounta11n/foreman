package project

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/techdufus/openkanban/internal/board"
	"github.com/techdufus/openkanban/internal/config"
	"github.com/techdufus/openkanban/internal/storage"
)

func ticketsDir() string {
	dir, err := config.ConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "tickets")
}

type TicketStore struct {
	ProjectID string
	Tickets   map[board.TicketID]*board.Ticket
	UpdatedAt time.Time

	repoPath string
	mdStore  *storage.MarkdownTaskStore
}

func NewTicketStore(projectID, repoPath string) *TicketStore {
	tasksBaseDir, err := storage.TasksBaseDir()
	if err != nil {
		tasksBaseDir = ""
	}

	var mdStore *storage.MarkdownTaskStore
	if tasksBaseDir != "" {
		mdStore = storage.NewMarkdownTaskStore(tasksBaseDir)
	}

	return &TicketStore{
		ProjectID: projectID,
		Tickets:   make(map[board.TicketID]*board.Ticket),
		UpdatedAt: time.Now(),
		repoPath:  repoPath,
		mdStore:   mdStore,
	}
}

func LoadTicketStore(project *Project) (*TicketStore, error) {
	store := NewTicketStore(project.ID, project.RepoPath)

	// Ensure tasks directory exists
	tasksBaseDir, err := storage.TasksBaseDir()
	if err != nil {
		return nil, fmt.Errorf("get tasks base dir: %w", err)
	}
	if err := os.MkdirAll(tasksBaseDir, 0755); err != nil {
		return nil, fmt.Errorf("create tasks dir: %w", err)
	}

	// Check for legacy JSON migration from old in-repo location
	oldPath := filepath.Join(project.RepoPath, ".openkanban", "tickets.json")
	if _, err := os.Stat(oldPath); err == nil {
		configDir, _ := config.ConfigDir()
		newPath := filepath.Join(configDir, "tickets", store.ProjectID+".json")
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			data, readErr := os.ReadFile(oldPath)
			if readErr == nil {
				if writeErr := os.WriteFile(newPath, data, 0644); writeErr == nil {
					log.Printf("Migrated tickets from %s to %s. You can safely delete the old .openkanban directory.", oldPath, newPath)
				}
			}
		}
	}

	// Load from markdown files
	if store.mdStore != nil {
		tickets, err := store.mdStore.List()
		if err != nil {
			log.Printf("Warning: error reading markdown tasks: %v", err)
		} else {
			for _, t := range tickets {
				if t.ProjectID == project.ID {
					store.Tickets[t.ID] = t
				}
			}
		}
	}

	// Also load from legacy JSON as fallback
	configDir, _ := config.ConfigDir()
	if configDir != "" {
		legacyStore := storage.NewLegacyJSONTicketStore(configDir)
		jsonTickets, err := legacyStore.LoadProject(project.ID)
		if err != nil {
			log.Printf("Warning: error reading legacy tickets: %v", err)
		} else {
			for _, t := range jsonTickets {
				if _, exists := store.Tickets[t.ID]; !exists {
					store.Tickets[t.ID] = t
				}
			}
		}
	}

	store.repoPath = project.RepoPath
	return store, nil
}

func (s *TicketStore) Save() error {
	if s.mdStore == nil {
		return fmt.Errorf("no markdown store available")
	}

	s.UpdatedAt = time.Now()

	for _, ticket := range s.Tickets {
		existing, err := s.mdStore.Get(ticket.ID)
		if err != nil && err != board.ErrTicketNotFound {
			return fmt.Errorf("check existing task %s: %w", ticket.ID, err)
		}

		if existing == nil {
			if err := s.mdStore.Create(ticket); err != nil {
				return fmt.Errorf("create task %s: %w", ticket.ID, err)
			}
		} else {
			if err := s.mdStore.Update(ticket); err != nil {
				return fmt.Errorf("update task %s: %w", ticket.ID, err)
			}
		}
	}

	return nil
}

func (s *TicketStore) Add(ticket *board.Ticket) {
	ticket.ProjectID = s.ProjectID
	s.Tickets[ticket.ID] = ticket
}

func (s *TicketStore) Get(id board.TicketID) (*board.Ticket, error) {
	t, ok := s.Tickets[id]
	if !ok {
		return nil, board.ErrTicketNotFound
	}
	return t, nil
}

func (s *TicketStore) Delete(id board.TicketID) error {
	if _, ok := s.Tickets[id]; !ok {
		return board.ErrTicketNotFound
	}
	delete(s.Tickets, id)

	if s.mdStore != nil {
		if err := s.mdStore.Delete(id); err != nil {
			log.Printf("Warning: failed to delete task files for %s: %v", id, err)
		}
	}
	return nil
}

func (s *TicketStore) Move(id board.TicketID, newStatus board.TicketStatus) error {
	t, ok := s.Tickets[id]
	if !ok {
		return board.ErrTicketNotFound
	}
	t.SetStatus(newStatus)
	return nil
}

func (s *TicketStore) GetByStatus(status board.TicketStatus) []*board.Ticket {
	var result []*board.Ticket
	for _, t := range s.Tickets {
		if t.Status == status {
			result = append(result, t)
		}
	}
	return result
}

func (s *TicketStore) All() []*board.Ticket {
	result := make([]*board.Ticket, 0, len(s.Tickets))
	for _, t := range s.Tickets {
		result = append(result, t)
	}
	return result
}

func (s *TicketStore) Count() int {
	return len(s.Tickets)
}

func (s *TicketStore) CountByStatus(status board.TicketStatus) int {
	count := 0
	for _, t := range s.Tickets {
		if t.Status == status {
			count++
		}
	}
	return count
}

// GlobalTicketStore aggregates tickets from all projects
type GlobalTicketStore struct {
	registry     *ProjectRegistry
	projects     map[string]*Project
	ticketStores map[string]*TicketStore
	allTickets   map[board.TicketID]*board.Ticket
}

func NewGlobalTicketStore(registry *ProjectRegistry) *GlobalTicketStore {
	return &GlobalTicketStore{
		registry:     registry,
		projects:     make(map[string]*Project),
		ticketStores: make(map[string]*TicketStore),
		allTickets:   make(map[board.TicketID]*board.Ticket),
	}
}

func LoadGlobalTicketStore(registry *ProjectRegistry) (*GlobalTicketStore, error) {
	g := NewGlobalTicketStore(registry)

	for _, p := range registry.Projects {
		store, err := LoadTicketStore(p)
		if err != nil {
			continue
		}

		g.projects[p.ID] = p
		g.ticketStores[p.ID] = store

		for id, ticket := range store.Tickets {
			g.allTickets[id] = ticket
		}
	}

	return g, nil
}

func (g *GlobalTicketStore) GetProject(id string) *Project {
	return g.projects[id]
}

func (g *GlobalTicketStore) GetProjectForTicket(ticket *board.Ticket) *Project {
	return g.projects[ticket.ProjectID]
}

func (g *GlobalTicketStore) GetStoreForTicket(ticket *board.Ticket) *TicketStore {
	return g.ticketStores[ticket.ProjectID]
}

func (g *GlobalTicketStore) Get(id board.TicketID) (*board.Ticket, error) {
	t, ok := g.allTickets[id]
	if !ok {
		return nil, board.ErrTicketNotFound
	}
	return t, nil
}

func (g *GlobalTicketStore) Add(ticket *board.Ticket) error {
	store := g.ticketStores[ticket.ProjectID]
	if store == nil {
		return board.ErrTicketNotFound
	}
	store.Add(ticket)
	g.allTickets[ticket.ID] = ticket
	return nil
}

func (g *GlobalTicketStore) Delete(id board.TicketID) error {
	ticket, ok := g.allTickets[id]
	if !ok {
		return board.ErrTicketNotFound
	}

	store := g.ticketStores[ticket.ProjectID]
	if store != nil {
		store.Delete(id)
	}
	delete(g.allTickets, id)
	return nil
}

func (g *GlobalTicketStore) Move(id board.TicketID, newStatus board.TicketStatus) error {
	ticket, ok := g.allTickets[id]
	if !ok {
		return board.ErrTicketNotFound
	}

	store := g.ticketStores[ticket.ProjectID]
	if store != nil {
		store.Move(id, newStatus)
	}
	return nil
}

func (g *GlobalTicketStore) Save(ticket *board.Ticket) error {
	store := g.ticketStores[ticket.ProjectID]
	if store == nil {
		return board.ErrTicketNotFound
	}
	return store.Save()
}

func (g *GlobalTicketStore) SaveAll() error {
	for _, store := range g.ticketStores {
		if err := store.Save(); err != nil {
			return err
		}
	}
	return nil
}

func (g *GlobalTicketStore) GetByStatus(status board.TicketStatus) []*board.Ticket {
	var result []*board.Ticket
	for _, t := range g.allTickets {
		if t.Status == status {
			result = append(result, t)
		}
	}
	return result
}

func (g *GlobalTicketStore) All() []*board.Ticket {
	result := make([]*board.Ticket, 0, len(g.allTickets))
	for _, t := range g.allTickets {
		result = append(result, t)
	}
	return result
}

func (g *GlobalTicketStore) Count() int {
	return len(g.allTickets)
}

func (g *GlobalTicketStore) Projects() []*Project {
	result := make([]*Project, 0, len(g.projects))
	for _, p := range g.projects {
		result = append(result, p)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

func (g *GlobalTicketStore) HasProjects() bool {
	return len(g.projects) > 0
}

func (g *GlobalTicketStore) AddProject(p *Project) {
	g.projects[p.ID] = p
	g.ticketStores[p.ID] = NewTicketStore(p.ID, p.RepoPath)
}

func (g *GlobalTicketStore) RemoveProject(id string) error {
	if _, ok := g.projects[id]; !ok {
		return ErrProjectNotFound
	}

	// Archive task markdown directories
	if store, ok := g.ticketStores[id]; ok {
		for ticketID := range store.Tickets {
			taskDir, err := storage.TaskDir(ticketID)
			if err != nil {
				continue
			}
			// Just remove the task directory on project removal
			os.RemoveAll(taskDir)
		}
	}

	// Also archive legacy JSON if it exists
	configDir, _ := config.ConfigDir()
	if configDir != "" {
		legacy := storage.NewLegacyJSONTicketStore(configDir)
		legacy.ArchiveProject(id)
	}

	delete(g.projects, id)
	delete(g.ticketStores, id)

	return g.registry.Delete(id)
}

func (g *GlobalTicketStore) GetBlockedBy(ticketID board.TicketID) []*board.Ticket {
	ticket, ok := g.allTickets[ticketID]
	if !ok || len(ticket.BlockedBy) == 0 {
		return nil
	}

	var blockers []*board.Ticket
	for _, blockerID := range ticket.BlockedBy {
		if blocker, exists := g.allTickets[blockerID]; exists {
			blockers = append(blockers, blocker)
		}
	}
	return blockers
}

func (g *GlobalTicketStore) GetBlocks(ticketID board.TicketID) []*board.Ticket {
	var blocks []*board.Ticket
	for _, ticket := range g.allTickets {
		for _, blockerID := range ticket.BlockedBy {
			if blockerID == ticketID {
				blocks = append(blocks, ticket)
				break
			}
		}
	}
	return blocks
}

func (g *GlobalTicketStore) RemoveBlockerReferences(ticketID board.TicketID) {
	for _, ticket := range g.allTickets {
		if len(ticket.BlockedBy) == 0 {
			continue
		}
		var filtered []board.TicketID
		for _, blockerID := range ticket.BlockedBy {
			if blockerID != ticketID {
				filtered = append(filtered, blockerID)
			}
		}
		if len(filtered) != len(ticket.BlockedBy) {
			ticket.BlockedBy = filtered
		}
	}
}
