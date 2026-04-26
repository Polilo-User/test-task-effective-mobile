FROM golang:1.25-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
RUN go install github.com/swaggo/swag/cmd/swag@latest


COPY ./cmd ./cmd
COPY ./internal ./internal
COPY ./migrations ./migrations
COPY .env ./.env

RUN swag init -g cmd/main.go --parseInternal
RUN go build -o server ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=0 /app/server ./
COPY --from=0 /app/migrations ./migrations
COPY --from=0 /app/.env ./.env

EXPOSE 8080

CMD ["./server"]