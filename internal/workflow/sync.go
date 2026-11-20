package workflow

import (
	"fmt"
	"os"
	"path/filepath"

	"wf/internal/storage"

	"gopkg.in/yaml.v3"
)

func Sync(directory string) error {
	logPath := filepath.Join(directory, "log.md")

	content, err := os.ReadFile(logPath)
	if err != nil {
		return fmt.Errorf("чтение %s: %w", logPath, err)
	}

	issues, err := Parse(string(content))
	if err != nil {
		return fmt.Errorf("%s: %w", logPath, err)
	}

	decisions := make(Decisions, len(issues))

	for _, issue := range issues {
		decisions[issue.ID] = Decision{
			Description: issue.Description,
		}
	}

	data, err := yaml.Marshal(decisions)
	if err != nil {
		return fmt.Errorf("формирование YAML: %w", err)
	}

	for _, issue := range issues {
		child := filepath.Join(directory, issue.ID)

		if err := storage.EnsureNode(child, issue.Description); err != nil {
			return fmt.Errorf("создание задачи %s: %w", issue.ID, err)
		}
	}

	if err := storage.WriteAtomic(
		filepath.Join(directory, "dec.yml"),
		data,
	); err != nil {
		return fmt.Errorf("сохранение решений: %w", err)
	}

	return nil
}
