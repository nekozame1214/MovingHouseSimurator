FROM golang:1.25-alpine

WORKDIR /app

COPY . .

EXPOSE 8080

# 開発用: go.sum はここで解決する（コンテナ起動時に依存を解決してから実行する）
CMD ["sh", "-c", "go mod tidy && go run ."]
