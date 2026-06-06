package main

import (
	"database/sql"
	"fmt"
	"log"
	"path/filepath"

	_ "github.com/marcboeker/go-duckdb"
)

// This program connects to the DuckDB database file,
// executes a query to find the top genres by average rank,
// and prints the results in a formatted table

// Connect returns a connection to the DuckDB database file
func Connect(dbPath string) (*sql.DB, error) {

	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func main() {
	// Connect to the DuckDB database file
	dbPath := filepath.Join("database", "data", "movies.duckdb")
	fmt.Printf("Connecting to DuckDB at: %s\n", dbPath)

	// Connect to the database
	db, err := Connect(dbPath)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	fmt.Println("Connection successful")

	// Execute the query to get top genres by average rank
	topGenres, err := TopGenresByRank(db)
	if err != nil {
		log.Fatalf("Error executing query: %v", err)
	}

	// Print the results
	fmt.Println("\n Top Genres by Average Rank ")
	fmt.Printf("%-15s | %-10s | %-10s\n", "Genre", "Avg Rank", "Movie Count")
	for _, stat := range topGenres {
		fmt.Printf("%-15s | %-10.2f | %-10d\n", stat.Genre, stat.AvgRank, stat.MovieCount)
	}

	// Top 3 movies of 2001
	top2001, err := TopMoviesByYear(db, 2001, 3)
	if err != nil {
		log.Fatalf("Error executing query: %v", err)
	}

	fmt.Println("\n Top 3 Movies of 2001")
	fmt.Printf("%-30s | %-10s | %-6s\n", "Title", "Year", "Rank")
	for _, m := range top2001 {
		fmt.Printf("%-30s | %-10d | %-6.2f\n", m.Name, m.Year, m.Rank)
	}
}
