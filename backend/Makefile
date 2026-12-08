DB_URL ?= postgres://dokon:dokon@localhost:5441/dokon?sslmode=disable

.PHONY: web run sqlc test migrate-up migrate-down migration cert

run:
	go run .

# Regenerate internal/db from internal/database/queries (no local install needed)
sqlc:
	docker run --rm -v "$(CURDIR)":/src -w /src sqlc/sqlc:1.30.0 generate

test:
	go test ./...

# The server migrates on start; these are for manual control.
migrate-up:
	docker run --rm --network host -v "$(CURDIR)/internal/database/migrations":/migrations migrate/migrate -path=/migrations -database "$(DB_URL)" up

migrate-down:
	docker run --rm --network host -v "$(CURDIR)/internal/database/migrations":/migrations migrate/migrate -path=/migrations -database "$(DB_URL)" down 1

# make migration name=add_something
migration:
	docker run --rm -v "$(CURDIR)/internal/database/migrations":/migrations migrate/migrate create -ext sql -dir /migrations -seq -digits 6 $(name)

# Self-signed certificate for the shop network: make cert IP=192.168.1.10
# Then set TLS_CERT_FILE=certs/shop.crt TLS_KEY_FILE=certs/shop.key in .env and open https://<IP>:9098
cert:
	mkdir -p certs
	openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -keyout certs/shop.key -out certs/shop.crt \
		-subj "/CN=dokon" -addext "subjectAltName=IP:$(IP),DNS:localhost"

# Build the frontend and embed it into the Go binary (served when STATIC_DIR is empty)
web:
	cd ../frontend && pnpm install --frozen-lockfile && pnpm build
	find web/dist -mindepth 1 ! -name .gitkeep -exec rm -rf {} +
	cp -R ../frontend/dist/. web/dist/
