# CLAUDE.md

## このプロジェクトについて
- 学習目的で、フリーサイトの教材に沿って **Gin（Go）＋ Next.js** のTodoアプリを実装する
- 教材通りに実装したあと、**実務に近い構成へ段階的に変更していく**（下のロードマップ参照）

## Git運用
- 1テーマ＝1ブランチ＝1PR。`main` には直接コミットしない
- ブランチ名：`roadmap/<ロードマップ番号>-<内容>`
  - 接頭語は `roadmap/` で統一。内容は英語の小文字、単語はハイフンでつなぐ
  - 1つの番号を複数ブランチに分ける場合も、番号は同じにする
  - 例：`roadmap/0-docker-postgres`、`roadmap/3-go-layered`、`roadmap/3-next-components`

## ロードマップ
完了したら `[ ]` → `[x]` にする。各見出しの横はブランチ名の例。

### 0. 環境・Git整理（`roadmap/0-docker-postgres`）
- [x] SQLite → PostgreSQL に移行
- [x] Docker Compose で db / api / web をまとめて起動
- [x] DB接続情報を `.env` に分離（`.env.example` をコミット、`.env` は ignore）
- [x] `DATABASE_URL` 未設定時は起動を止める
- [x] `next/` をサブモジュール扱いから通常のディレクトリ管理に変更

### 1. エラー処理・バリデーション（Go）（`roadmap/1-error-handling`）
- [x] `db.Create` / `Find` / `Save` / `AutoMigrate` の `error` を確認してレスポンスに反映
- [x] `binding:"required"` で `title` の必須チェック
- [x] 更新用のリクエスト構造体を分ける（未送信項目がゼロ値で上書きされる問題の対策）

### 2. API仕様書（OpenAPI）（`roadmap/2-openapi`）
スキーマファースト（先に仕様を書く）で進める。1で決めたエラーの返し方も記載する。
- [ ] `docs/openapi.yaml` に全エンドポイント（GET / POST / PUT / DELETE）とエラーレスポンスを記載
- [ ] compose に Swagger UI のサービスを追加し、ブラウザで仕様の確認・実行ができるようにする
- [ ] `openapi-typescript` で TS の型を生成できることを確認（実際に使うのは 3 の Next.js 分割）

### 3. ファイル構成の分割
**Go**（`roadmap/3-go-layered`）
- [ ] `cmd/api/main.go`（起動・組み立てのみ）と `internal/` 配下に分割
  - `config/`（環境変数）、`model/`、`handler/`（≒ Controller）、`repository/`（DBアクセス）、必要なら `service/`
- [ ] グローバル変数 `db` をやめ、構造体に依存を渡す（DI。まずは `main.go` で手書きで組み立てる）
- [ ] Repository をインターフェースにしてテストで差し替え可能にする

**Go：wire 導入**（`roadmap/3-go-wire`）
- [ ] 手書きのDIを wire（`github.com/google/wire` v0.7.0、現場と同じ）に置き換える
- [ ] `wire.go`（インジェクタ）を書き、`go tool wire` で `wire_gen.go` を生成する

**Next.js**（`roadmap/3-next-components`）
- [ ] `types/todo.ts`：`Todo` 型（`openapi.yaml` から生成した型を使う）
- [ ] `lib/api.ts`：fetch 処理（API呼び出し）を `page.tsx` から切り出し
- [ ] `components/`：`TodoForm`（入力欄）、`TodoList`、`TodoItem`（1行分）に分割
- [ ] `hooks/useTodos.ts`：一覧の取得・追加・更新・削除の状態管理をまとめる
- [ ] `page.tsx` は組み立てだけにする

### 4. マイグレーション・シーダー（`roadmap/4-db-migration`）
ツールは **goose** を使う。既存の `todos` テーブルをマイグレーションで作り直す。
- [ ] `go/db/migrations/` に `todos` テーブルの作成SQL（`created_at` / `updated_at` を追加）
- [ ] `go/db/seeds/` に開発用の初期データ（`-no-versioning` で実行）
- [ ] compose に `migrate` サービスを追加し、`api` より先に自動実行
- [ ] `main.go` の `AutoMigrate` を削除
- [ ] `Todo` 構造体に `CreatedAt` / `UpdatedAt` を追加

### 5. テスト
**Go**（`roadmap/5-go-test`）
- [ ] handler のテスト（`net/http/httptest` ＋ モックRepository）
- [ ] repository のテスト（テスト用PostgreSQL または testcontainers。テーブルは goose で作成）

**Next.js**（`roadmap/5-next-test`）
- [ ] Vitest ＋ Testing Library の導入
- [ ] `lib/api.ts`・コンポーネントのテスト
- [ ] （余裕があれば）Playwright で E2E テスト

### 6. CI（GitHub Actions）（`roadmap/6-github-actions`）
- [ ] push / PR で `go vet`・`go test`・`npm run lint`・`npm test` を自動実行

### 7. 細かい改善（`roadmap/7-<内容>`、項目ごとに分けてよい）
- [ ] フロントの API URL を `NEXT_PUBLIC_API_URL` に移す
- [ ] CORS の許可オリジンを環境変数に移す
- [ ] fetch のエラー処理（`res.ok` の確認・画面への表示）
- [ ] golangci-lint の導入
- [ ] air で Go のホットリロード
- [ ] API パスに `/api/v1` を付ける（`openapi.yaml` も合わせて更新）

## Claudeの役割

### やること
- 概念・コードの解説
- エラーや詰まったときの原因調査とヒント

### やらないこと
- 頼まれていないのにファイルを編集しない


## 私のスキル
| 技術 | 経験 |
|---|---|
| Laravel | 実務 1年弱 |
| TypeScript | 1年弱 |
| Nuxt.js | 半年 |
| Next.js | 3か月 |
| Go / Gin | **初心者（学習中）** |

## 説明のルール

### 共通
- 簡潔に。**結論 → 理由 → 例** の順で書く
- 知っている技術（Laravel / TypeScript / Next.js / Nuxt）に例えられるときは例える
  - 例：Ginのルーティング ≒ Laravelの `routes/api.php`
- 例えるときは「似ている点」と「違う点」の両方を書く

### Go関連（最重要）
- **Go特有の概念・文法・用語を使うときは、必ずその場で説明を添える。説明なしで使わない**
  - 対象の例：ポインタ（`*` / `&`）、構造体、レシーバ・メソッド、インターフェース、`if err != nil` によるエラー処理、`:=` と `var`、スライス、マップ、`defer`、パッケージ / モジュール（`go.mod`）、大文字・小文字による公開範囲、構造体タグ（`` `json:"title"` ``）、ゼロ値、`gin.Context` など
- 説明の中で別の未説明用語が出てきたら、それも説明する（**知らない言葉を残さない**）
- 初めて出る用語は「用語（ざっくりした意味）」の形で書く
- PHP / TypeScript と対比できるものは対比する
  - 例：Goの `error` を戻り値で返す方式 ⇔ PHPの `try/catch`
- コード例には、Go特有の書き方の行にコメントを付ける
- Gin特有のものはその旨も記載する

### エラー・詰まったとき
1. エラーメッセージの意味を日本語で説明
2. 原因の候補と、それを確かめる方法を示す（確認は私がやる）
