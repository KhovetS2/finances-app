.PHONY: tailwind templ build run dev

tailwind:
	npx tailwindcss -i ./input.css -o ./static/output.css

tailwind-watch:
	npx tailwindcss -i ./input.css -o ./static/output.css --watch

templ:
	go tool templ generate

templ-watch:
	go tool templ generate --watch 

build: tailwind templ
	CGO_ENABLED=1 go build -o bin/app .

run: build
	./bin/app

dev: tailwind 	
	go tool templ generate -watch  -cmd="go run ."

# --- Comandos Docker ---
DOCKER_IMAGE_NAME=finances-app
DOCKER_TAG=latest
TAR_FILE_NAME=$(DOCKER_IMAGE_NAME).tar.gz

docker-build:
	docker build -t $(DOCKER_IMAGE_NAME):$(DOCKER_TAG) .

docker-save: docker-build
	docker save $(DOCKER_IMAGE_NAME):$(DOCKER_TAG) | gzip > $(TAR_FILE_NAME)
	@echo "✅ Imagem salva com sucesso em $(TAR_FILE_NAME)"

docker-load:
	docker load -i $(TAR_FILE_NAME)
	@echo "📥 Imagem carregada do arquivo $(TAR_FILE_NAME)"

docker-run:
	docker run -d --name $(DOCKER_IMAGE_NAME)-container -p 7070:7070 $(DOCKER_IMAGE_NAME):$(DOCKER_TAG)
	@echo "🚀 Aplicação rodando em http://localhost:7070"

docker-stop:
	docker stop $(DOCKER_IMAGE_NAME)-container || true
	docker rm $(DOCKER_IMAGE_NAME)-container || true
