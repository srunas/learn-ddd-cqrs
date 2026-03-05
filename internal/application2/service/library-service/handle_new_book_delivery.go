package library_service

import (
	context "context"
	"firestarter/internal/domain/entity/book"
	service "firestarter/internal/domain/service"

	"github.com/not-for-prod/observer/tracer/prospan"
)

func (s *Implementation) HandleNewBookDelivery(ctx context.Context, books service.Request) (service.Response, error) {
	ctx, span := prospan.Start(ctx)
	defer span.End()

	books := make([]*book.Book, 0, len(cmd.Books))

	for _, rawBook := range cmd.Books {
		bookEntity := book.New(rawBook.Title, rawBook.Author)
		books = append(books, bookEntity)
	}

	err := s.txManager.Do(
		ctx, func(ctx context.Context) error {
			shelves, err := s.library.ListShelves(ctx) // With lock
			if err != nil {
				return err
			}

			leftover := make([]*book.Book, 0, len(books))

			for _, shelf := range shelves {
				for _, bookEntity := range books {
					err = shelf.AddBook(bookEntity)
					if err != nil {
						leftover = append(leftover, bookEntity)
					}
				}
			}

			err = s.bookStore.Place(ctx, leftover)
			if err != nil {
				return err
			}

			err = s.library.UpdateShelves(ctx, shelves)
			if err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return Response{}, err
	}

	return Response{}, nil
}
