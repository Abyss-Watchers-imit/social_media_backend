.PHONY: front db run test

# 1. Pull latest frontend, build Vite, and copy to src/static
front:
	cd ../Social-media-front && git pull origin front
	cd ../Social-media-front/sif-front && npm install && npm run build
	mkdir -p src/static
	rm -rf src/static/*
	cp -r ../Social-media-front/sif-front/dist/* src/static/

# 2. Start PostgreSQL via Docker
db:
	docker compose up -d

# 3. Run unit tests
test:
	cd src && go test -v ./...

# 4. Full local deploy: build frontend + start DB + run Go server
run: front db
	cd src && go run .
