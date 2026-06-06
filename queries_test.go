package main

import (
	"database/sql"
	"testing"

	_ "github.com/marcboeker/go-duckdb"
)

// TestTopMoviesByYear tests the TopMoviesByYear function
// to ensure it returns the correct top movies for a given year
func TestTopMoviesByYear(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("Failed to open db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE movies (movie_id INTEGER, name VARCHAR, year INTEGER, rank DOUBLE);

		INSERT INTO movies VALUES
			(1, 'Best Movie',   2021, 9.5),
			(2, 'Second Movie', 2021, 8.0),
			(3, 'Third Movie',  2021, 7.0),
			(4, 'Fourth Movie', 2021, 6.0),
			(5, 'Old Movie',    2019, 9.9);
	`)
	if err != nil {
		t.Fatalf("Database setup failed: %v", err)
	}

	movies, err := TopMoviesByYear(db, 2021, 3)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if len(movies) != 3 {
		t.Fatalf("Expected 3 movies, got %d", len(movies))
	}

	if movies[0].Name != "Best Movie" {
		t.Errorf("Expected first movie to be Best Movie, got %s", movies[0].Name)
	}

	// verify 2019 movie is excluded
	for _, m := range movies {
		if m.Year != 2021 {
			t.Errorf("Expected only 2021 movies, got year %d", m.Year)
		}
	}

	// verify descending rank order
	for i := 1; i < len(movies); i++ {
		if movies[i].Rank > movies[i-1].Rank {
			t.Errorf("Movies not in descending rank order at index %d", i)
		}
	}
}

// TestTopGenresByRank tests the TopGenresByRank function
// to ensure it returns the correct genres ordered by average rank
func TestTopGenresByRank(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("Failed to open db: %v", err)
	}
	defer db.Close()

	// Create tables and insert minimal test data all at once
	_, err = db.Exec(`
        CREATE TABLE movies (movie_id INTEGER, name VARCHAR, year INTEGER, rank DOUBLE);
        CREATE TABLE genres (movie_id INTEGER, genre VARCHAR);

        INSERT INTO movies VALUES 
            (1, 'Movie A', 2000, 9.0), 
            (2, 'Movie B', 2000, 8.0), 
            (3, 'Movie C', 2000, 5.0);
            
        INSERT INTO genres VALUES 
            (1, 'Action'), 
            (2, 'Sci-Fi'), 
            (3, 'Horror');
    `)
	if err != nil {
		t.Fatalf("Database setup failed: %v", err)
	}

	// Run the function
	stats, err := TopGenresByRank(db)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	// Verify we got exactly 3 genres back
	if len(stats) != 3 {
		t.Fatalf("Expected 3 genres, got %d", len(stats))
	}

	// Verify the descending order is correct
	if stats[0].Genre != "Action" || stats[1].Genre != "Sci-Fi" || stats[2].Genre != "Horror" {
		t.Errorf("Genres not ordered correctly. Expected Action, Sci-Fi, Horror. Got: %s, %s, %s",
			stats[0].Genre, stats[1].Genre, stats[2].Genre)
	}
}
