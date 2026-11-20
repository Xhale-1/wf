package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"wf/internal/editor"
	"wf/internal/storage"
	"wf/internal/workflow"

	"github.com/spf13/cobra"
)

func Execute() error {
	root := &cobra.Command{
		Use:           "wf [issue-path]",
		Short:         "Планирование через Markdown",
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          run,
	}

	return root.Execute()
}

func run(cmd *cobra.Command, args []string) error {
	root, err := storage.Root()
	if err != nil {
		return err
	}

	if err := storage.EnsureNode(root, "Пространство"); err != nil {
		return fmt.Errorf("подготовка пространства: %w", err)
	}

	argument := ""
	if len(args) == 1 {
		argument = args[0]
	}

	node, err := storage.ResolveNode(root, argument)
	if err != nil {
		return err
	}

	logPath := filepath.Join(node, "log.md")

	// Открываем только существующий лог.
	if _, err := os.Stat(logPath); err != nil {
		return fmt.Errorf("лог задачи: %w", err)
	}

	if err := editor.Open(logPath); err != nil {
		return err
	}

	if err := workflow.Sync(node); err != nil {
		return err
	}

	fmt.Fprintln(cmd.OutOrStdout(), "Сохранено:", node)
	return nil
}
