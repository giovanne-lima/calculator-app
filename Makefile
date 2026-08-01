.PHONY: test test-backend test-frontend cover cover-backend cover-frontend build docker run dev

# Run all unit tests for both layers.
test: test-backend test-frontend

test-backend:
	cd calculator-api && go test ./... -cover

test-frontend:
	cd calculator-web && npm run test

# Generate coverage reports.
cover: cover-backend cover-frontend

cover-backend:
	cd calculator-api && go test ./... -coverprofile=coverage.out && go tool cover -html=coverage.out -o coverage.html
	@echo "Backend coverage: calculator-api/coverage.html"

cover-frontend:
	cd calculator-web && npm run coverage
	@echo "Frontend coverage: calculator-web/coverage/index.html"

# Build the production Docker image (frontend + backend in one binary).
docker:
	docker build -t calculator-app .

# Run the containerized app on :8080.
run:
	docker run --rm -p 8080:8080 calculator-app

# Local backend dev server.
dev-backend:
	cd calculator-api && go run ./cmd/server

# Local frontend dev server (proxies /api to localhost:8080).
dev-frontend:
	cd calculator-web && npm run dev
