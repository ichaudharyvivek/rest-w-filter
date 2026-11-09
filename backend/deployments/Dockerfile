# Builder stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

ARG VERSION=development

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /app/main ./cmd/service

RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w" \
    -o /app/migrate ./cmd/migrate

# Development stage
FROM golang:1.26-alpine AS development

WORKDIR /app

RUN apk add --no-cache ca-certificates git

RUN go install github.com/air-verse/air@v1.67.2

COPY go.mod go.sum ./

RUN go mod download

COPY . .

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]

# Runner stage
FROM gcr.io/distroless/static-debian12:nonroot AS runner

WORKDIR /app

COPY --from=builder /app/main /app/main

COPY --from=builder /app/migrate /app/migrate

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/main"]
