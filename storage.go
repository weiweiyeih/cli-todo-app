package main

import (
	"encoding/json"
	"os"
)

// Go generics
type Storage[T any] struct {
	Filename string
}

// You return a *Storage[T] because: (with *)
//   - You usually want to work with one shared storage object, not copies.
//   - Later methods on it have pointer receivers:
func NewStorage[T any](filename string) *Storage[T] {
	return &Storage[T]{Filename: filename} // return the same type to which we called on
}

func (s *Storage[T]) Save(data T) error {
	// add 4-space indentation
	fileData, err := json.MarshalIndent(data, "", "    ")

	if err != nil {
		return err
	}

	return os.WriteFile(s.Filename, fileData, 0644)

}

// not necessarily Capitalized if this is under main package
func (s *Storage[T]) Load(data *T) error {
	fileData, err := os.ReadFile(s.Filename)

	if err != nil {
		return err
	}

	return json.Unmarshal(fileData, data)
}
