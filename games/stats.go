package games

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Stats struct {
	SnakeGames     int `json:"snake_games"`
	SnakeBestScore int `json:"snake_best_score"`

	TicTacToeXWins int `json:"tictactoe_x_wins"`
	TicTacToeOWins int `json:"tictactoe_o_wins"`
	TicTacToeDraws int `json:"tictactoe_draws"`

	HangmanWins   int `json:"hangman_wins"`
	HangmanLosses int `json:"hangman_losses"`

	RPSWins   int `json:"rps_wins"`
	RPSLosses int `json:"rps_losses"`
	RPSDraws  int `json:"rps_draws"`
}

var stats Stats
var statsPath string

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		statsPath = ".terminal_games_stats.json"
	} else {
		statsPath = filepath.Join(home, ".terminal_games_stats.json")
	}
	loadStats()
}

func loadStats() {
	b, err := os.ReadFile(statsPath)
	if err != nil {
		stats = Stats{}
		return
	}
	_ = json.Unmarshal(b, &stats)
}

func saveStats() {
	b, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(statsPath, b, 0644)
}

func GetStats() Stats {
	return stats
}

func ResetStats() {
	stats = Stats{}
	saveStats()
}

func RecordSnakeGame(score int) {
	stats.SnakeGames++
	if score > stats.SnakeBestScore {
		stats.SnakeBestScore = score
	}
	saveStats()
}

func RecordTicTacToeWin(player rune) {
	if player == 'X' {
		stats.TicTacToeXWins++
	} else {
		stats.TicTacToeOWins++
	}
	saveStats()
}

func RecordTicTacToeDraw() {
	stats.TicTacToeDraws++
	saveStats()
}

func RecordHangmanWin() {
	stats.HangmanWins++
	saveStats()
}

func RecordHangmanLoss() {
	stats.HangmanLosses++
	saveStats()
}

func RecordRPS(result int) {
	switch result {
	case 1:
		stats.RPSWins++
	case -1:
		stats.RPSLosses++
	default:
		stats.RPSDraws++
	}
	saveStats()
}
