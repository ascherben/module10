# Personal Movie Database

## Overview

This project builds a movie database from Northwestern University's edited IMDb files, covering films from 2000 onward. A Python script reads the CSV files into Polars DataFrames and stores them in a DuckDB database. A Go application then queries that database. The goal is to evaluate how Go can be used for a database-backed movie application.


## Project Structure

```text
Module10/
├── database/
│   ├── data/
│   │   ├── aan520_w5a_actors2000After.csv
│   │   ├── aan520_w5a_genres2000After.csv
│   │   ├── aan520_w5a_movies2000After.csv
│   │   ├── aan520_w5a_roles2000After.csv
│   │   └── movies.duckdb
│   ├── build.py
│   └── schema.sql
├── .gitignore
├── ai.txt
├── go.mod
├── go.sum
├── main.go
├── queries.go
├── queries_test.go
└── README.md
```

## Data Files

The project uses four edited IMDb data files:

```text
aan520_w5a_movies2000After.csv
aan520_w5a_genres2000After.csv
aan520_w5a_actors2000After.csv
aan520_w5a_roles2000After.csv
```
## Relational Database Setup

The database is built with DuckDB. I created a relational schema with four tables:

- **movies**
    - movie_id
    - name
    - year
    - rank
- **actors**
    - actor_id
    - first_name
    - last_name
    - gender
- **genres**
    - movie_id
    - genre
- **roles**
    - actor_id
    - movie_id
    - role


This structure makes it possible to join tables together. For example, the Go application joins the movies and genres tables to calculate the average movie rank by genre.

The schema is stored in:

`database/schema.sql`

The Python script in `database/build.py` reads the CSV files into Polars DataFrames. It then creates the DuckDB database and inserts the data into the relational tables.


## Setup

```bash
cd database
python3 -m pip install polars duckdb
python3 build.py
cd ..
```

This creates the DuckDB database here:

```text
database/data/movies.duckdb
```

## Running the Go Application

```bash
go run .
```

The Go program connects to the DuckDB database and runs a JOIN query between the `movies` and `genres` tables.

The queries answer these questions:

```text
What types of movies, by genre, receive the highest average ratings/ranks?
```

```text 
What are the top movies of 2001? 
```

## Tests

The test creates small test tables, inserts synthetic movie and genre data, and checks that the query returns the expected result.

```bash
go test ./...
```


## Building an Executable

To build the Go application on macOS or Linux:

```bash
go build -o movieapp .
./movieapp
```

To build the Go application on Windows:

```bash
go build -o movieapp.exe .
movieapp.exe
```

## Personal Collection, User Interactions, and Future Enhancements

IMDb knows everything about movies, but nothing about you. A personal collection table would bridge that gap, linking public IMDb data to what you actually own:

```sql
CREATE TABLE personal (
    collection_id INTEGER PRIMARY KEY,
    movie_id       INTEGER NOT NULL REFERENCES movies(movie_id),
    location       VARCHAR,
    format         VARCHAR,
    personal_rating DOUBLE,
    notes          VARCHAR
);
```

This would enable queries that IMDb alone cannot answer: which genres you own the most of, which movies you rate higher than their IMDb rank, or where a specific disc is physically stored.

A useful Go application would go beyond raw SQL, offering a simple menu for common tasks: searching by title or actor, browsing top-rated genres, adding or updating collection entries, and getting a watch suggestion for the evening.

Future enhancements could include personal movie reviews, a recommendation engine that surfaces highly-ranked films in genres you already rate well, and a lightweight web interface to replace the CLI.


## GenAI Tools & Sources 

**Sources**

Data Files:

 Last modified on August 20, 2022, the Northwestern archive is available at https://arch.library.northwestern.edu/concern/datasets/3484zh40n?locale=en  


**AI** 

I used GenAI tools to help debug Go code, understand what unit tests are appropriate, and revise the README. I reviewed, edited, tested, and ran the final code myself before submission.
