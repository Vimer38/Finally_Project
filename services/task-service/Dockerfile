FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY services/task-service/ ./services/task-service/

WORKDIR /app/services/task-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/task-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/task-service .

EXPOSE 8082

CMD ["./task-service"]

