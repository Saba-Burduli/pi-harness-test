package games

import "testing"

func TestTicTacToeHardCPUNeverLoses(t *testing.T) {
	board := [9]rune{'1', '2', '3', '4', '5', '6', '7', '8', '9'}
	if canPlayerXForceWin(board, 'X') {
		t.Fatal("found a winning line for X against hard CPU")
	}
}

func canPlayerXForceWin(board [9]rune, turn rune) bool {
	if hasWinner(board, 'X') {
		return true
	}
	if hasWinner(board, 'O') {
		return false
	}
	moves := availableMoves(board)
	if len(moves) == 0 {
		return false
	}

	if turn == 'X' {
		for _, idx := range moves {
			temp := board
			temp[idx] = 'X'
			if canPlayerXForceWin(temp, 'O') {
				return true
			}
		}
		return false
	}

	idx := chooseCPUMove(board)
	if !isCellFree(board, idx) {
		return false
	}
	temp := board
	temp[idx] = 'O'
	return canPlayerXForceWin(temp, 'X')
}
