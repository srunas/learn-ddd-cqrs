package book

import (
	"errors"

	"github.com/google/uuid"
)

type ID string

type Book struct {
	ID     ID
	Title  string
	Author string
}

func New(title string, author string) *Book {
	return &Book{
		ID:     ID(uuid.NewString()),
		Title:  title,
		Author: author,
	}
}

type Shelf struct {
	Author string
	Cap    int
	Books  []*Book
}

func (s *Shelf) AddBook(book *Book) error {
	if len(s.Books)+1 > s.Cap {
		return errors.New("too many books")
	}

	s.Books = append(s.Books, book)

	return nil
}
