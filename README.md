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
| GET | `/api/actors?name={some_actors_name}` | Search with actor's name |
| --- | --- | --- |

Successful POST requests return `201 Created` and the created entity. Successful PATCH requests return `200 OK` and the updated entity. Successful DELETE requests return `204 No Content`.

## Request examples

The examples below show the intended request structure for each resource and the exact rules for relationship data.

### Create an actor

Use `POST /api/actors` to create a single actor.

```json
{
  "Name": "Christian Bale",
  "BirthDate": "1974-01-30"
}
```

- `Name` is required.
- `BirthDate` must use the `YYYY-MM-DD` format.
- This is the format accepted by the API and should be sent as a string.

### Create a genre

Use `POST /api/genres` to create a single genre.

```json
{
  "Name": "Psychological Drama"
}
```

- For a genre, only the `Name` field is used.
- No date or ID is required when creating a genre.

### Patch an actor

Use `PATCH /api/actors/{id}` to update an actor.

```json
{
  "Name": "Christian Bale",
  "BirthDate": "1974-01-30"
}
```

- This example shows how to change both the actor name and the birthday.
- The birthday must still be in `YYYY-MM-DD` format.
- If you want to update only one field, the API still expects the actor data to be valid for the record being edited, so the value you send must match the valid format expected by the server.

### Patch a genre

Use `PATCH /api/genres/{id}` to update a genre.

```json
{
  "Name": "Action Thriller"
}
```

- A genre patch only changes the `Name` field.
- The `Name` value must not be empty.

### Create a movie

Use `POST /api/movies` to create a movie and optionally connect actors and genres.

```json
{
  "Title": "The Dark Knight",
  "ReleaseYear": 2008,
  "Duration": "2h32m",
  "Actors": [
    {
      "Name": "Heath Ledger",
      "BirthDate": "1979-04-04"
    },
    {
      "Name": "Christian Bale",
      "BirthDate": "1974-01-30"
    }
  ],
  "Genres": [
    {
      "Name": "Thriller"
    },
    {
      "Name": "Psychological Drama"
    }
  ]
}
```

- `Title` is the movie title.
- `ReleaseYear` is the release year as an integer, for example `2008`.
- `Duration` is sent as a Go-style duration string such as `"2h32m"`, `"1h36m"`, or `"90m"`. The API parses this value using Go duration syntax, so the proper format is a string like `"1h36m"`.
- Actor objects inside the movie follow the same rules as standalone actors: each actor needs `Name` and `BirthDate` in `YYYY-MM-DD` format.
- Genre objects inside the movie follow the same rules as standalone genres: only `Name` is required.
- You can add as many actors and genres as you want in the list.
- If an actor or genre already exists in the database, the API reuses it automatically.
- If the actor or genre does not exist yet, it is created automatically when the movie is created.
- This means you do not need to create the actor/genre separately before creating the movie, unless you want to manage them independently first.

### Patch a movie

Use `PATCH /api/movies/{id}` to update a movie partially.

#### Example 1: change the title, year, and duration

```json
{
  "Title": "The Dark Knight Rises",
  "ReleaseYear": 2012,
  "Duration": "2h44m"
}
```

- This updates only the values provided in the JSON body.
- Any field that is omitted is left unchanged.
- For example, if you do not include `Title`, the title is not changed.
- If you do not include `ReleaseYear`, the release year is not changed.
- If you do not include `Duration`, the duration is not changed.
- The duration must still be in a valid duration-like format such as `"2h44m"` or `"90m"`.

#### Example 2: update only the relationship lists

```json
{
  "Actors": [
    {
      "Name": "Anne Hathaway",
      "BirthDate": "1982-11-12"
    },
    {
      "Name": "Christian Bale",
      "BirthDate": "1974-01-30"
    }
  ],
  "Genres": [
    {
      "Name": "Action"
    },
    {
      "Name": "Drama"
    }
  ]
}
```

- When `Actors` or `Genres` is included in a movie PATCH request with a non-null array value, it replaces the movie's current actor/genre connections with the list you supplied.
- If you leave them out of the request or set `"Actors": null` or `"Genres": null`, the API leaves the existing connection list unchanged.
- The movie patch does not edit the existing actor or genre records themselves.
- If a new actor or genre is provided with a new name, the API creates that new actor or genre record automatically.
- If an actor or genre already exists, the existing database record is reused automatically.
- If you add new actors or genres, you must include the full list of actors or genres that should remain connected to the movie. Any omitted existing relationships will be removed.

#### Example 3: remove all actors or all genres from a movie

```json
{
  "Actors": []
}
```

or

```json
{
  "Genres": []
}
```

- Sending an empty array for `Actors` or `Genres` removes the movie's links to those records entirely.
- This leaves the movie with no actors or no genres, depending on which field you sent as an empty list.
- The relationship removal is complete: the movie is left without those connections.

#### Example 4: remove all relationships from a movie at once

```json
{
  "Actors": [],
  "Genres": []
}
```

- This clears both actor and genre relationships from the movie in one request.
- This is the equivalent of removing all the current associations for that movie.

## PATCH rules

Rules for using `PATCH` to add and remove movie relationships:

- If `Genres` or `Actors` is missing from the PATCH JSON body, the API does not update those relationships.
- If `Genres` or `Actors` is present and its value is `null`, the API leaves the existing actor or genre links unchanged.
- If `Genres` or `Actors` is present and its value is an empty array (`[]`), the API removes all actor or genre links for that movie.
- If `Actors` or `Genres` is present with values, those values replace the current list of links for the movie.
- The movie patch is not a merge operation: it does not append to the existing actors or genres unless you explicitly include the full desired list.
- If you omit `Title`, `ReleaseYear`, or `Duration` from the patch body, those fields are left unchanged.
- If you include `Actors` or `Genres` with new names that do not already exist, those new records are created automatically.
- If you include existing actor or genre names, the database record is reused automatically.
- For a movie patch, existing actor and genre records are not updated by name alone unless you are actually creating a new record with a different name.
- If you want to keep existing actor or genre links while adding a new one, include the full current list in the JSON body so that the old ones are not accidentally removed.

## Deletion rules

- Resources with existing relationships cannot always be deleted directly. If a resource is still connected to other records, the API returns `400 Bad Request` with a descriptive message unless `?force=true` is added.
- Use `DELETE /api/movies/{id}?force=true` to remove a movie and also delete its related links.
- Use `DELETE /api/actors/{id}?force=true` or `DELETE /api/genres/{id}?force=true` when needed to remove associated records.
- Movie PATCH can also remove relationships without deleting the movie itself. For example, using `"Actors": []` or `"Genres": []` clears the relation data for that movie while leaving the movie record intact.
- Missing movie, actor, or genre resources return `404 Not Found`.

## Pagination

Collection endpoints accept zero-based `page` and `size` values. `size` must be between 1 and 100:

```text
GET /api/movies?page=0&size=10
```

Paginated responses contain `results`, `page`, and `size`. Invalid pagination values return `400 Bad Request`.

## PATCH RULES 

Rules how to use PATCH to add and remove actors and genres:

- if "Genres": or "Actors": is missing from the body of the PATCH request, the respective values won't be updated.
- If you input "Genres": or "Actors": with an empty array it will remove all the actors and/or genres with that PATCH request
- If you add an actor or genre with PATCH, and you don't include the other actors in the movie, the handler will interpret it that you wish to delete the other actors/genres, and have the new added actors/genres be the only ones involved in the movie
  - Therefore, to add only one new actor/genre to a movie, you need to list all the previous actors currently connected to the movie in the database. For example, you can use the endpoint `GET /api/movies/{id}/actors` to get all the actors in one movie.
- You can add newly create actors and genres by writing their necessary data without the ID value.

- To PATCH, use PATCH endpoint `/api/movies/{id}` in Postman or a similar software, or use terminal and `-curl`:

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
