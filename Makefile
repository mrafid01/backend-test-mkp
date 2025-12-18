DB_URL=postgresql://root:secret@localhost:5432/cinema?sslmode=disable

postgres:
	docker run --name postgres17 -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:17-alpine

createdb:
	docker exec -it postgres17 createdb --username=root --owner=root cinema

dropdb:
	docker exec -it postgres17 dropdb cinema

migrateup:
	migrate -path db/migration -database "$(DB_URL)" -verbose up

migrateup1:
	migrate -path db/migration -database "$(DB_URL)" -verbose up 1

migratedown:
	migrate -path db/migration -database "$(DB_URL)" -verbose down

migratedown1:
	migrate -path db/migration -database "$(DB_URL)" -verbose down 1

new_migration:
	migrate create -ext sql -dir db/migration -seq $(name)

dbdocs:
	dbdocs build doc/db.dbml

dbschema:
	dbml2sql doc/db.dbml --postgres -o doc/schema.sql

db_generate_from_database:
	db2dbml postgres "$(DB_URL)" -o doc/schema_from_database.dbml

sqlc:
	sqlc generate

test:
	go test -v -short -cover ./...

start:
	go run main.go


.PHONY: postgres createdb dropdb migrateup migratedown migrateup1 migratedown1 dbdocs dbschema db_generate_from_database sqlc server mock proto evans redis new_migration