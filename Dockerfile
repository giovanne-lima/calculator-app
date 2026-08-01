# syntax=docker/dockerfile:1

# ---- Stage 1: build the React frontend ----
FROM node:20-alpine AS frontend
WORKDIR /web
COPY calculator-web/package.json calculator-web/package-lock.json ./
RUN npm ci
COPY calculator-web/ ./
RUN npm run build

# ---- Stage 2: build the Go backend (embeds the frontend) ----
FROM golang:1.22-alpine AS backend
WORKDIR /app
COPY calculator-api/go.mod ./
RUN go mod download
COPY calculator-api/ ./
# Replace the placeholder with the real production bundle so //go:embed picks
# it up at compile time.
COPY --from=frontend /web/dist ./internal/web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /calculator ./cmd/server

# ---- Stage 3: minimal runtime ----
FROM scratch
COPY --from=backend /calculator /calculator
EXPOSE 8080
ENTRYPOINT ["/calculator"]
