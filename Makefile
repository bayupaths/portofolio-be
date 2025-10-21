# ============================================================
# Project Info
# ============================================================
APP_NAME=portofolio-be
CMD_DIR=./cmd/api
BUILD_DIR=./bin

# ============================================================
# Commands
# ============================================================

# Jalankan aplikasi
run:
	@echo "Running $(APP_NAME)..."
	go run $(CMD_DIR)

# Build binary
build:
	@echo "Building binary..."
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Jalankan binary hasil build
start:
	@echo "Starting binary..."
	$(BUILD_DIR)/$(APP_NAME)

# Jalankan semua unit test
test:
	@echo "Running tests..."
	go test ./... -v

# Jalankan dengan race detector
test-race:
	@echo "Running tests with race detector..."
	go test -race ./...

# Jalankan linter (pastikan sudah install golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run

# Format otomatis kode Go
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Hapus cache & build
clean:
	@echo "Cleaning build and cache..."
	rm -rf $(BUILD_DIR)
	go clean -cache -modcache
	@echo "Clean done"

# ============================================================
# Utilities
# ============================================================

# Install dependensi module Go
deps:
	@echo "Downloading dependencies..."
	go mod tidy
	go mod download

# Jalankan migrasi database (opsional)
migrate:
	@echo "Running database migrations..."
	go run $(CMD_DIR) migrate

# ============================================================
# Help
# ============================================================
help:
	@echo ""
	@echo "Available Commands:"
	@echo "  make run         - Jalankan aplikasi (dev mode)"
	@echo "  make build       - Build binary ke ./bin/"
	@echo "  make start       - Jalankan hasil build"
	@echo "  make test        - Jalankan semua unit test"
	@echo "  make test-race   - Jalankan test dengan race detector"
	@echo "  make lint        - Jalankan linter (golangci-lint)"
	@echo "  make fmt         - Format semua file Go"
	@echo "  make clean       - Bersihkan cache & hasil build"
	@echo "  make deps        - Install dependencies module Go"
	@echo "  make migrate     - Jalankan migrasi database (opsional)"
	@echo ""
