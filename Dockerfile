# 1. 組み立て用環境
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY . .

# go.modの初期化とビルド
RUN go build -o main .

# 2. 本番動作環境
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/main .

CMD ["./main"]