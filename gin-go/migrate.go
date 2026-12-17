package main

import (
	"database/sql"
	"fmt"
	"strings"
)

// migrate creates and seeds the same schema as the other implementations. It is
// idempotent, so redeploys can run it again.
func migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS authors (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NULL DEFAULT NULL,
    updated_at TIMESTAMP NULL DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
		`CREATE TABLE IF NOT EXISTS chirps (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    text VARCHAR(255) NOT NULL,
    author_id BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP NULL DEFAULT NULL,
    updated_at TIMESTAMP NULL DEFAULT NULL,
    INDEX chirps_author_id_index (author_id),
    CONSTRAINT chirps_author_id_foreign FOREIGN KEY (author_id) REFERENCES authors (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}

	const timestamp = "'2026-01-01 00:00:00'"
	authors := make([]string, 0, 10)
	for id := 1; id <= 10; id++ {
		authors = append(authors, fmt.Sprintf("(%d, 'author%d', %s, %s)", id, id, timestamp, timestamp))
	}
	statements = append(statements, "INSERT INTO authors (id, username, created_at, updated_at) VALUES "+
		strings.Join(authors, ", ")+" ON DUPLICATE KEY UPDATE id = id")

	chirps := make([]string, 0, 200)
	for id := 1; id <= 200; id++ {
		chirps = append(chirps, fmt.Sprintf("(%d, 'Chirp %d', %d, %s, %s)", id, id, (id-1)%10+1, timestamp, timestamp))
	}
	statements = append(statements, "INSERT INTO chirps (id, text, author_id, created_at, updated_at) VALUES "+
		strings.Join(chirps, ", ")+" ON DUPLICATE KEY UPDATE id = id")

	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}
	return nil
}
