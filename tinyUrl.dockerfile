FROM golang:1.26.1-alpine AS builder
RUN mkdir /app
COPY . /app
WORKDIR /app
RUN CGO_ENABLED=0 go build -o tinyUrl ./cmd/api
RUN chmod +x /app/tinyUrl

FROM alpine:latest
RUN mkdir /app
COPY --from=builder /app/tinyUrl /app
CMD [ "/app/tinyUrl" ]