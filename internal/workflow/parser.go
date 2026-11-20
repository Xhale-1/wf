package workflow

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

var declaration = regexp.MustCompile(
	`^([0-9]+(?:-[0-9]+)*)[ \t]+(\S.*)$`,
)

func Parse(text string) ([]Issue, error) {
	var issues []Issue
	seen := make(map[string]int)

	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Buffer(make([]byte, 4096), 1024*1024)

	var fence byte
	var fenceLength int
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if fence != 0 {
			if isClosingFence(trimmed, fence, fenceLength) {
				fence = 0
			}
			continue
		}

		if char, length := openingFence(trimmed); length >= 3 {
			fence = char
			fenceLength = length
			continue
		}

		match := declaration.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		id := match[1]
		description := strings.TrimSpace(match[2])

		if previous, exists := seen[id]; exists {
			return nil, fmt.Errorf(
				"строка %d: индекс %s уже объявлен в строке %d",
				lineNumber, id, previous,
			)
		}

		seen[id] = lineNumber
		issues = append(issues, Issue{
			ID:          id,
			Description: description,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("чтение лога: %w", err)
	}

	return issues, nil
}

func openingFence(line string) (byte, int) {
	if len(line) == 0 || (line[0] != '`' && line[0] != '~') {
		return 0, 0
	}

	char := line[0]
	length := 0

	for length < len(line) && line[length] == char {
		length++
	}

	return char, length
}

func isClosingFence(line string, char byte, minimum int) bool {
	length := 0

	for length < len(line) && line[length] == char {
		length++
	}

	return length >= minimum &&
		strings.TrimSpace(line[length:]) == ""
}
