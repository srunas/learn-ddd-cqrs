package repository

import (
	"context"

	"firestarter/internal/domain/entity/book"
)

////go:generate moq -out library_moq.go . Library
//go:generate implgen --src library.go --interface-name Library --mod-relative --dst internal/infrastructure/repository --impl-package library_repository

type Library interface {
	ListShelves(ctx context.Context) ([]*book.Shelf, error)
	UpdateShelves(ctx context.Context, shelves []*book.Shelf) error
}
