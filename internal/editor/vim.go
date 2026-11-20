package editor

import (
	"fmt"
	"os"
	"os/exec"
)

func Open(path string) error {
	command := exec.Command("vim", "--", path)

	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	if err := command.Run(); err != nil {
		return fmt.Errorf("запуск Vim: %w", err)
	}

	return nil
}
