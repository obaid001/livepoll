# Stage 1: Build React frontend
FROM node:26.13.1 AS frontend-builder

WORKDIR /app/frontend

COPY frontend/package*.json ./

RUN npm ci

COPY frontend/ ./

RUN npm run build


# Stage 2: Build Go backend
FROM golang:1.27.4-bookworm AS backend-builder

WORKDIR /app/backend

COPY backend/go.mod backend/go.sum ./

RUN go mod download

COPY backend/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /livepoll .


# Stage 3: Production server
FROM debian:bookworm-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=backend-builder /livepoll /app/livepoll

COPY --from=frontend-builder /app/frontend/dist /app/frontend/dist

ENV FRONTEND_DIST=/app/frontend/dist
ENV GIN_MODE=release
ENV COOKIE_SECURE=true
ENV PORT=10000

EXPOSE 10000

USER 10001:10001

CMD ["/app/livepoll"]