package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BankAccount struct {
	Owner        string
	Balance      float64
	Transactions []string
}

func NewBankAccount(owner string, initialBalance float64) *BankAccount {
	acc := &BankAccount{
		Owner:        owner,
		Balance:      initialBalance,
		Transactions: []string{},
	}
	if initialBalance > 0 {
		acc.Transactions = append(acc.Transactions, fmt.Sprintf("Initial deposit: +%.2f", initialBalance))
	}
	return acc
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be positive")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Deposit: +%.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdraw amount must be positive")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Withdraw: -%.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) PrintTransactions() {
	if len(a.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	fmt.Println("Transactions:")
	for _, t := range a.Transactions {
		fmt.Println("-", t)
	}
}
func RunMenu() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter account owner name: ")
	owner, _ := reader.ReadString('\n')
	owner = strings.TrimSpace(owner)
	if owner == "" {
		owner = "User"
	}

	acc := NewBankAccount(owner, 0)

	for {
		fmt.Println("\n--- Bank Menu ---")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Check Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Amount to deposit: ")
			input, _ := reader.ReadString('\n')
			amount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f. New balance: %.2f\n", amount, acc.GetBalance())
			}
		case "2":
			fmt.Print("Amount to withdraw: ")
			input, _ := reader.ReadString('\n')
			amount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f. New balance: %.2f\n", amount, acc.GetBalance())
			}
		case "3":
			fmt.Printf("Owner: %s | Balance: %.2f\n", acc.Owner, acc.GetBalance())
		case "4":
			acc.PrintTransactions()
		case "0":
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}
