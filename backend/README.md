# LinguaSpark Backend

Go backend API for LinguaSpark language learning app.

## Setup

1. Install Go dependencies:
```bash
go mod download
```

2. Run the server:
```bash
go run main.go
```

The server will start on port 8080 (or PORT environment variable).

## API Endpoints

### Decks
- `GET /api/decks` - Get all decks
- `POST /api/decks` - Create a new deck
- `GET /api/decks/:id` - Get a specific deck
- `PUT /api/decks/:id` - Update a deck
- `DELETE /api/decks/:id` - Delete a deck

### Words
- `GET /api/decks/:id/words` - Get all words in a deck
- `POST /api/decks/:id/words` - Add a word to a deck
- `PUT /api/words/:id` - Update a word
- `DELETE /api/words/:id` - Delete a word

### Quiz & Flashcards
- `GET /api/decks/:id/quiz` - Get randomized quiz questions
- `GET /api/decks/:id/flashcards` - Get randomized flashcards

### Associations
- `POST /api/associations` - Create an association
- `GET /api/decks/:id/associations` - Get all associations for a deck
- `DELETE /api/associations/:id` - Delete an association

### Streak
- `GET /api/streak` - Get current streak
- `POST /api/streak` - Update streak (call after practice)

