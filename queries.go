package main

import (
	"database/sql"
	"fmt"
)

// Genre holds the aggregated ranking data for a genre
type Genre struct {
	Genre      string
	AvgRank    float64
	MovieCount int
}

// Movie holds the title, year, and rank for a single movie
type Movie struct {
	Name string
	Year int
	Rank float64
}

// TopGenresByRank executes a JOIN query between movies
// and genres to find the highest-ranked genres
func TopGenresByRank(db *sql.DB) ([]Genre, error) {
	query := `
		SELECT 
			g.genre, 
			AVG(m.rank) as avg_rank, 
			COUNT(m.movie_id) as movie_count
		FROM movies m
		JOIN genres g ON m.movie_id = g.movie_id
		WHERE m.rank IS NOT NULL
		GROUP BY g.genre
		ORDER BY avg_rank DESC
		LIMIT 10;
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var results []Genre
	for rows.Next() {
		var stat Genre
		if err := rows.Scan(&stat.Genre, &stat.AvgRank, &stat.MovieCount); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		results = append(results, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return results, nil
}

// TopMoviesByYear returns the top n movies for a given year ordered by rank
func TopMoviesByYear(db *sql.DB, year, limit int) ([]Movie, error) {
	query := `
		SELECT name, year, rank
		FROM movies
		WHERE rank IS NOT NULL AND year = ?
		ORDER BY rank DESC
		LIMIT ?;
	`

	rows, err := db.Query(query, year, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var results []Movie
	for rows.Next() {
		var m Movie
		if err := rows.Scan(&m.Name, &m.Year, &m.Rank); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		results = append(results, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return results, nil
}
