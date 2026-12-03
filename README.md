# LivePoll — Real-Time Polling Application

A full-stack real-time polling application that allows
users to create polls, share voting links, collect
votes, and view live results without refreshing
the page.

## Live Demo

https://livepoll-rc5u.onrender.com

## GitHub Repository

https://github.com/obaid001/livepoll

## Features

- User registration and login
- JWT-based authentication
- Secure password hashing using bcrypt
- Create polls with multiple options
- Shareable public voting links
- Real-time vote count updates
- Live percentage-based result bars
- Cookie-based duplicate vote protection
- Personal poll management dashboard
- Owner-only poll deletion
- Server-side input validation
- Redis-based authentication rate limiting
- Responsive user interface
- Docker-based cloud deployment

## Technology Stack

| Layer | Technology |
|---|---|
| Frontend | React, JavaScript, CSS, Vite |
| Backend | Go, Gin |
| Database | MongoDB Atlas |
| Cache and Messaging | Redis Cloud |
| Real-Time Communication | Server-Sent Events (SSE) |
| Authentication | JWT and bcrypt |
| Deployment | Docker and Render |
| Version Control | Git and GitHub |

## System Architecture

```mermaid
flowchart TD
    A[React Frontend] <-->|HTTP and SSE| B[Go Gin Backend]
    B <-->|Persistent Storage| C[MongoDB Atlas]
    B <-->|Vote Cache and Pub/Sub| D[Redis Cloud]
```

## How Real-Time Voting Works

1. An authenticated user creates a poll.
2. The backend stores the poll in MongoDB.
3. The user shares the generated poll link.
4. Participants open the link and submit votes.
5. MongoDB atomically records each accepted vote.
6. Redis updates the cached vote counts.
7. Redis Pub/Sub notifies subscribed backend handlers.
8. Server-Sent Events notify connected browsers.
9. React fetches the latest results and updates
   the interface without a page refresh.

MongoDB acts as the permanent source of truth,
while Redis provides fast result retrieval and
real-time event distribution.

## Project Structure

```text
LivePoll-Project/
├── backend/
│   ├── main.go
│   ├── auth.go
│   ├── middleware.go
│   ├── ratelimit.go
│   ├── voter.go
│   ├── production.go
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── App.jsx
│   │   ├── Auth.jsx
│   │   ├── CreatePoll.jsx
│   │   ├── MyPolls.jsx
│   │   ├── PollOption.jsx
│   │   └── index.css
│   ├── package.json
│   └── vite.config.js
├── .gitignore
├── .dockerignore
├── Dockerfile
└── README.md
```

## API Endpoints

| Method | Endpoint | Authentication |
|---|---|---|
| POST | /api/auth/signup | Public |
| POST | /api/auth/login | Public |
| GET | /api/polls | Required |
| POST | /api/polls | Required |
| GET | /api/polls/:id | Public |
| POST | /api/polls/:id/vote | Public |
| GET | /api/polls/:id/results | Public |
| GET | /api/polls/:id/stream | Public |
| DELETE | /api/polls/:id | Owner only |
| GET | /health | Public |

## Local Installation

### Prerequisites

- Node.js
- Go
- Git
- MongoDB Atlas account
- Redis Cloud account

### Clone Repository

```bash
git clone https://github.com/obaid001/livepoll.git
cd livepoll
```

### Backend Setup

Create a `.env` file inside the backend directory.

```env
MONGODB_URI=your_mongodb_connection_string
DB_NAME=livepoll
REDIS_URL=your_redis_connection_string
JWT_SECRET=your_secure_random_secret
PORT=8080
```

Use a JWT secret of at least 32 bytes.
Configure MongoDB network access before running
the backend.

Never commit actual credentials to GitHub.

```bash
cd backend
go mod download
go run .
```

### Frontend Setup

Open a separate terminal from the project root.

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:5173 in your browser.

### Local Production Build

```bash
cd frontend
npm ci
npm run build
cd ../backend
go run .
```

Open http://localhost:8080.

Stop any previously running backend before
starting the production server.

## Security Features

- bcrypt password hashing
- Signed and expiring JWT tokens
- Protected poll management APIs
- Server-side ownership verification
- Signed HttpOnly voter cookies
- Atomic duplicate vote prevention per voter cookie
- Redis-based authentication rate limiting
- Environment-based secret management
- Secure cookies in production
- HTTPS through Render

## Deployment

The application is deployed on Render using a
multi-stage Docker build.

React is compiled into optimized static assets.
The Go backend serves both the frontend and
API endpoints through a single public URL.

MongoDB Atlas and Redis Cloud provide external
database and real-time messaging services.

## Testing

The following workflows were manually tested:

- Website accessibility
- User registration
- User login
- Poll creation
- Poll link sharing
- Anonymous voting
- Real-time result updates
- Duplicate vote prevention
- Poll deletion
- Dashboard functionality

## Current Limitations

- Render free-tier hosting may experience cold starts.
- Cookie-based voting protection can be bypassed
  by clearing cookies or using a different browser.
- Redis cache updates may be delayed during
  temporary Redis connectivity failures.
- Authentication rate limits may be shared by users
  behind the same reverse proxy.

## Future Improvements

- Poll expiration and scheduling
- Poll result export
- Advanced analytics
- QR code sharing
- Email verification
- Password recovery
- Automated integration tests

## AI Assistance

ChatGPT was used during development for guided
learning, code generation, debugging, architecture
planning, and deployment troubleshooting.

The application was implemented and manually
tested.