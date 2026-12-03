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
	// Users table
	usersTable := `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL COLLATE NOCASE UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

	if _, err := db.Exec(usersTable); err != nil {
		db.Close()
		return nil, err
	}

	// User sessions table
	sessionsTable := `
CREATE TABLE IF NOT EXISTS sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
);`

	if _, err := db.Exec(sessionsTable); err != nil {
		db.Close()
		return nil, err
	}

	// Sessions index
	if _, err := db.Exec(`
    CREATE INDEX IF NOT EXISTS idx_sessions_user
    ON sessions(user_id);
`); err != nil {
		db.Close()
		return nil, err
	}
	// Search history table
	historyTable := `
CREATE TABLE IF NOT EXISTS search_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    query TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
);`

	if _, err := db.Exec(historyTable); err != nil {
		db.Close()
		return nil, err
	}

	// Search history index
	if _, err := db.Exec(`
    CREATE INDEX IF NOT EXISTS idx_search_history_user
    ON search_history(user_id);
`); err != nil {
		db.Close()
		return nil, err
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
func createUser(db *sql.DB, email, passwordHash string) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		email,
		passwordHash,
	)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func getUserByEmail(db *sql.DB, email string) (int64, string, error) {
	var id int64
	var passwordHash string

	err := db.QueryRow(
		"SELECT id, password_hash FROM users WHERE email = ?",
		email,
	).Scan(&id, &passwordHash)

	return id, passwordHash, err
}
