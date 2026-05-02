package games

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

func ReadLine(prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func WaitForEnter() {
	_ = ReadLine("\nPress Enter to continue...")
}
