# 開発用：コンテナ内で go run する
FROM golang:1.27

WORKDIR /app

# 依存だけ先にダウンロード（go.mod / go.sum が変わらない限りキャッシュが効く）
COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080

CMD ["go", "run", "./cmd/api"]
