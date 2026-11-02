package main

import "testing"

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
