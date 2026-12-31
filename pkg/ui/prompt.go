package ui

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// PromptConfirm reads a confirmation response from r after printing prompt to w.
// When requireYesWord is true, the user must type "yes" (case-insensitive).
// Otherwise, "y" or "yes" (case-insensitive) is accepted.
func PromptConfirm(r io.Reader, w io.Writer, prompt string, requireYesWord bool) (bool, error) {
	fmt.Fprint(w, prompt)
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return false, err
		}
		return false, nil
	}
	answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
	if requireYesWord {
		return answer == "yes", nil
	}
	return answer == "y" || answer == "yes", nil
}
