package main

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

const MinLength, StrongLength = 6, 12

func Check(password string) (score int, level, missing string) {
	length := utf8.RuneCountInString(password)
	if length < MinLength {
		return 0, "too short", "-"
	}

	hasLower := false
	hasUpper := false
	hasDigit := false
	hasSymbol := false

	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasDigit = true
		case !unicode.IsLetter(r) && !unicode.IsSpace(r):
			hasSymbol = true
		}
	}

	if hasLower {
		score++
	} else {
		missing += "lowercase, "
	}
	if hasUpper {
		score++
	} else {
		missing += "uppercase, "
	}
	if hasDigit {
		score++
	} else {
		missing += "digit, "
	}
	if hasSymbol {
		score++
	} else {
		missing += "symbol, "
	}
	if length >= StrongLength {
		score++
	} else {
		missing += "12+ characters, "
	}

	if missing == "" {
		missing = "-"
	} else {
		missing = missing[:len(missing)-2]
	}

	switch score {
	case 5:
		level = "very strong"
	case 4:
		level = "strong"
	case 3:
		level = "medium"
	default:
		level = "weak"
	}

	return score, level, missing
}

func main() {
	passwords := []string{
		"abc",
		"password",
		"Passw0rd",
		"Passw0rd!",
		"correct horse battery",
		"Қазақ-Тілі-2026",
	}

	for _, p := range passwords {
		score, level, missing := Check(p)
		fmt.Printf("%-24q score=%d %-11s missing: %s\n", p, score, level, missing)
	}
}
