package library

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	Books map[string]Book
}

func New() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// l3 addBook
func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return errors.New("Book with ID " + b.ID + " already exists")
	}
	l.Books[b.ID] = b
	return nil
}

// L4 give a book
func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return errors.New("Book" + id + " not found")

	}
	if book.IsBorrowed {
		return errors.New("Book" + id + " is already borrowed")
	}
	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

// L5 return books
func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return errors.New("Book" + id + " not found")
	}
	if !book.IsBorrowed {
		return errors.New("Book" + id + " is not borrowed")
	}
	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

// L6 List of Books
func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book
	for _, book := range l.Books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}

	}
	return availableBooks
}

// l7 Library console menu
func RunMenu() {
	lib := New()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("/nLibrary ")
		fmt.Print("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Println("ID: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)

			fmt.Println("Title: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)

			fmt.Println("Author: ")
			author, _ := reader.ReadString('\n')
			author = strings.TrimSpace(author)

			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error: ", err)
			} else {
				fmt.Println("Book added successfully")
			}

		case "2":
			fmt.Println("ID: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)

			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error: ", err)

			} else {
				fmt.Println("Book borrowed successfully")
			}
		case "3":
			fmt.Println("ID: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)

			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error: ", err)
			} else {
				fmt.Println("Book returned successfully")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No books available")
				continue
			}
			for _, b := range books {
				fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice, try again")
		}

	}
}
