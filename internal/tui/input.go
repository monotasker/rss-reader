package tui

import (
	"fmt"
	"os"
)

// ReadKey receives and returns string key input.
func ReadKey() (string, error) {
	buf := make([]byte, 3)
	n, err := os.Stdin.Read(buf)
	if err != nil {
		return "", fmt.Errorf("read user key input: %w", err)
	}

	if buf[0] == 27 { // escape sequence
		switch string(buf) {
		case "\033[A":
			return "up", nil
		case "\033[B":
			return "down", nil
		default:
			return "escape", nil
		}
	}
	return string(buf[:n]), nil
}
