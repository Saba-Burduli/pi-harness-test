package games

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

type point struct {
	x int
	y int
}

func PlaySnake() {
	rand.Seed(time.Now().UnixNano())
	width, height := 12, 12

	for {
		snake := []point{{x: width / 2, y: height / 2}}
		dir := point{x: 1, y: 0}
		food := randomFood(width, height, snake)
		score := 0

		for {
			ClearScreen()
			fmt.Println("=== Snake (turn-based) ===")
			fmt.Println("Controls: w/a/s/d + Enter, q to quit")
			fmt.Printf("Score: %d | Best: %d\n\n", score, GetStats().SnakeBestScore)
			drawSnakeBoard(width, height, snake, food)

			input := strings.ToLower(ReadLine("\nMove: "))
			if input == "q" {
				return
			}

			nextDir := dir
			switch input {
			case "w":
				nextDir = point{x: 0, y: -1}
			case "s":
				nextDir = point{x: 0, y: 1}
			case "a":
				nextDir = point{x: -1, y: 0}
			case "d":
				nextDir = point{x: 1, y: 0}
			case "":
				// keep current direction
			default:
				fmt.Println("Use only w/a/s/d.")
				WaitForEnter()
				continue
			}

			if nextDir.x == -dir.x && nextDir.y == -dir.y {
				nextDir = dir
			}
			dir = nextDir

			head := snake[0]
			newHead := point{x: head.x + dir.x, y: head.y + dir.y}

			if newHead.x < 0 || newHead.x >= width || newHead.y < 0 || newHead.y >= height || containsPoint(snake, newHead) {
				ClearScreen()
				fmt.Println("=== Snake ===")
				drawSnakeBoard(width, height, snake, food)
				fmt.Printf("\nGame Over! Final score: %d\n", score)
				RecordSnakeGame(score)
				break
			}

			snake = append([]point{newHead}, snake...)
			if newHead == food {
				score++
				food = randomFood(width, height, snake)
			} else {
				snake = snake[:len(snake)-1]
			}
		}

		again := strings.ToLower(ReadLine("Play again? (y/n): "))
		if again != "y" && again != "yes" {
			return
		}
	}
}

func drawSnakeBoard(width, height int, snake []point, food point) {
	fmt.Print("+")
	for i := 0; i < width; i++ {
		fmt.Print("--")
	}
	fmt.Println("+")

	for y := 0; y < height; y++ {
		fmt.Print("|")
		for x := 0; x < width; x++ {
			p := point{x: x, y: y}
			if p == snake[0] {
				fmt.Print("@ ")
			} else if p == food {
				fmt.Print("* ")
			} else if containsPoint(snake[1:], p) {
				fmt.Print("o ")
			} else {
				fmt.Print(". ")
			}
		}
		fmt.Println("|")
	}

	fmt.Print("+")
	for i := 0; i < width; i++ {
		fmt.Print("--")
	}
	fmt.Println("+")
}

func randomFood(width, height int, snake []point) point {
	for {
		p := point{x: rand.Intn(width), y: rand.Intn(height)}
		if !containsPoint(snake, p) {
			return p
		}
	}
}

func containsPoint(list []point, p point) bool {
	for _, v := range list {
		if v == p {
			return true
		}
	}
	return false
}
