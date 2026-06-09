package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("echo-buttons ready")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		fmt.Println("event:", scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("stdin error:", err)
	}
}
