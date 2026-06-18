package storage

import (
	"awesomeProject3/internal/models"
	"errors"
)

var (
	ErrNotFound      = errors.New("note not found")
	ErrAlreadyExists = errors.New("note already exists")
)

type Storage interface {
	Create(note models.Note) error
	Get(id string) (models.Note, error)
	GetAll() ([]models.Note, error)
	Delete(id string) error
}
