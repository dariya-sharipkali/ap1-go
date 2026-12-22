package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			fmt.Println("Book not found")
			return
		}

		fmt.Println("Error:", err)
		return
	}

	fmt.Println(b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, fmt.Errorf("fake finder: %w", catalog.ErrNotFound)
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Alan Donovan", Year: 2015},
		{ID: 2, Title: "Clean Code", Author: "Robert Martin", Year: 2008},
		{ID: 3, Title: "Atomic Habits", Author: "James Clear", Year: 2018},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("Error:", err)
		}
	}

	err := c.Add(books[0])
	if errors.Is(err, catalog.ErrDuplicateID) {
		fmt.Println("Duplicate ID detected")
	}

	fmt.Println("Total books:", c.Len())

	for _, b := range c.All() {
		fmt.Println(b)
	}

	fmt.Println("--- Find books ---")
	show(c, 2)
	show(c, 42)

	fmt.Println("--- Fake finder ---")
	show(fakeFinder{}, 7)
}
