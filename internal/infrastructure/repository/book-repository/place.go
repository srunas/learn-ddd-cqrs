package book_repository

import (
	context "context"
	book "firestarter/internal/domain/entity/book"
)

func (i *Implementation) Place(ctx context.Context, books []*book.Book) error {
	panic("implement me")
}
