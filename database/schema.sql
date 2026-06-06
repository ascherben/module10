CREATE TABLE movies (
    movie_id INTEGER PRIMARY KEY,
    name VARCHAR NOT NULL,
    year INTEGER,
    rank DOUBLE
);

CREATE TABLE actors (
    actor_id INTEGER PRIMARY KEY,
    first_name VARCHAR,
    last_name VARCHAR NOT NULL,
    gender VARCHAR
);

CREATE TABLE genres (
    movie_id INTEGER NOT NULL,
    genre VARCHAR NOT NULL,
    FOREIGN KEY (movie_id) REFERENCES movies(movie_id)
);

CREATE TABLE roles (
    actor_id INTEGER NOT NULL,
    movie_id INTEGER NOT NULL,
    role VARCHAR,
    FOREIGN KEY (actor_id) REFERENCES actors(actor_id),
    FOREIGN KEY (movie_id) REFERENCES movies(movie_id)
);
