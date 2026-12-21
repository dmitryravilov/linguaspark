# LinguaSpark API

Local single-user API. The database file is the account. See the repository README for the product boundary and the guarantees.

```bash
go test ./...
go run .
```

Listens on `127.0.0.1:8080`. Override with `HOST` and `PORT`. Override the database with `LINGUASPARK_DB`.

## Endpoints

### Decks

- `GET /api/decks`
- `POST /api/decks` with `name`
- `GET /api/decks/:id`
- `PUT /api/decks/:id`
- `DELETE /api/decks/:id` also deletes the deck's words and associations

### Words

- `GET /api/decks/:id/words`
- `POST /api/decks/:id/words` with `word` and `translation`
- `PUT /api/words/:id`
- `DELETE /api/words/:id`

### Study

- `GET /api/decks/:id/quiz` — 400 when the deck has fewer than four words
- `GET /api/decks/:id/flashcards`

### Associations

- `POST /api/associations` with `word_id`, `type`, and `value`
- `GET /api/decks/:id/associations`
- `DELETE /api/associations/:id`

### Streak

- `GET /api/streak`
- `POST /api/streak` — one count per calendar day for the local user `default`
