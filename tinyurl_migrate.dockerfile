FROM golang:1.26.1-alpine AS builder
RUN mkdir /app
COPY . /app
WORKDIR /app
RUN go install github.com/pressly/goose/v3/cmd/goose@latest