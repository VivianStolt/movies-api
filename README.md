# movies-api

## Project overview

Movies-API is a API server to handle a database of movies, actors and genres

## Setup instructions

Install sqlite3

go run .

## Usage guide

CRUD Operations:

# Movie
GET
POST
PATCH
DELETE
# Actor

# Genre

- Force deleting actor removes it from associated movies and deletes actor
- Movies can be filtered by ReleaseYear
  - GET /api/movies?year={releaseYear}
- Actor service has a function to get all the movies actor has appeared in
  - GET /api/movies?actor={actorId}
- Movie service has a function to get all the actors in a specific movie
  - GET /api/movies/{movieId}/actors
- movie service has a function to get all movies in a specific genre
  - GET /api/movies?genre={genreId}


## PROJECT NOTES

## TO-DO General Concepts

- Many-to-Many SQL join tables
  - Genre should have Many-to-Many relationship with Movie
  - Movie should have Many-to-Many relationship with Actor
  - Actor should have Many-to-Many relationship with Movie
    - Using join tables
    - movie and actor entities have a bidirectional many-to-many relationship
      - same for movie and genre, movie can have many genres, genre can have many movies
- Handler/Controller
  - Three route handlers for Genre, Movie, Actor
- Repository Layer & Service Layer
  - What's the difference? https://dev.to/team3/repository-pattern-in-golang-a-practical-guide-1kla
    - "Generally, services are supposed to contain domain and data transformation logic.        
    - " Repositories are only concerned with data access, both reading and writing."
  - Repository Layer
    - CRUD operations with raw SQL queries
  - Service Layer
    - Handle business Logic
      - Check if genre can be deleted without --force 
- HTTP handler functions
- ~~How Postman works and when can it be used~~

- Abstraction meant to hide the database:
  - Controller/Handler : HTTP requests, send responses (204 codes etc.)
  - Service : Parse / Validate
  - Repository : Talks to the database


## LATER / TESTING REQUIREMENTS

- Sample data has at least 5 genres, 20 movies, 15 actors
- ~~Repositories implement CRUD operations using raw SQL queries with the database/sql package~~
- The actor repository has a function to find actors by name using case-insensitive SQL queries
- Invalid birthDate (e.g. 1990-13-32)ft_loc
- Input validator with struct field checks or https://pkg.go.dev/github.com/go-playground/validator
- Postman Collection "Movie Database API" exists

## TESTING FUNCTIONALITIES CHECKLIST

- Force deleting actor removes it from associated movies and deletes actor
- Movies can be filtered by ReleaseYear
  - GET /api/movies?year={releaseYear}
- Actor service has a function to get all the movies actor has appeared in
  - GET /api/movies?actor={actorId}
- Movie service has a function to get all the actors in a specific movie
  - GET /api/movies/{movieId}/actors
- movie service has a function to get all movies in a specific genre
  - GET /api/movies?genre={genreId}

## SPECIFIC TESTING FUNCTIONALITIES, STATUS CODES AND RESPONSES

- Creating an entity with invalid data (e.g. empty/missing title for a movie) results in *400* status code
- Retrieving non-existent entity shows *404* status code (custom error variable *ErrNotFound*)
- Attempting to delete an existing relationship gives *400* status code *and* descriptive response body. Doesn't complete the operation.
- Movie's actors list can be updated with *PATCH*, being able to add and remove actors, giving *200* status code *and* updated entity object
- New movie with genres and actors can be made with a single *POST* request. It gives *201* status code *and* newly created entity object
- *DELETE* endpoints return *204* status code (No Content) on successful deletion
- *PATCH* endpoints return *200* status code (OK) and updated entity
- *PATCH* on *id* field returns *405* status code (Method Not Allowed)
- *GET* endpoints return *200* status code (OK) for Genre, Movie and Actor entities
- *POST* endpoints return *201* status code (Created) and the created entity.
- *POST* /api/actors with invalid *birthDate* returns *400* status code (Bad Request) *and* descriptive response body. Doesn't complete the operation.
- 

## SERVICE LAYER FUNCTIONALITIES
- Genre
  - ~~Create new genres~~
  - ~~Retrieve all genres~~
  - Specific genre by ID
  - Fetch all movies in a specific genre
    - JOIN TABLE
  - Modify genre name
  - Remove genre
- Movie
  - ~~Add new movies with their title, releaseYear, duration, genre and actors~~
  - ~~Retrieve all movies~~
  - Fetch specific movie by ID
  - Filter movies by genre or releaseYear
    - GET /api/movies?genre={genreId}
    - GET /api/movies?year={releaseYear}
  - Get all actors in a specific movie
    - GET /api/movies/{movieId}/actors
  - Fetch all movies an actor appeared in (right place? should it be in Actor service layer?)
    - GET /api/movies?actor={actorId}
      - JOIN TABLE
  - Updating movie's details: title, releaseYear, duration, genre, and actors
  - Remove a movie
- Actor
  - ~~Adding new actors with name and birthDate~~
  - ~~Retrieve all actors~~
  - Get specific actor by ID
  -~~ Filter actors by Name~~
    - ~~GET /api/actors?name={name}:~~
  - Modify details: name, birthDate, associated movies
  - ~~Remove an actor~~



# CURRENT TABLES AND THEIR SCHEMA
## Genre

CREATE TABLE Genre (
        id INTEGER PRIMARY KEY,
        name TEXT NOT NULL
);

## Movie

CREATE TABLE Movie (
        id INTEGER PRIMARY KEY,
        title TEXT NOT NULL,
        releaseYear INTEGER NOT NULL,
        duration INTEGER NOT NULL
);

## Actor

CREATE TABLE Actor (
        id INTEGER PRIMARY KEY,
        name TEXT NOT NULL,
        birthDate DATE NOT NULL
);

## JoinTable Many-to-Many Movie-Actor

## JoinTable Many-to-Many Movie-Genre

Movie
~~adding movie~~
~~adding spesific actors~~

Actor
~~filter actors by name~~
~~fetch all movies where actor has been~~
modify an existing actor's details (including their name, birth date, and associated movies)

EXTRA
Basic search for movie names