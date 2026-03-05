package repository

import (
	"context"

	"firestarter/internal/domain/entity/book"
)

////go:generate moq -out book_moq.go . Book
//go:generate implgen --src book.go --interface-name Book --mod-relative --dst internal/infrastructure/repository --impl-package book_repository

type Book interface {
	Place(ctx context.Context, books []*book.Book) error
}
