.PHONY: pull-front front db run test

# 1. Optional: Pull latest remote frontend changes
pull-front:
	cd ../Social-media-front && git pull origin front

# 2. Build local Vite frontend and copy to src/static
front:
	cd ../Social-media-front && npm install && npm run build
	mkdir -p src/static
	rm -rf src/static/*
	cp -r ../Social-media-front/dist/* src/static/

# 3. Start PostgreSQL via Docker
db:
	docker compose up -d

# 4. Run unit tests
test:
	cd src && go test -v ./...

# 5. Full local deploy: build local frontend + start DB + run Go server
run: front db
	cd src && go run .
