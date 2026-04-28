FROM golang:1.25-bookworm AS builder

RUN apt-get update && apt-get install -y gcc nodejs npm && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

RUN npx tailwindcss -i ./input.css -o ./static/output.css --minify
RUN go tool templ generate
RUN CGO_ENABLED=1 GOOS=linux go build -o /app/bin/finances .

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/bin/finances /app/finances
COPY --from=builder /app/static /app/static

RUN mkdir -p /app/data

EXPOSE 7070

CMD ["/app/finances"]
