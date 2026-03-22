package utils

import (
	"fmt"
	"os"
	"strings"
)

func HandleReverse(filename string) (string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	lines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")

	banners := []string{"standard.txt", "shadow.txt", "thinkertoy.txt"}

	for _, bName := range banners {
		bannerContent, err := os.ReadFile(bName)
		if err != nil {
			continue
		}

		bannerLines := strings.Split(strings.ReplaceAll(string(bannerContent), "\r\n", "\n"), "\n")

		// map: pattern -> rune
		patterns := make(map[string]rune)

		for i := 0; i < 95; i++ {
			var pattern strings.Builder

			for j := 1; j <= 8; j++ {
				idx := i*9 + j
				if idx < len(bannerLines) {
					// ❗ ΔΕΝ κάνουμε Trim
					pattern.WriteString(bannerLines[idx])
					pattern.WriteString("\n")
				}
			}

			patterns[pattern.String()] = rune(i + 32)
		}

		var result strings.Builder

		for row := 0; row <= len(lines)-8; row += 8 {

			// βρες max μήκος γραμμής
			maxLen := 0
			for i := 0; i < 8; i++ {
				if len(lines[row+i]) > maxLen {
					maxLen = len(lines[row+i])
				}
			}

			for col := 0; col < maxLen; {
				found := false

				// δοκιμάζουμε widths αλλά πιο ελεγχόμενα
				for width := 1; width <= maxLen-col; width++ {

					var candidate strings.Builder

					for i := 0; i < 8; i++ {
						line := lines[row+i]

						if col >= len(line) {
							candidate.WriteString("\n")
							continue
						}

						end := col + width
						if end > len(line) {
							end = len(line)
						}

						segment := line[col:end]

						// ❗ padding για σταθερότητα
						if len(segment) < width {
							segment += strings.Repeat(" ", width-len(segment))
						}

						candidate.WriteString(segment)
						candidate.WriteString("\n")
					}

					if ch, ok := patterns[candidate.String()]; ok {
						result.WriteRune(ch)
						col += width
						found = true
						break
					}
				}

				if !found {
					col++
				}
			}

			result.WriteString("\n")
		}

		if result.Len() > 0 {
			return strings.TrimRight(result.String(), "\n"), nil
		}
	}

	return "", fmt.Errorf("no match found")
}
