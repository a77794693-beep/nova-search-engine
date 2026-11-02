package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func openDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "nova.db")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS documents (
		title TEXT PRIMARY KEY,
		content TEXT NOT NULL
	);`

	if _, err := db.Exec(query); err != nil {
		db.Close()
		return nil, err
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM documents").Scan(&count); err != nil {
		db.Close()
		return nil, err
	}

	if count == 0 {
		for _, doc := range documents {
			_, err := db.Exec(
				"INSERT INTO documents (title, content) VALUES (?, ?)",
				doc.Title,
				doc.Content,
			)
			if err != nil {
				db.Close()
				return nil, err
			}
		}
	}
	for _, doc := range documents {
		_, err := db.Exec(
			"INSERT OR IGNORE INTO documents (title, content) VALUES (?, ?)",
			doc.Title,
			doc.Content,
		)
		if err != nil {
			db.Close()
			return nil, err
		}
	}
	fmt.Println("NOVA Database initialized successfully")

	return db, nil
}

func loadDocuments(db *sql.DB) ([]Document, error) {
	rows, err := db.Query("SELECT title, content FROM documents")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var loadedDocuments []Document

	for rows.Next() {
		var doc Document

		err := rows.Scan(&doc.Title, &doc.Content)
		if err != nil {
			return nil, err
		}

		loadedDocuments = append(loadedDocuments, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return loadedDocuments, nil
}
