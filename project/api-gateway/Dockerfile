
FROM golang:1.27.1-alpine AS builder

WORKDIR /app

COPY api-gateway/go.mod api-gateway/go.sum ./
COPY auth/ /auth/

RUN go mod download

COPY api-gateway/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /api-gateway .

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /api-gateway ./api-gateway

EXPOSE 8080

CMD ["./api-gateway"]
