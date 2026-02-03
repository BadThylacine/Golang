# Albums Web Service

A RESTful web service built with Go and Gin framework for managing music albums. This service provides a complete CRUD API for album management with proper error handling, validation, and graceful shutdown.

## Features

- ✅ Full CRUD operations (Create, Read, Update, Delete)
- ✅ Input validation with Gin binding
- ✅ Thread-safe data operations
- ✅ Graceful server shutdown
- ✅ Environment-based configuration
- ✅ Clean architecture with separation of concerns
- ✅ RESTful API design
- ✅ Error handling with appropriate HTTP status codes

## Project Structure

```
web-service-gin/
├── main.go              # Application entry point with graceful shutdown
├── config/
│   └── config.go        # Configuration management
├── models/
│   └── album.go         # Album data model
├── service/
│   └── album_service.go # Business logic layer (thread-safe)
├── handlers/
│   ├── album_handler.go # Album HTTP handlers
│   └── home_handler.go  # Home page handler
└── routes/
    └── routes.go        # Route configuration
```

## Prerequisites

- Go 1.25.6 or higher
- Git (for cloning the repository)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd web-service-gin
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o web-service.exe .
```

Or run directly:
```bash
go run main.go
```

## Configuration

The application can be configured using environment variables:

- `HOST` - Server host (default: `localhost`)
- `PORT` - Server port (default: `8080`)

Example:
```bash
# Windows PowerShell
$env:HOST="0.0.0.0"
$env:PORT="3000"
go run main.go

# Linux/Mac
export HOST=0.0.0.0
export PORT=3000
go run main.go
```

## Running the Server

Start the server:
```bash
go run main.go
```

The server will start on `http://localhost:8080` by default.

To stop the server gracefully, press `Ctrl+C`. The server will wait up to 5 seconds for ongoing requests to complete before shutting down.

## API Endpoints

### Home

**GET /**  
Returns a welcome message.

**Response:**
```json
{
  "message": "Welcome to the Albums API",
  "version": "1.0.0"
}
```

### Albums

#### Get All Albums

**GET /albums**  
Returns a list of all albums.

**Response:**
```json
[
  {
    "id": "1",
    "title": "Blue Train",
    "artist": "John Coltrane",
    "price": 56.99
  },
  {
    "id": "2",
    "title": "Jeru",
    "artist": "Gerry Mulligan",
    "price": 17.99
  }
]
```

#### Get Album by ID

**GET /albums/:id**  
Returns a specific album by ID.

**Example:** `GET /albums/1`

**Response:**
```json
{
  "id": "1",
  "title": "Blue Train",
  "artist": "John Coltrane",
  "price": 56.99
}
```

**Error Response (404):**
```json
{
  "error": "album not found"
}
```

#### Create Album

**POST /albums**  
Creates a new album.

**Request Body:**
```json
{
  "id": "4",
  "title": "Kind of Blue",
  "artist": "Miles Davis",
  "price": 49.99
}
```

**Response (201):**
```json
{
  "id": "4",
  "title": "Kind of Blue",
  "artist": "Miles Davis",
  "price": 49.99
}
```

**Error Response (400) - Validation Error:**
```json
{
  "error": "Key: 'Album.Price' Error:Field validation for 'Price' failed on the 'gt' tag"
}
```

**Error Response (409) - Duplicate ID:**
```json
{
  "error": "album with this ID already exists"
}
```

#### Update Album

**PUT /albums/:id**  
Updates an existing album.

**Example:** `PUT /albums/1`

**Request Body:**
```json
{
  "id": "1",
  "title": "Blue Train (Remastered)",
  "artist": "John Coltrane",
  "price": 59.99
}
```

**Response (200):**
```json
{
  "id": "1",
  "title": "Blue Train (Remastered)",
  "artist": "John Coltrane",
  "price": 59.99
}
```

**Error Response (404):**
```json
{
  "error": "album not found"
}
```

#### Delete Album

**DELETE /albums/:id**  
Deletes an album by ID.

**Example:** `DELETE /albums/1`

**Response (204):** No content

**Error Response (404):**
```json
{
  "error": "album not found"
}
```

## Example Requests

### Using cURL

```bash
# Get all albums
curl http://localhost:8080/albums

# Get album by ID
curl http://localhost:8080/albums/1

# Create a new album
curl -X POST http://localhost:8080/albums \
  -H "Content-Type: application/json" \
  -d '{"id":"4","title":"Kind of Blue","artist":"Miles Davis","price":49.99}'

# Update an album
curl -X PUT http://localhost:8080/albums/1 \
  -H "Content-Type: application/json" \
  -d '{"id":"1","title":"Blue Train (Remastered)","artist":"John Coltrane","price":59.99}'

# Delete an album
curl -X DELETE http://localhost:8080/albums/1
```

### Using PowerShell (Windows)

```powershell
# Get all albums
Invoke-RestMethod -Uri http://localhost:8080/albums

# Get album by ID
Invoke-RestMethod -Uri http://localhost:8080/albums/1

# Create a new album
$body = @{
    id = "4"
    title = "Kind of Blue"
    artist = "Miles Davis"
    price = 49.99
} | ConvertTo-Json

Invoke-RestMethod -Uri http://localhost:8080/albums -Method POST -Body $body -ContentType "application/json"
```

## Validation Rules

The Album model has the following validation rules:

- `id`: Required
- `title`: Required
- `artist`: Required
- `price`: Required, must be greater than 0

## Technologies Used

- [Go](https://golang.org/) - Programming language
- [Gin](https://gin-gonic.com/) - Web framework
- [Gin Validator](https://github.com/go-playground/validator) - Input validation

## Architecture

The project follows a clean architecture pattern:

- **Models**: Data structures and validation rules
- **Service**: Business logic and data operations (thread-safe)
- **Handlers**: HTTP request/response handling
- **Routes**: Route configuration and middleware setup
- **Config**: Configuration management

## Thread Safety

The `AlbumService` uses mutex locks to ensure thread-safe operations when handling concurrent requests.

## License

This project is open source and available for educational purposes.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.


