# go-todo

学習用の Todo アプリです。
Zenn の教材 [こちら](https://zenn.dev/yumemi9808/books/26afc6094275a2) に沿って実装しています。

## 技術構成

| 役割 | 技術 |
|---|---|
| バックエンド | Go / Gin |
| フロントエンド | Next.js |
| データベース | SQLite -> PostgreSQL（Docker） |

## ディレクトリ構成

```
go-todo/
├── .github/      # GitHub Actions の設定（workflows/ci.yml）
├── compose.yaml  # Docker Compose（db / api / web / swagger-ui）
├── docs/         # API仕様書（openapi.yaml）
├── go/           # バックエンド（Gin）
└── next/         # フロントエンド（Next.js）
```

## 起動方法

```bash
cp .env.example .env           # 初回のみ。必要に応じて値を変更
docker compose up -d --build   # DB・バックエンド・フロントをまとめて起動
```

| サービス | URL |
|---|---|
| フロントエンド（Next.js） | http://localhost:3000 |
| バックエンド（Gin） | http://localhost:8080 |
| DB（PostgreSQL） | localhost:5432（接続情報は `.env`） |
| API仕様書（Swagger UI） | http://localhost:8081 |

- Next.js：ファイルを保存すると自動で反映されます
- Gin：Go のファイルを修正したら、**必ず `docker compose restart api` を実行**して反映します
  - `go run` は起動時に 1 回だけコンパイルするため、保存しただけでは反映されません
  - ロードマップ 6 で air（ホットリロード）を導入するまでの運用です
- ログ確認：`docker compose logs -f api`
- 停止：`docker compose down`（DBのデータも消す場合は `docker compose down -v`）

## Go の依存注入（wire）

`go/cmd/api/wire.go` に組み立てる部品（プロバイダ）を列挙し、`wire_gen.go` を自動生成しています。
プロバイダ（`NewXxx` 関数）を追加・変更したら、再生成してください（`wire_gen.go` は手で編集しない）。

```bash
cd go && go tool wire ./cmd/api
```

## フロントの Lint・フォーマット（ESLint / Prettier）

`next/` で実行します（ホスト側で実行する場合は、先に `npm install` が必要）。

```bash
cd next
npm run lint            # ESLint：問題のある書き方を検知
npm run lint -- --fix   # ESLint：自動で直せるものを修正
npm run format:check    # Prettier：整形が必要なファイルを一覧表示（変更はしない）
npm run format          # Prettier：全ファイルを整形
npx tsc --noEmit        # 型チェック（ESLint では型エラーは検知されない）
```

- Prettier の設定は `next/.prettierrc`、整形の対象外は `next/.prettierignore`（自動生成の `types/openapi.d.ts` など）
- ESLint と Prettier のルールがぶつからないよう、`eslint-config-prettier` で ESLint 側の見た目のルールを無効にしています
- VSCode で保存時に自動整形する場合：拡張機能「Prettier」を入れて `"editor.formatOnSave": true` を設定

## テスト

### Go（handler / service / repository）

```bash
cd go
go test ./...           # 全テストを実行
go test -v ./...        # テストごとの結果も表示
```

- repository のテストは testcontainers でテスト用の PostgreSQL を起動するため、Docker が動いている必要があります

### Next.js：ユニットテスト（Vitest ＋ Testing Library）

`next/` で実行します。API 通信は `fetch` をモックに差し替えるので、コンテナの起動は不要です。

```bash
cd next
npm test                # 1回実行して終了
npm run test:watch      # ファイルの変更を監視して自動で再実行
```

- テストファイルは対象の隣に置いています（`lib/api.test.ts`、`components/*.test.tsx`）
- 設定は `next/vitest.config.mts`・`next/vitest.setup.ts`

### Next.js：E2E テスト（Playwright）

本物のブラウザ（Chromium）で画面を操作し、API・DB まで通して確認します。**先にコンテナを起動しておく必要があります。**

```bash
docker compose up -d                          # リポジトリ直下で：db / api / web を起動
cd next
npx playwright install --with-deps chromium   # 初回のみ：ブラウザと必要なライブラリをインストール
npm run test:e2e                              # E2E テストを実行
npx playwright test --ui                      # ブラウザの動きを見ながら実行・デバッグ
npx playwright show-report                    # 前回の結果を HTML レポートで表示
```

- テストファイルは `next/e2e/`、設定は `next/playwright.config.ts`
- テストで作った Todo（タイトルが `E2E-` で始まるもの）は、全テスト終了後に `e2e/global-teardown.ts` が API 経由で削除します（手で作った Todo は残ります）

## CI（GitHub Actions）

設定は [.github/workflows/ci.yml](.github/workflows/ci.yml)。次のタイミングで自動実行されます。

- PR の作成時と、PR のブランチへの push 時
- `main` への push 時（PR のマージ後）

| ジョブ | 実行内容 |
|---|---|
| `go` | `go vet ./...`・`go test ./...`（repository のテストはランナー上の Docker で PostgreSQL を起動） |
| `next` | `npm ci`・`npm run lint`・`npm test` |

- E2E テスト（Playwright）は全コンテナの起動が必要なため、CI では実行しません（手元で実行）

### 結果の確認方法

- PR 画面の下部（Checks 欄）に各ジョブの結果が出ます（✅ 成功 / ❌ 失敗）
- 詳細はリポジトリの **Actions** タブ → 対象の実行 → ジョブ名 → 失敗したステップを開くとログが見られます
- 失敗したら、同じコマンドを手元で実行して再現させてから修正してください（上の「テスト」「フロントの Lint・フォーマット」を参照）
- 修正をブランチに push すると自動で再実行されます。コードを変えずにやり直す場合は、Actions の実行画面の「Re-run jobs」を使います

## コンテナの操作

### 状態・ログの確認

```bash
docker compose ps              # 起動中のコンテナと状態（db は healthy になっていればOK）
docker compose logs -f api     # ログを流し続ける（Ctrl+C で終了）。api / web / db を指定
```

### コンテナに入る

```bash
docker compose exec api bash   # バックエンド（Gin）
docker compose exec web bash   # フロントエンド（Next.js）
docker compose exec db bash    # DB（PostgreSQL）
```

`exit` でコンテナから抜けます。

## データの確認

### psql（PostgreSQL の対話ツール）で確認

```bash
docker compose exec db psql -U todo -d todo   # -U ユーザー名 / -d DB名（.env の値に合わせる）
```

psql の中で使うコマンド：

| コマンド | 内容 |
|---|---|
| `\dt` | テーブル一覧 |
| `\d todos` | `todos` テーブルの構造（カラム・型） |
| `SELECT * FROM todos ORDER BY id;` | データ一覧（SQL は末尾に `;` が必要） |
| `\q` | 終了 |

コンテナに入らずに 1 回だけ SQL を実行する場合：

```bash
docker compose exec db psql -U todo -d todo -c 'SELECT * FROM todos ORDER BY id;'
```

### GUI ツールで確認

TablePlus・DBeaver などから、次の情報で接続できます。

| 項目 | 値 |
|---|---|
| Host | `localhost` |
| Port | `5432` |
| User / Password / Database | `.env` の `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` |

### API で確認

API仕様は [docs/openapi.yaml](docs/openapi.yaml) に記載しています。
Swagger UI（http://localhost:8081）で仕様の確認と「Try it out」による実行ができます（yaml を編集したらブラウザを再読み込み）。

仕様から TypeScript の型を生成する場合（`next/types/openapi.d.ts` に出力）：

```bash
cd next && npm run gen:api
```

```bash
curl http://localhost:8080/todos                                   # 一覧
curl -X POST http://localhost:8080/todos \
  -H 'Content-Type: application/json' -d '{"title":"test"}'        # 追加
```
