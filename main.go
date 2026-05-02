package main

import (
	"fmt"
	"terminal-games/games"
)

func main() {
	for {
		games.ClearScreen()
		fmt.Println("=== Terminal Game Hub ===")
		fmt.Println("1) Snake")
		fmt.Println("2) Tic-Tac-Toe")
		fmt.Println("3) Hangman")
		fmt.Println("4) Rock-Paper-Scissors")
		fmt.Println("5) Stats")
		fmt.Println("6) Reset Stats")
		fmt.Println("7) Exit")

		switch games.ReadLine("\nChoose a game: ") {
		case "1":
			games.PlaySnake()
		case "2":
			games.PlayTicTacToe()
		case "3":
			games.PlayHangman()
		case "4":
			games.PlayRPS()
		case "5":
			showStats()
		case "6":
			games.ResetStats()
			fmt.Println("Stats reset.")
			games.WaitForEnter()
		case "7":
			fmt.Println("Goodbye 👋")
			return
		default:
			fmt.Println("Invalid option.")
			games.WaitForEnter()
		}
	}
}

func showStats() {
	games.ClearScreen()
	s := games.GetStats()

	fmt.Println("=== Stats ===")
	fmt.Printf("Snake       -> Games: %d | Best score: %d\n", s.SnakeGames, s.SnakeBestScore)
	fmt.Printf("Tic-Tac-Toe -> X wins: %d | O wins: %d | Draws: %d\n", s.TicTacToeXWins, s.TicTacToeOWins, s.TicTacToeDraws)
	fmt.Printf("Hangman     -> Wins: %d | Losses: %d\n", s.HangmanWins, s.HangmanLosses)
	fmt.Printf("RPS         -> Wins: %d | Losses: %d | Draws: %d\n", s.RPSWins, s.RPSLosses, s.RPSDraws)

	games.WaitForEnter()
}
