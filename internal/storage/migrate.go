package storage

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/techdufus/openkanban/internal/board"
	"github.com/techdufus/openkanban/internal/config"
)

func MigrateTasks() error {
	configDir, err := config.ConfigDir()
	if err != nil {
		return fmt.Errorf("get config dir: %w", err)
	}

	legacy := NewLegacyJSONTicketStore(configDir)

	hasLegacy, err := legacy.HasLegacyData()
	if err != nil {
		return fmt.Errorf("check legacy data: %w", err)
	}
	if !hasLegacy {
		log.Println("No legacy JSON data found, nothing to migrate.")
		return nil
	}

	allTickets, err := legacy.LoadAll()
	if err != nil {
		return fmt.Errorf("load legacy data: %w", err)
	}

	tasksBaseDir, err := TasksBaseDir()
	if err != nil {
		return fmt.Errorf("get tasks base dir: %w", err)
	}

	for projectID, tickets := range allTickets {
		for _, ticket := range tickets {
			taskDir := filepath.Join(tasksBaseDir, string(ticket.ID))
			if err := os.MkdirAll(taskDir, 0755); err != nil {
				return fmt.Errorf("create task dir %s: %w", taskDir, err)
			}

			mdStore := &MarkdownTaskStore{baseDir: tasksBaseDir}
			if err := mdStore.Create(ticket); err != nil {
				return fmt.Errorf("migrate ticket %s: %w", ticket.ID, err)
			}

			log.Printf("Migrated ticket %s (%s)", ticket.ID, ticket.Title)
		}

		if err := legacy.ArchiveProject(projectID); err != nil {
			log.Printf("Warning: could not archive legacy file for project %s: %v", projectID, err)
		} else {
			log.Printf("Archived legacy data for project %s", projectID)
		}
	}

	return nil
}

func AutoMigrateIfNeeded() error {
	configDir, err := config.ConfigDir()
	if err != nil {
		return fmt.Errorf("get config dir: %w", err)
	}

	legacy := NewLegacyJSONTicketStore(configDir)

	hasLegacy, err := legacy.HasLegacyData()
	if err != nil {
		return fmt.Errorf("check legacy data: %w", err)
	}
	if !hasLegacy {
		return nil
	}

	tasksBaseDir, err := TasksBaseDir()
	if err != nil {
		return fmt.Errorf("get tasks base dir: %w", err)
	}

	// Check if migration already happened by looking for any task dirs
	entries, err := os.ReadDir(tasksBaseDir)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read tasks dir: %w", err)
	}

	// If tasks dir has content, migration might have already happened
	if len(entries) > 0 {
		// Still has legacy + new data: archive legacy, don't re-migrate
		return nil
	}

	return MigrateTasks()
}

func LoadTicketsFromMarkdown(projectID string, projectRepoPath string) (map[board.TicketID]*board.Ticket, error) {
	tasksBaseDir, err := TasksBaseDir()
	if err != nil {
		return nil, err
	}

	mdStore := NewMarkdownTaskStore(tasksBaseDir)
	tickets, err := mdStore.List()
	if err != nil {
		return nil, err
	}

	result := make(map[board.TicketID]*board.Ticket)
	for _, t := range tickets {
		if t.ProjectID == projectID {
			result[t.ID] = t
		}
	}
	return result, nil
}
