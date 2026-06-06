from pathlib import Path

import duckdb
import polars as pl


DATA_DIR = Path("data")
DATABASE_PATH = DATA_DIR / "movies.duckdb"
SCHEMA_PATH = Path("schema.sql")


def read_csv(file_name: str) -> pl.DataFrame:
    file_path = DATA_DIR / file_name

    if not file_path.exists():
        raise FileNotFoundError(f"Missing file: {file_path}")

    return pl.read_csv(file_path, infer_schema_length=10000)


def build_database() -> None:
    DATA_DIR.mkdir(parents=True, exist_ok=True)

    # Read CSV files into Polars DataFrames
    movies = read_csv("aan520_w5a_movies2000After.csv")
    genres = read_csv("aan520_w5a_genres2000After.csv")
    actors = read_csv("aan520_w5a_actors2000After.csv")
    roles = read_csv("aan520_w5a_roles2000After.csv")

    # Print column names so the schema can be checked against the files
    print("Movies:", movies.columns)
    print("Genres:", genres.columns)
    print("Actors:", actors.columns)
    print("Roles:", roles.columns)

    with duckdb.connect(str(DATABASE_PATH)) as connection:
        connection.execute("DROP TABLE IF EXISTS roles")
        connection.execute("DROP TABLE IF EXISTS genres")
        connection.execute("DROP TABLE IF EXISTS actors")
        connection.execute("DROP TABLE IF EXISTS movies")

        schema_sql = SCHEMA_PATH.read_text()
        connection.execute(schema_sql)

        connection.register("movies_df", movies)
        connection.register("genres_df", genres)
        connection.register("actors_df", actors)
        connection.register("roles_df", roles)

        connection.execute("INSERT INTO movies SELECT * FROM movies_df")
        connection.execute("INSERT INTO genres SELECT * FROM genres_df")
        connection.execute("INSERT INTO actors SELECT * FROM actors_df")
        connection.execute("INSERT INTO roles SELECT * FROM roles_df")

    print(f"Created DuckDB database: {DATABASE_PATH}")


if __name__ == "__main__":
    build_database()