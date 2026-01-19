# LinguaSpark

LinguaSpark is a lightweight, playful web app for learning languages.  
Build word decks, practice with flashcards and quizzes, match associations,  
and keep track of your daily streaks.

## Features

- **Word Deck Builder** – Create and manage custom decks with translations and associations
- **Randomized Quizzes** – Test your knowledge with multiple‑choice questions
- **Flashcards** – Practice vocabulary through repetition
- **Association Matching** – Connect words with emojis, images, or related meanings
- **Streak Counter** – Track daily practice and stay consistent

## Tech Stack

- **Frontend**: Vue.js 3 + Tailwind CSS
- **Backend**: Go (Gin framework)
- **Database**: SQLite
- **Deployment**: Vercel/Netlify (frontend) and Railway/Render/Fly.io (backend)

## Getting Started

### Backend

```bash
cd backend
go mod download
go run main.go
```

The API will be available at `http://localhost:8080`

### Frontend

```bash
cd frontend
npm install
npm run dev
```

The app will be available at `http://localhost:5173`

## Project Structure

```
linguaspark/
├── backend/
│   ├── main.go
│   ├── internal/
│   │   ├── database/
│   │   ├── handlers/
│   │   └── models/
│   └── go.mod
└── frontend/
    ├── src/
    │   ├── views/
    │   ├── services/
    │   └── router/
    ├── package.json
    └── vite.config.js
```

## API Endpoints

See `backend/README.md` for complete API documentation.

## License

MIT
