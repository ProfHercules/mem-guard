package bounded

import (
	"bufio"
	"strings"
)

// ScannerLoop uses bufio.Scanner.Scan() - bounded by input size.
// This should NOT trigger AppendInLoop.
func ScannerLoop(input string) []string {
	scanner := bufio.NewScanner(strings.NewReader(input))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}
