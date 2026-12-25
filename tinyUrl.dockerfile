FROM golang:1.26.1-alpine AS builder
RUN mkdir /app
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o tinyUrl ./cmd/api
RUN chmod +x /app/tinyUrl

FROM alpine:latest
RUN mkdir /app
COPY --from=builder /app/tinyUrl /app
CMD [ "/app/tinyUrl" ]