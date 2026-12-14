.PHONY: up down reset run proto api worker dashboard load test test-e2e credits mock-gen mock-clean
GOPATH ?= $(HOME)/go

up: ## Start Postgres and NATS
	docker compose up -d

down: ## Stop Postgres and NATS
	docker compose down

reset: ## Drop the database and run every db/*.sql file again
	docker compose down -v
	docker compose up -d

run: up ## Start everything: API, workers and dashboard (http://localhost:8080). Ctrl+C stops them.
	go build -o bin/ ./cmd/api ./cmd/worker ./cmd/dashboard
	@echo "Waiting for Postgres and NATS..."
	@until docker compose exec -T postgres pg_isready -U fullenrich >/dev/null 2>&1; do sleep 1; done
	@until nc -z localhost 4223 >/dev/null 2>&1; do sleep 1; done
	@echo "Dashboard: http://localhost:8080 (Ctrl+C to stop)"
	@./bin/api 2>&1 | awk '{ print "[api]       " $$0; fflush() }' & \
	./bin/worker 2>&1 | awk '{ print "[worker]    " $$0; fflush() }' & \
	./bin/dashboard 2>&1 | awk '{ print "[dashboard] " $$0; fflush() }' & \
	wait

proto: ## Generate Go code from proto/ (no local protoc needed)
	docker run --rm -v "$(CURDIR):/workspace" -w /workspace bufbuild/buf:1.47.2 generate

api: ## Run the gRPC API on localhost:50051
	go run ./cmd/api

worker: ## Run one worker per provider
	go run ./cmd/worker

dashboard: ## Web page to test the API on http://localhost:8080
	go run ./cmd/dashboard

load: ## Create 100 enrichments and print a summary
	go run ./cmd/load -n 100

test: ## Unit tests
	go test ./...

test-e2e: ## End-to-end tests against the running stack (run `make run` first)
	go test -tags e2e -count=1 ./tests/e2e/...

credits: ## Show the credits left for each provider
	docker compose exec postgres psql -U fullenrich -c "SELECT * FROM provider_credit ORDER BY provider"

#------------------#
#  Generate mocks  #
#------------------#

mock-gen: ## Generate mocks from .mockery.yaml (no local mockery needed)
	docker run --rm \
		-v "$(CURDIR):/workspace" \
		-v "$(GOPATH)/pkg/mod:/go/pkg/mod" \
		-w /workspace \
		vektra/mockery:v3.9.2 --config .mockery.yaml

mock-clean: ## Remove generated mock files
	find . -name mocks -type d -prune -print -exec rm -r {} +