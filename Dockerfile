FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o mockserver ./cmd/mockserver

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/mockserver .
EXPOSE 3000
CMD ["./mockserver"]
