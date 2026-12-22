package shortener

import (
	"database/sql"
	"errors"
	"fmt"
	"uuid"
)

type LinkRepository struct {
	db *sql.DB
}

var ErrorLinkNotFound = errors.New("Shortlink not found.")

func NewLinkRepository(db *sql.DB) *LinkRepository {
	return &LinkRepository{db}
}

func (lr *LinkRepository) Create(l *Link) error {
	stmt, err := lr.db.Prepare("INSERT INTO shortlinks (uuid, src_url) VALUES (?,?)")
	if err != nil {
		return fmt.Errorf("Error to create INSERT statement: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(l.UUID(), l.SrcURL())
	if err != nil {
		return fmt.Errorf("Error to exec INSERT statement: %w", err)
	}

	return nil
}

func (lr *LinkRepository) Get(uuid uuid.UUID) (*Link, error) {
	var srcURL string
	err := lr.db.QueryRow("SELECT src_url FROM shortlinks WHERE uuid = ?", uuid).Scan(&srcURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Shortlink %s: %w", uuid, ErrorLinkNotFound)
		}

		return nil, fmt.Errorf("Error to Exec SELECT statement: %w", err)
	}

	return NewLink(uuid, srcURL), nil
}
