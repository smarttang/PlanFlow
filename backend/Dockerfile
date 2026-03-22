FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o planflow .

FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates wget

COPY --from=builder /app/planflow .

EXPOSE 8080

CMD ["./planflow"]
