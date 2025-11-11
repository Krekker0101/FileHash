FROM golang:1.22-alpine AS builder
WORKDIR /app
RUN apk add --no-cache build-base
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
USER app
COPY --from=builder /app/server /app/server
COPY migrations /app/migrations
ENV APP_ENV=production PORT=8080 UPLOADS_DIR=/app/uploads DB_PATH=/app/data/app.db
EXPOSE 8080
ENTRYPOINT ["/app/server"]


