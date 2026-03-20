func HandleReverse(filename string) (string, error) {
	// 1. Διάβασμα του αρχείου που θέλει ο χρήστης να κάνει reverse
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("could not read file %s", filename)
	}
	inputLines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
	if len(inputLines) < 8 {
		return "", fmt.Errorf("invalid file format")
	}

	// 2. Φόρτωση του Standard Banner (ως βάση σύγκρισης)
	bannerContent, err := os.ReadFile("standard.txt")
	if err != nil {
		return "", fmt.Errorf("standard.txt not found for comparison")
	}
	bannerLines := strings.Split(strings.ReplaceAll(string(bannerContent), "\r\n", "\n"), "\n")

	// 3. Δημιουργία "Λεξικού" (Map)
	// Key: Το σχήμα (8 γραμμές ενωμένες) | Value: Ο χαρακτήρας (π.χ. 'A')
	patterns := make(map[string]rune)
	for i := 0; i < 95; i++ {
		var charPattern strings.Builder
		for j := 1; j <= 8; j++ {
			charPattern.WriteString(bannerLines[i*9+j])
		}
		patterns[charPattern.String()] = rune(i + 32)
	}

	// 4. Ο Αλγόριθμος Αναγνώρισης
	var result strings.Builder
	
	// Σαρώνουμε το inputLines ανά 8άδες (κάθε γραμμή κειμένου ASCII έχει 8 γραμμές ύψος)
	for row := 0; row <= len(inputLines)-8; row += 9 {
		if inputLines[row] == "" && row+1 < len(inputLines) {
			result.WriteRune('\n')
			row -= 8 // Προσαρμογή για κενές γραμμές
			continue
		}

		currentPos := 0
		maxWidth := len(inputLines[row])

		for currentPos < maxWidth {
			found := false
			// Δοκιμάζουμε διαφορετικά πλάτη (από 1 έως 50 χαρακτήρες)
			for width := 1; width < 50 && currentPos+width <= maxWidth; width++ {
				var potentialPattern strings.Builder
				for i := 0; i < 8; i++ {
					potentialPattern.WriteString(inputLines[row+i][currentPos : currentPos+width])
				}

				if val, ok := patterns[potentialPattern.String()]; ok {
					result.WriteRune(val)
					currentPos += width
					found = true
					break
				}
			}
			if !found {
				currentPos++ // Αν δεν βρει τίποτα, προχώρα μια στήλη (safety)
			}
		}
	}

	return result.String(), nil
}
