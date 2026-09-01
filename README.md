# Movies API

A REST API for managing movies, genres, actors, and their many-to-many relationships. The application uses Go's `net/http` package, SQLite, and the `go-sqlite3` driver.

## Requirements

- Go 1.25 or newer
- SQLite support provided by `github.com/mattn/go-sqlite3`

## Run the server

From the repository root:

```powershell
go run ./cmd/api
```

The server listens on `http://localhost:8080` and creates `movies_database.db` in the current working directory. 

## API endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/movies` | List movies |
| GET | `/api/movies/{id}` | Get one movie |
| GET | `/api/movies?genre={id}` | Filter movies by genre |
| GET | `/api/movies?year={year}` | Filter movies by release year |
| GET | `/api/movies?actor={id}` | Filter movies by actor |
| GET | `/api/movies/{id}/actors` | List actors in a movie |
| POST | `/api/movies` | Create a movie and its associations |
| PATCH | `/api/movies/{id}` | Partially update a movie and associations |
| DELETE | `/api/movies/{id}` | Delete a movie |
| GET | `/api/genres` | List genres |
| GET | `/api/genres/{id}` | Get one genre |
| POST | `/api/genres` | Create a genre |
| PATCH | `/api/genres/{id}` | Update a genre |
| DELETE | `/api/genres/{id}` | Delete a genre |
| GET | `/api/actors` | List actors |
| GET | `/api/actors/{id}` | Get one actor |
| POST | `/api/actors` | Create an actor |
| PATCH | `/api/actors/{id}` | Update an actor |
| DELETE | `/api/actors/{id}` | Delete an actor |

Successful POST requests return `201 Created` and the created entity. Successful PATCH requests return `200 OK` and the updated entity. Successful DELETE requests return `204 No Content`.

## Request examples

Create a movie with relationships:

```json
{
  "Title": "Inception: New Chapter",
  "ReleaseYear": 2025,
  "Duration": "2h54m",
  "Genres": [{"ID": 1}, {"ID": 4}],
  "Actors": [{"ID": 1}]
}
```

Patch a movie instructions

```json
{
  "Title": "Inception: New Chapter",
  "ReleaseYear": 2025,
  "Duration": "2h54m",
  "Genres": [{"ID": 1}, {"ID": 4}],
  "Actors": [{"ID": 1}]
}
```


## Pagination

Collection endpoints accept zero-based `page` and `size` values. `size` must be between 1 and 100:

```text
GET /api/movies?page=0&size=10
```

Paginated responses contain `results`, `page`, and `size`. Invalid pagination values return `400 Bad Request`.

## MOVIE ADDITION SYNTAX

## PATCH RULES 

addindg and removing actors, how to add / remoove actors and genres

curl --location --request PATCH 'http://localhost:8080/api/movies/1' \
--header 'Content-Type: text/plain' \
--data '    {
        "Title": "Ince3ption",
        "ReleaseYear": 2010,
        "Duration": "2h28m",
        "Actors": [
            {
                "Name": "Bearnardo DiCaprio",
                "BirthDate": "1976-11-11"
            },
            {
                "ID": 11,
                "Name": "Scarlett Johansson",
                "BirthDate": "1984-11-22"
            }
        ],
        "Genres": [
            {
                "ID": 3
            },
            {
                "ID": 2,
                "Name": "Comedy"
            }
        ]
    }
'

# patch bad birthDate goes through, stays the same 

# invalid genres status code 

## global error handling

# ~~actors invalid deletion status code DONE~~

## pagination actor fix

## http://localhost:8080/api/movies/21/actors?page=0&size=10



## Deletion rules

Resources with existing relationships cannot be deleted by default. The API returns `400 Bad Request` with a descriptive message. Add `?force=true` to remove relationships and delete the resource. Missing movie and genre resources return `404 Not Found`.

## Project structure

- `cmd/api`: application entry point and server setup
- `internal/database`: SQLite schema and sample data
- `internal/handlers`: HTTP route registration and request handlers
- `internal/handlers/service`: validation and business logic
- `internal/models/repository`: raw SQL data access
- `internal/models`: API and database models
- `internal/errors`: typed HTTP error values

## Sample data

Database initialization includes 10 genres, 20 movies, and 19 actors, plus movie-genre and actor-movie relationship data.

## Postman

The repository includes `Movie Database API.postman_collection.json`. Import it into Postman and use `http://localhost:8080` to exercise CRUD, filtering, search, pagination, and error cases.
