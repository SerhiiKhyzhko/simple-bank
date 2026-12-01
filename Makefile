-include app.env
ifeq ($(OS),Windows_NT)
    SHELL := cmd.exe
endif

postgres:
	docker run --name postgres18 --network bank-network -p 5432:5432 -e POSTGRES_USER=$(POSTGRES_USER) -e POSTGRES_PASSWORD=$(POSTGRES_PASSWORD) -d postgres:18.4-alpine3.24
createdb:
	docker exec -it postgres18 createdb --username=$(POSTGRES_USER) --owner=$(POSTGRES_USER) simple_bank
dropdb:
	docker exec -it postgres18 dropdb --username=$(POSTGRES_USER) ${POSTGRES_DB}
migrateup:
	migrate -path db/migration -database "$(DB_URL)" -verbose up
migrateup1:
	migrate -path db/migration -database "$(DB_URL)" -verbose up 1
migratedown:
	migrate -path db/migration -database "$(DB_URL)" -verbose down
migratedown1:
	migrate -path db/migration -database "$(DB_URL)" -verbose down 1
migrateforce:	
	migrate -path db/migration -database "$(DB_URL)" -verbose force $(v)
sqlc_win:
	docker run --rm -v "$(CURDIR):/src" -w /src sqlc/sqlc generate
sqlc_mac:
	sqlc generate
test:
	go test -v -cover ./...
server:
	go run main.go
mock: 
	mockgen -package mockdb -destination db/mock/store.go github.com/SerhiiKhyzhko/simplebank/db/sqlc Store
server:
	go run main.go
mock: 
	mockgen -package mockdb -destination db/mock/store.go github.com/SerhiiKhyzhko/simplebank/db/sqlc Store

.PHONY: postgres createdb dropdb migrateup migratedown migrateup1 migratedown1 migrateforce sqlc_win sqlc_mac test server mock