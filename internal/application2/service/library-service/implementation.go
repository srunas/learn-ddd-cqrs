package library_service

import (
	"firestarter/internal/domain/repository"

	"github.com/avito-tech/go-transaction-manager/trm/manager"
)

type Implementation struct {
	bookRepo    repository.Book
	libraryRepo repository.Library
	supplyRepo  repository.Supplystore
	txManager   *manager.Manager
}

func NewImplementation() *Implementation {
	return &Implementation{}
}
