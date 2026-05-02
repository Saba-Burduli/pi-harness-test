package games

import "fmt"

func PlayTicTacToe() {
	for {
		mode := chooseTicTacToeMode()
		if mode == 0 {
			return
		}
		vsCPU := mode == 2

		board := [9]rune{'1', '2', '3', '4', '5', '6', '7', '8', '9'}
		current := 'X'
		moves := 0

		for {
			ClearScreen()
			fmt.Println("=== Tic-Tac-Toe ===")
			if vsCPU {
				fmt.Println("Mode: You (X) vs CPU (O - unbeatable)")
			} else {
				fmt.Println("Mode: Player vs Player")
			}
			drawBoard(board)

			if vsCPU && current == 'O' {
				idx := chooseCPUMove(board)
				board[idx] = current
				moves++
				fmt.Printf("\nCPU chose cell %d\n", idx+1)
				WaitForEnter()
			} else {
				fmt.Printf("\nPlayer %c turn\n", current)
				in := ReadLine("Choose cell (1-9) or q to quit: ")
				if in == "q" || in == "Q" {
					return
				}
				if len(in) != 1 || in[0] < '1' || in[0] > '9' {
					fmt.Println("Invalid cell.")
					WaitForEnter()
					continue
				}

				idx := int(in[0] - '1')
				if !isCellFree(board, idx) {
					fmt.Println("Cell already used.")
					WaitForEnter()
					continue
				}

				board[idx] = current
				moves++
			}

			if hasWinner(board, current) {
				ClearScreen()
				fmt.Println("=== Tic-Tac-Toe ===")
				drawBoard(board)
				if vsCPU && current == 'O' {
					fmt.Println("\nCPU wins 🤖")
				} else {
					fmt.Printf("\nPlayer %c wins! 🎉\n", current)
				}
				RecordTicTacToeWin(current)
				break
			}
			if moves == 9 {
				ClearScreen()
				fmt.Println("=== Tic-Tac-Toe ===")
				drawBoard(board)
				fmt.Println("\nIt's a draw.")
				RecordTicTacToeDraw()
				break
			}

			if current == 'X' {
				current = 'O'
			} else {
				current = 'X'
			}
		}

		again := ReadLine("Play again? (y/n): ")
		if again != "y" && again != "Y" {
			return
		}
	}
}

func chooseTicTacToeMode() int {
	for {
		ClearScreen()
		fmt.Println("=== Tic-Tac-Toe ===")
		fmt.Println("1) Player vs Player")
		fmt.Println("2) Player vs CPU (Hard - unbeatable)")
		fmt.Println("q) Back")

		switch ReadLine("\nChoose mode: ") {
		case "1":
			return 1
		case "2":
			return 2
		case "q", "Q":
			return 0
		default:
			fmt.Println("Invalid option.")
			WaitForEnter()
		}
	}
}

func chooseCPUMove(board [9]rune) int {
	bestScore := -1000
	bestMove := -1

	for _, idx := range availableMoves(board) {
		temp := board
		temp[idx] = 'O'
		score := minimax(temp, false, 0)
		if score > bestScore {
			bestScore = score
			bestMove = idx
		}
	}

	if bestMove == -1 {
		return 0
	}
	return bestMove
}

func minimax(board [9]rune, isMaximizing bool, depth int) int {
	if hasWinner(board, 'O') {
		return 10 - depth
	}
	if hasWinner(board, 'X') {
		return depth - 10
	}

	moves := availableMoves(board)
	if len(moves) == 0 {
		return 0
	}

	if isMaximizing {
		bestScore := -1000
		for _, idx := range moves {
			temp := board
			temp[idx] = 'O'
			score := minimax(temp, false, depth+1)
			if score > bestScore {
				bestScore = score
			}
		}
		return bestScore
	}

	bestScore := 1000
	for _, idx := range moves {
		temp := board
		temp[idx] = 'X'
		score := minimax(temp, true, depth+1)
		if score < bestScore {
			bestScore = score
		}
	}
	return bestScore
}

func availableMoves(board [9]rune) []int {
	moves := make([]int, 0, 9)
	for i := 0; i < 9; i++ {
		if isCellFree(board, i) {
			moves = append(moves, i)
		}
	}
	return moves
}

func isCellFree(board [9]rune, idx int) bool {
	return board[idx] != 'X' && board[idx] != 'O'
}

func drawBoard(board [9]rune) {
	fmt.Printf("\n %c | %c | %c\n", board[0], board[1], board[2])
	fmt.Println("---+---+---")
	fmt.Printf(" %c | %c | %c\n", board[3], board[4], board[5])
	fmt.Println("---+---+---")
	fmt.Printf(" %c | %c | %c\n", board[6], board[7], board[8])
}

func hasWinner(board [9]rune, p rune) bool {
	wins := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}
	for _, w := range wins {
		if board[w[0]] == p && board[w[1]] == p && board[w[2]] == p {
			return true
		}
	}
	return false
}
