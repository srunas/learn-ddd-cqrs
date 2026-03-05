package service

import "context"

////go:generate moq -out library_moq.go . Library
//go:generate implgen --src library.go --interface-name Library --mod-relative --dst internal/application2/service --impl-package library_service

type Book struct {
	Title  string
	Author string
}

type Request struct {
	Books []*Book
}

type Response struct{}

type Library interface {
	HandleNewBookDelivery(ctx context.Context, books Request) (Response, error)
}
