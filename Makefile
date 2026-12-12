
COVERAGE_THRESHOLD=80

COVERAGE_EXCLUDE = main\.go|api\.go|redis_client_mock\.go|test|docs|_func_demo|config|internal/app/service/mocks/|internal/app/service/services_mocks/|pkg/logger/|pkg/utils/utils_log/|pkg/utils/utils_redis/

.PHONY: run swag test swag-run

run:
	go run ./command/api/main.go

swag:
	swag init -g ./command/api/main.go -o ./docs

test:
	go test ./... -coverprofile=coverage.tmp -covermode=atomic -coverpkg=./... -p 1
	go run ./scripts/coverage $(COVERAGE_THRESHOLD) coverage.tmp coverage.out coverage.html "$(COVERAGE_EXCLUDE)"

docker-build:
	docker build -t ebvn_test:dev .

swag-run: swag run

dk-up:
	docker compose up -d redis
	docker compose up -d postgres

dk-down:
	docker compose down redis
	docker compose down postgres

generate-rsa-keys:
	openssl genpkey -algorithm RSA -out private.pem -pkeyopt rsa_keygen_bits:2048
	openssl pkey -in private.pem -pubout -out public.pem
