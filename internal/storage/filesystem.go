package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var issueID = regexp.MustCompile(`^[0-9]+(?:-[0-9]+)*$`)

// Root возвращает директорию установленного бинарника.
// Если бинарник запущен через символическую ссылку,
// используем расположение настоящего файла.
func Root() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("путь к бинарнику: %w", err)
	}

	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return "", fmt.Errorf("разрешение пути к бинарнику: %w", err)
	}

	return filepath.Dir(executable), nil
}

// ResolveNode находит существующий узел внутри корня.
func ResolveNode(root, argument string) (string, error) {
	if argument == "" {
		return root, nil
	}

	parts := strings.Split(filepath.ToSlash(argument), "/")
	node := root

	for _, part := range parts {
		if !issueID.MatchString(part) {
			return "", fmt.Errorf("неверный индекс задачи: %q", part)
		}

		node = filepath.Join(node, part)

		info, err := os.Lstat(node)
		if err != nil {
			return "", fmt.Errorf("задача %q: %w", argument, err)
		}

		if !info.IsDir() {
			return "", fmt.Errorf("%q не является папкой задачи", argument)
		}
	}

	return node, nil
}

// EnsureNode создаёт недостающие файлы.
// Уже существующие файлы не изменяются.
func EnsureNode(directory, title string) error {
	info, err := os.Lstat(directory)

	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.Mkdir(directory, 0755); err != nil {
			return err
		}
	case err != nil:
		return err
	case !info.IsDir():
		return fmt.Errorf("%s не является обычной директорией", directory)
	}

	if err := createIfMissing(
		filepath.Join(directory, "log.md"),
		[]byte("# "+title+"\n\n"),
	); err != nil {
		return err
	}

	return createIfMissing(
		filepath.Join(directory, "dec.yml"),
		[]byte("{}\n"),
	)
}

func createIfMissing(path string, content []byte) error {
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if errors.Is(err, os.ErrExist) {
		info, statErr := os.Lstat(path)
		if statErr != nil {
			return statErr
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s не является обычным файлом", path)
		}
		return nil
	}

	if err != nil {
		return err
	}

	_, writeErr := file.Write(content)
	closeErr := file.Close()

	if writeErr != nil {
		return writeErr
	}

	return closeErr
}

// WriteAtomic сначала записывает временный файл,
// затем заменяет им целевой файл.
func WriteAtomic(path string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".wf-*")
	if err != nil {
		return err
	}

	temporary := file.Name()
	defer os.Remove(temporary)

	if err := file.Chmod(0644); err != nil {
		file.Close()
		return err
	}

	if _, err := file.Write(content); err != nil {
		file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(temporary, path)
}
