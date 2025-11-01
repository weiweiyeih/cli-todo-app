package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/aquasecurity/table" // go get github.com/aquasecurity/table
)

// defines a custom data type -> Names & types
type Todo struct {
	Title       string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time // pointer → can be nil (optional)
}

// defines Todos as a slice of Todo -> dynamic vs array -> cannot append()
type Todos []Todo

// This method is attached to the Todos type, with a pointer receiver *Todos.
// This function can modify the original slice (aka todos) — not just a copy.
// If we used (todos Todos), changes would only affect a copy (like passing by value).
// * = self in Python -> todo.add("text")
// todos is a method receiver -> todos.add()
func (todos *Todos) add(title string) {
	// := is shorthand for
	// var todo Todo
	// todo = Todo{ ... }
	todo := Todo{
		Title:       title,
		Completed:   false,
		CompletedAt: nil,
		CreatedAt:   time.Now(),
	}

	*todos = append(*todos, todo) // updating the original, not a copy
}

func (todos *Todos) validateIndex(index int) error {
	if index < 0 || index >= len(*todos) {
		err := errors.New("invalid Index")
		fmt.Println(err)
		return err
	}

	return nil
}

func (todos *Todos) delete(index int) error {
	t := *todos // It’s not strictly necessary, but it makes the code cleaner:

	if err := t.validateIndex(index); err != nil {
		return err
	}
	// ... -> unpack a slice into elements
	// eg. [3, 4, 5] -> 3, 4, 5
	// without ... -> append a "slice" to the original slice
	// with ... -> append the "elements" in a slice to the original slice
	*todos = append(t[:index], t[index+1:]...)

	return nil
}

func (todos *Todos) toggle(index int) error {
	t := *todos // It’s not strictly necessary, but it makes the code cleaner:

	if err := t.validateIndex(index); err != nil {
		return err
	}

	isCompleted := t[index].Completed

	// & = take the address of completionTime so it can be stored in a *time.Time field.
	// Type mismatch: CompletedAt expects *time.Time, but completionTime is time.Time.
	if !isCompleted {
		completionTime := time.Now()
		t[index].CompletedAt = &completionTime
	}

	t[index].Completed = !isCompleted

	return nil

}

func (todos *Todos) edit(index int, title string) error {
	t := *todos // It’s not strictly necessary, but it makes the code cleaner:

	if err := t.validateIndex(index); err != nil {
		return err
	}

	t[index].Title = title

	return nil

}

func (todos *Todos) print() {
	table := table.New(os.Stdout)
	table.SetRowLines(false)                                                  // no horizontal lines between row
	table.SetHeaders("#", "Title", "Completed", "Created At", "Completed At") // # -> index
	// loop
	for index, t := range *todos {
		// default values
		completed := "❌"
		completedAt := ""

		if t.Completed {
			completed = "✅"
			if t.CompletedAt != nil {
				completedAt = t.CompletedAt.Format(time.RFC1123)
			}
		}

		// add row to table
		// index: int -> string
		table.AddRow(strconv.Itoa(index), t.Title, completed, t.CreatedAt.Format(time.RFC1123), completedAt)
	}

	// print the table
	table.Render()
}
