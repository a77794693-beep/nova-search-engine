package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestBasicSearch(t *testing.T) {
	results := search("Artificial Intelligence")

	if len(results) == 0 {
		t.Fatal("Expected search results")
	}
}

func TestLongQuestion(t *testing.T) {
	results := search("What is Artificial Intelligence?")

	if len(results) == 0 {
		t.Fatal("Expected results for long question")
	}
}

func TestNoMatchingResults(t *testing.T) {
	results := search("Underwater Volcanoes")

	if len(results) != 0 {
		t.Fatal("Expected no matching results")
	}
}

func TestSearchRanking(t *testing.T) {
	results := search("NOVA AI")

	if len(results) < 2 {
		t.Fatal("Expected at least two results")
	}

	if results[0].Score < results[1].Score {
		t.Fatal("Search ranking is incorrect")
	}
}
func TestCreateUser(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL COLLATE NOCASE UNIQUE,
			password_hash TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		t.Fatal(err)
	}

	password := "TestPassword123"

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	id, err := createUser(db, "test-nova@example.com", hash)
	if err != nil {
		t.Fatal(err)
	}

	if id <= 0 {
		t.Fatal("Invalid user ID")
	}

	_, storedHash, err := getUserByEmail(
		db,
		"test-nova@example.com",
	)
	if err != nil {
		t.Fatal(err)
	}

	if storedHash == password {
		t.Fatal("Password stored as plain text")
	}

	if !checkPassword(storedHash, password) {
		t.Fatal("Password verification failed")
	}
}
