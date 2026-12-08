# 開発用：コンテナ内で next dev する
FROM node:24

WORKDIR /app

# 依存だけ先にインストール（package*.json が変わらない限りキャッシュが効く）
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

EXPOSE 3000

# -H 0.0.0.0：コンテナの外（ホストのブラウザ）からアクセスできるようにする
CMD ["npm", "run", "dev", "--", "-H", "0.0.0.0"]
