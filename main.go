package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MinLength, StrongLength = 6, 12

func main() {
	passwords := []string{
		"abc",
		"password",
		"Passw0rd",
		"Passw0rd!",
		"correct horse battery",
		"aA-2026abc!",
	}

	for _, password := range passwords {
		score, level, missing := Check(password)

		fmt.Printf("%-24q score=%d %s missing: %s\n",
			password, score, level, missing)
	}
}

func Check(password string) (score int, level, missing string) {
	length := utf8.RuneCountInString(password)

	if length < MinLength {
		return 0, "too short", "-"
	}

	var lower, upper, digit, symbol bool

	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		case !unicode.IsLetter(r) && !unicode.IsSpace(r):
			symbol = true
		}
	}

	if lower {
		score++
	}
	if upper {
		score++
	}
	if digit {
		score++
	}
	if symbol {
		score++
	}
	if length >= StrongLength {
		score++
	}

	var missingItems []string

	if !lower {
		missingItems = append(missingItems, "lowercase")
	}
	if !upper {
		missingItems = append(missingItems, "uppercase")
	}
	if !digit {
		missingItems = append(missingItems, "digit")
	}
	if !symbol {
		missingItems = append(missingItems, "symbol")
	}
	if length < StrongLength {
		missingItems = append(missingItems, "12+ characters")
	}

	if len(missingItems) == 0 {
		missing = "-"
	} else {
		missing = strings.Join(missingItems, ", ")
	}

	switch score {
	case 0, 1, 2:
		level = "weak"
	case 3:
		level = "medium"
	case 4:
		level = "strong"
	case 5:
		level = "very strong"
	}

	return
}
