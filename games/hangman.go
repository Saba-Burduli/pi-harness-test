package games

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	"unicode"
)

func PlayHangman() {
	rand.Seed(time.Now().UnixNano())
	words := []string{
		"terminal", "gopher", "compile", "function", "variable",
		"hangman", "project", "keyboard", "package", "interface",
	}

	for {
		secret := words[rand.Intn(len(words))]
		guessed := map[rune]bool{}
		wrong := map[rune]bool{}
		maxWrong := 6

		for {
			ClearScreen()
			fmt.Println("=== Hangman ===")
			fmt.Printf("Word: %s\n", maskedWord(secret, guessed))
			fmt.Printf("Wrong (%d/%d): %s\n\n", len(wrong), maxWrong, sortedLetters(wrong))

			if isWordSolved(secret, guessed) {
				fmt.Println("You won! 🎉")
				RecordHangmanWin()
				break
			}
			if len(wrong) >= maxWrong {
				fmt.Printf("You lost. The word was: %s\n", secret)
				RecordHangmanLoss()
				break
			}

			in := strings.ToLower(ReadLine("Guess a letter (or q to quit): "))
			if in == "q" {
				return
			}
			if len(in) != 1 || !unicode.IsLetter(rune(in[0])) {
				fmt.Println("Enter exactly one letter.")
				WaitForEnter()
				continue
			}

			ch := rune(in[0])
			if guessed[ch] || wrong[ch] {
				fmt.Println("Already guessed.")
				WaitForEnter()
				continue
			}

			if strings.ContainsRune(secret, ch) {
				guessed[ch] = true
			} else {
				wrong[ch] = true
			}
		}

		again := strings.ToLower(ReadLine("Play again? (y/n): "))
		if again != "y" && again != "yes" {
			return
		}
	}
}

func maskedWord(secret string, guessed map[rune]bool) string {
	out := make([]string, 0, len(secret))
	for _, ch := range secret {
		if guessed[ch] {
			out = append(out, string(ch))
		} else {
			out = append(out, "_")
		}
	}
	return strings.Join(out, " ")
}

func sortedLetters(m map[rune]bool) string {
	if len(m) == 0 {
		return "-"
	}
	letters := make([]rune, 0, len(m))
	for r := range m {
		letters = append(letters, r)
	}
	for i := 0; i < len(letters); i++ {
		for j := i + 1; j < len(letters); j++ {
			if letters[j] < letters[i] {
				letters[i], letters[j] = letters[j], letters[i]
			}
		}
	}
	parts := make([]string, len(letters))
	for i, r := range letters {
		parts[i] = string(r)
	}
	return strings.Join(parts, " ")
}

func isWordSolved(secret string, guessed map[rune]bool) bool {
	for _, ch := range secret {
		if !guessed[ch] {
			return false
		}
	}
	return true
}
