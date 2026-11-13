cores = 6,7

run-db:
	@echo "--- Starting the postgres service ---"
	docker compose up -d

	sleep 5

	@echo "--- Running database initialization ---"
	go run ./cmd/database

run-syncer:
	@echo "--- Running replication syncer ---"
	go run ./cmd/replicasync

run-server1:
	@echo "--- Running server1 ---"
	SERVER_PORT=8081 go run ./cmd/server

run-server2:
	@echo "--- Running server2 ---"
	SERVER_PORT=8082 go run ./cmd/server

run-server3:
	@echo "--- Running server3 ---"
	SERVER_PORT=8083 go run ./cmd/server

run-lb:
	@echo "--- Running load balancer ---"
	LOAD_BALANCER_PORT=8080 go run ./cmd/loadbalancer


# run:
# 	@echo "--- Tidying Go modules ---"
# 	go mod tidy

# 	@echo "--- Running Go application ---"
# 	go run .
# 	# taskset -c ${cores} go run .

clean:
	@echo "--- Stopping and removing Docker Compose services ---"
	docker compose down
