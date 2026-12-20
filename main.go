package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/roninfr1508-rgb/assignment1/bank"
	"github.com/roninfr1508-rgb/assignment1/company"
	"github.com/roninfr1508-rgb/assignment1/library"
	"github.com/roninfr1508-rgb/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Assignment 1 Main Menu ===")
		fmt.Println("1. Library Management")
		fmt.Println("2. Shapes Demo")
		fmt.Println("3. Company Employees Demo")
		fmt.Println("4. Bank Account")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}
