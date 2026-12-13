package utilities

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Prompt I/O. The reader is shared so a second call cannot discard bytes that
// were already buffered by the first (a classic REPL bug).

var (
	promptMu     sync.Mutex
	promptReader *bufio.Reader
)

func reader() *bufio.Reader {
	if promptReader == nil {
		promptReader = bufio.NewReader(os.Stdin)
	}
	return promptReader
}

// ReadLine prints prompt and returns one trimmed line.
func ReadLine(prompt string) (string, error) {
	promptMu.Lock()
	defer promptMu.Unlock()

	if prompt != "" {
		Print(prompt)
	}
	line, err := reader().ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// Confirm asks a yes/no question. Anything other than y/yes is false.
func Confirm(question string) bool {
	answer, err := ReadLine(fmt.Sprintf("%s [y/N]: ", question))
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	default:
		return false
	}
}
