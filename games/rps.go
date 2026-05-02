package games

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

func PlayRPS() {
	rand.Seed(time.Now().UnixNano())
	choices := []string{"rock", "paper", "scissors"}
	wins, losses, draws := 0, 0, 0

	for {
		ClearScreen()
		fmt.Println("=== Rock Paper Scissors ===")
		fmt.Printf("Score -> You: %d | CPU: %d | Draws: %d\n\n", wins, losses, draws)
		input := strings.ToLower(ReadLine("Type rock/paper/scissors or q to quit: "))

		if input == "q" || input == "quit" {
			return
		}

		player := normalizeRPS(input)
		if player == "" {
			fmt.Println("Invalid choice.")
			WaitForEnter()
			continue
		}

		cpu := choices[rand.Intn(len(choices))]
		fmt.Printf("You: %s | CPU: %s\n", player, cpu)

		result := rpsResult(player, cpu)
		RecordRPS(result)
		switch result {
		case 1:
			fmt.Println("You win! 🎉")
			wins++
		case -1:
			fmt.Println("You lose 😅")
			losses++
		default:
			fmt.Println("Draw.")
			draws++
		}

		WaitForEnter()
	}
}

func normalizeRPS(s string) string {
	switch s {
	case "rock", "r":
		return "rock"
	case "paper", "p":
		return "paper"
	case "scissors", "s":
		return "scissors"
	default:
		return ""
	}
}

func rpsResult(player, cpu string) int {
	if player == cpu {
		return 0
	}
	if (player == "rock" && cpu == "scissors") ||
		(player == "paper" && cpu == "rock") ||
		(player == "scissors" && cpu == "paper") {
		return 1
	}
	return -1
}
