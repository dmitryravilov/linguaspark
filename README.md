# LinguaSpark

A local practice desk for one person: a few decks, flashcards, a short quiz, and one streak.

LinguaSpark stays on this machine. The database file is the whole account. There is no login, no sharing, and no hosted deployment in this repository. Accounts and a public service would be a different product.

The API listens on `127.0.0.1:8080` unless `HOST` is set. Binding anywhere other than localhost requires `LINGUASPARK_ALLOW_REMOTE=1`, because this API has no login. The Vue app proxies `/api` to that address.

## What the app guarantees

- A quiz has at most ten questions. Each question includes the right translation and at most three other distinct ones. Repeated translations stop the option list. They do not spin.
- A deck with fewer than four words is not a quiz. That request returns 400.
- An id that is not a positive integer returns 400. A missing deck, word, or association returns 404.
- Deleting a deck deletes its words and their associations. Foreign keys are turned on for the single SQLite connection, so that rule holds for every statement.
- An empty list is `[]`.
- The client receives "Something went wrong" when the database fails. The SQL text stays in the log.
- The streak belongs to the single local user, `default`. Practicing again on the same calendar day does not increase it. Missing a day starts it over at one.

## Run

```bash
cd backend
go test ./...
go run .
```

The database file is `linguaspark.db` in the working directory. Set `LINGUASPARK_DB` to another SQLite DSN when you want a different file. `PORT` defaults to `8080`. `HOST` defaults to `127.0.0.1`.

```bash
cd frontend
npm install
npm run dev
```

The UI is at http://localhost:5173.

## Layout

```
backend/internal/database   SQLite schema, foreign keys, one connection
backend/internal/handlers   HTTP behavior for decks, study, and the streak
backend/internal/server     Routes
frontend/src                Vue screens
```

## API

| Method | Path | |
| --- | --- | --- |
| GET, POST | `/api/decks` | List or create a deck |
| GET, PUT, DELETE | `/api/decks/:id` | Read, rename, or delete a deck |
| GET, POST | `/api/decks/:id/words` | Words in a deck |
| PUT, DELETE | `/api/words/:id` | Edit or remove a word |
| GET | `/api/decks/:id/quiz` | Up to ten multiple-choice questions |
| GET | `/api/decks/:id/flashcards` | Shuffled cards |
| POST | `/api/associations` | Attach an emoji, image, or note to a word |
| GET | `/api/decks/:id/associations` | Associations in a deck |
| DELETE | `/api/associations/:id` | Remove an association |
| GET, POST | `/api/streak` | Read or record today's practice |

## Tests

`go test ./...` covers the foreign-key cascade, the one-streak-per-user cleanup, empty lists, 400 and 404 responses, the quiz bound, and a same-day streak. GitHub Actions runs those tests and a frontend production build on every push.
