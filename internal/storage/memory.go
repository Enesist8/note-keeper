package storage

import (
	"awesomeProject3/internal/models"
	"sync"
)

type MemoryStorage struct {
	mu    sync.RWMutex
	notes map[string]models.Note
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{notes: make(map[string]models.Note)}
}

func (m *MemoryStorage) Create(note models.Note) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, exists := m.notes[note.ID]
	if exists {
		return ErrAlreadyExists
	}
	m.notes[note.ID] = note
	return nil
}

func (m *MemoryStorage) Get(id string) (models.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	note, exists := m.notes[id]
	if !exists {
		return models.Note{}, ErrNotFound
	}
	return note, nil
}

func (m *MemoryStorage) GetAll() ([]models.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var notes []models.Note
	for _, note := range m.notes {
		notes = append(notes, note)
	}
	return notes, nil
}

func (m *MemoryStorage) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, exists := m.notes[id]
	if !exists {
		return ErrNotFound
	}
	delete(m.notes, id)
	return nil
}

//func (m *MemoryStorage) Update (id string, updated models.Note) error
//{
//	m.mu.Lock()
//	defer m.mu.Unlock()
//	_, exists := m.notes[id]
//	if !exists {
//		return ErrNotFound
//}
//	m.notes[id] = updated
//	return nil
//
//}
