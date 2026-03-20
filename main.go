	package main

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Text, Substr, Color, Align, OutputFile, Banner string
}

func main() {

	if len(os.Args) < 2 || len(os.Args) > 6 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		return
	}

	cfg := Config{Banner: "standard", Align: "left"}
	var words []string
// Μέσα στη main.go, στην αρχή του loop που κάνει parse τα flags:
for _, arg := range os.Args[1:] {
    if strings.HasPrefix(arg, "--reverse=") {
        fileName := strings.TrimPrefix(arg, "--reverse=")
        // Εδώ θα καλέσεις τη συνάρτηση reverse
        result, err := ReverseAscii(fileName, "standard.txt") // ή όποιο banner θες
        if err != nil {
            fmt.Println("Error:", err)
            return
        }
        fmt.Println(result)
        return // Σταματάμε εδώ αν είναι reverse
    }
    // ... υπόλοιπα flags (color, align κλπ)
}

	// Parse flags
	for _, arg := range os.Args[1:] {

		if strings.HasPrefix(arg, "--color=") {
			cfg.Color = strings.TrimPrefix(arg, "--color=")

		} else if strings.HasPrefix(arg, "--align=") {

			cfg.Align = strings.TrimPrefix(arg, "--align=")

			if cfg.Align != "left" && cfg.Align != "right" && cfg.Align != "center" && cfg.Align != "justify" {
				fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
				return
			}

		} else if strings.HasPrefix(arg, "--output=") {

			cfg.OutputFile = strings.TrimPrefix(arg, "--output=")

		} else {
			words = append(words, arg)
		}
	}

	if len(words) == 0 {
		return
	}

	// Extract text/banner
	if cfg.Color != "" && len(words) >= 2 {

		cfg.Substr = words[0]
		cfg.Text = words[1]

		if len(words) == 3 {
			cfg.Banner = words[2]
		}

	} else {

		cfg.Text = words[0]

		if len(words) >= 2 {
			cfg.Banner = words[1]
		}
	}

	// ASCII validation
	for _, r := range cfg.Text {
		if r < 32 || r > 126 {
			fmt.Println("Error: invalid character")
			return
		}
	}

	// Banner validation
	if cfg.Banner != "standard" && cfg.Banner != "shadow" && cfg.Banner != "thinkertoy" {
		fmt.Println("Error: invalid banner")
		return
	}

	cfg.Banner += ".txt"

	content, err := os.ReadFile(cfg.Banner)
	if err != nil {
		fmt.Println("Error: Banner not found")
		return
	}

	bannerLines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")

	rawText := strings.ReplaceAll(cfg.Text, "\\n", "\n")
	textLines := strings.Split(rawText, "\n")

	var finalOutput strings.Builder

	for _, line := range textLines {

		colorMap := GetColorMap(line, cfg.Substr)

		finalOutput.WriteString(
			BuildStyledLine(line, bannerLines, cfg, colorMap),
		)
	}

	if cfg.OutputFile != "" {

		err = os.WriteFile(cfg.OutputFile, []byte(finalOutput.String()), 0644)

		if err != nil {
			fmt.Println("Error writing file")
			return
		}

	} else {
		fmt.Print(finalOutput.String())
	}
}