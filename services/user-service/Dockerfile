FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/user-service/ ./services/user-service/

WORKDIR /app/services/user-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/user-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/user-service .

EXPOSE 8081

CMD ["./user-service"]


