package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/techdufus/openkanban/internal/storage"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate data to new formats",
}

var migrateTasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "Migrate legacy JSON tickets to markdown format",
	Long: `Migrate tickets from the legacy JSON format (.config/openkanban/tickets/*.json)
to the new markdown format (.foreman/tasks/<id>/task.md).

The legacy files are moved to .foreman/_legacy/ instead of being deleted,
so you can always recover them if needed.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Migrating tasks from JSON to markdown...")
		if err := storage.MigrateTasks(); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
		fmt.Println("Migration complete.")
		return nil
	},
}

func init() {
	migrateCmd.AddCommand(migrateTasksCmd)
}
