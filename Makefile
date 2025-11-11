SHELL := /usr/bin/env bash

.PHONY: run build tidy

run:
	APP_ENV=development PORT=8080 JWT_SECRET=devsecret go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

tidy:
	go mod tidy


