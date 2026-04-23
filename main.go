package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// main запускает консольное меню генерации отчётов.
func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("1. Generate report")
		fmt.Println("2. Clear reports")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		choice, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "input error: %v\n", err)
			return
		}

		switch strings.TrimSpace(choice) {
		case "1":
			finalPath, err := generate()
			if err != nil {
				fmt.Fprintf(os.Stderr, "generation error: %v\n", err)
				continue
			}
			if err := openFile(finalPath); err != nil {
				fmt.Fprintf(os.Stderr, "open file error: %v\n", err)
			}
		case "2":
			if err := clearReports(); err != nil {
				fmt.Fprintf(os.Stderr, "clear reports error: %v\n", err)
			} else {
				fmt.Println("reports directory cleared")
			}
		case "0":
			return
		default:
			fmt.Println("unknown menu option")
		}
	}
}
