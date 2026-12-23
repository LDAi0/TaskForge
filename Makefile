generate:
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.7.2 --config api/oapi-codegen.yaml api/openapi.yaml

migrate-up:
	set -a && . ./.env && set +a && migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	set -a && . ./.env && set +a && migrate -path migrations -database "$$DATABASE_URL" down

migrate-force:
	migrate -path migrations -database "$(DATABASE_URL)" force 1

run-api:
	set -a && . ./.env && set +a && go run ./cmd/api/main.go
run-worker: 
	set -a && . ./.env && set +a && go run ./cmd/worker/main.go

