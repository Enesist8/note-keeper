package storage

import (
	"awesomeProject3/internal/models"
	"database/sql"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(connStr string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS notes (
    id VARCHAR(8) PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TEXT NOT NULL
)`)
	if err != nil {
		return nil, err
	}
	return &PostgresStorage{db: db}, nil

}

func (p *PostgresStorage) Create(note models.Note) error {
	_, err := p.db.Exec(`
INSERT INTO notes (id, title, content, created_at) VALUES ($1, $2, $3, $4)`, note.ID, note.Title, note.Content, note.CreatedAt)

	if err != nil {
		return err
	}
	return nil
}

func (p *PostgresStorage) Get(id string) (models.Note, error) {
	var note models.Note
	err := p.db.QueryRow(`
	SELECT id, title, content, created_at FROM notes WHERE id = $1`, id).Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt)
	if err == sql.ErrNoRows {
		return models.Note{}, ErrNotFound
	}
	if err != nil {
		return models.Note{}, err
	}
	return note, nil
}

func (p *PostgresStorage) GetAll() ([]models.Note, error) {
	rows, err := p.db.Query(`
SELECT id, title, content, created_at FROM notes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notes []models.Note
	for rows.Next() {
		var note models.Note
		rows.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt)
		notes = append(notes, note)
	}
	return notes, nil
}

func (p *PostgresStorage) Delete(id string) error {
	result, err := p.db.Exec(`DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
