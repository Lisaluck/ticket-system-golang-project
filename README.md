# Ticket System

A REST API backend with a React frontend for ticket management. Users can register, login, create tickets, view their own tickets, and update ticket status.

## Features

- **React frontend** — login/register, ticket dashboard, status updates
- User registration and login with JWT authentication
- Password hashing with bcrypt
- Ticket CRUD with ownership-based authorization
- Status flow: `open` → `in_progress` → `closed` (closed tickets cannot be reopened)
- SQLite persistence
- Dockerized deployment

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/health` | No | Health check |
| POST | `/auth/register` | No | Register a new user |
| POST | `/auth/login` | No | Login and receive JWT |
| POST | `/tickets` | Yes | Create a ticket |
| GET | `/tickets` | Yes | List own tickets |
| GET | `/tickets/{id}` | Yes | Get own ticket by ID |
| PATCH | `/tickets/{id}/status` | Yes | Update own ticket status |

Protected endpoints require `Authorization: Bearer <token>` header.

## Local Run

### Prerequisites

- Go 1.22+
- Docker (optional)

### Run with Go

```bash
cd frontend && npm install && npm run build && cd ..
go mod download
go run .
```

Open **http://localhost:8080** in your browser for the UI.

### Frontend dev mode (hot reload)

```bash
# Terminal 1 — backend
go run .

# Terminal 2 — frontend (proxies API to :8080)
cd frontend && npm install && npm run dev
```

Open **http://localhost:3000**

### Run with Docker

Build frontend first, then Docker:

```bash
cd frontend && npm install && npm run build && cd ..
docker build -t ticket-system .
docker run -p 8080:8080 ticket-system
```

Open **http://localhost:8080** for the UI.

### Health Check

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "status": "ok"
}
```

## Example Usage

### Register

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Create Ticket

```bash
curl -X POST http://localhost:8080/tickets \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"title":"Bug report","description":"Something is broken"}'
```

### List Tickets

```bash
curl http://localhost:8080/tickets \
  -H "Authorization: Bearer <token>"
```

### Get Ticket by ID

```bash
curl http://localhost:8080/tickets/1 \
  -H "Authorization: Bearer <token>"
```

### Update Ticket Status

```bash
curl -X PATCH http://localhost:8080/tickets/1/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"status":"in_progress"}'
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `JWT_SECRET` | `dev-secret-change-in-production` | Secret key for JWT signing |
| `DB_PATH` | `tickets.db` | Path to SQLite database file |

Copy `.env.example` to `.env` and adjust values as needed.

## GitHub Repository

**Repo:** [github.com/Lisaluck/ticket-system](https://github.com/Lisaluck/ticket-system)

### Push to GitHub (one-time setup)

```powershell
# 1. Login to GitHub (browser opens)
gh auth login

# 2. Create repo and push
cd "c:\Users\leeli\OneDrive\Documents\eva bharat"
gh repo create Lisaluck/ticket-system --public --source=. --remote=origin --push
```

If the repo already exists:

```powershell
git remote add origin https://github.com/Lisaluck/ticket-system.git
git push -u origin main
```

## Deployment

**Deployed URL:** _Add after Render deploy_

**Health Check URL:** _Add after Render deploy_ (e.g. `https://your-app.onrender.com/health`)

### Deploy on Render (free tier)

1. Push code to [GitHub](https://github.com/Lisaluck/ticket-system)
2. Go to [render.com](https://render.com) → **New** → **Blueprint**
3. Connect GitHub account → select `Lisaluck/ticket-system`
4. Render reads `render.yaml` automatically
5. Click **Apply** — deploy starts (~2–3 min)
6. Copy your public URL (e.g. `https://ticket-system-xxxx.onrender.com`)

### Other free options

- [Railway](https://railway.app)
- [Fly.io](https://fly.io)

## Assumptions

- Authentication uses email and password fields in JSON request bodies.
- JWT tokens expire after 24 hours.
- Ticket statuses follow strict sequential flow: `open` → `in_progress` → `closed`.
- A closed ticket cannot transition to any other status.
- Users can only view and modify tickets they created.
- SQLite is used for simple persistent storage.
- No admin role or ticket assignment features are implemented.

## Project Structure

```
├── frontend/        # React + Vite UI
├── main.go
├── static_embed.go  # Embeds frontend/dist into Go binary
├── internal/
│   ├── auth/        # JWT and password hashing
│   ├── config/      # Environment configuration
│   ├── handlers/    # HTTP handlers
│   ├── middleware/  # Auth middleware
│   ├── models/      # Data models
│   └── store/       # SQLite storage
├── Dockerfile
├── .env.example
└── README.md
```
