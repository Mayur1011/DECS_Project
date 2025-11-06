.PHONY: build clean

cores = 6,7

build:
	@echo "--- Starting services with Docker Compose ---"
	docker compose up -d
	
	@echo "--- Tidying Go modules ---"
	go mod tidy
	
	@echo "--- Running Go application ---"
	taskset -c ${cores} go run .

clean:
	@echo "--- Stopping and removing Docker Compose services ---"
	docker compose down
