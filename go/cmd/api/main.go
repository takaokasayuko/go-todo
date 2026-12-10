// Command api は Todo アプリの API サーバー。
// 設定の読み込み・DB接続・各層（repository → service → handler → router）の組み立てを行い、:8080 で起動する
package main

import (
	"log"

	"github.com/takaoka/go-todo/internal/config"
	"github.com/takaoka/go-todo/internal/handler"
	"github.com/takaoka/go-todo/internal/model"
	"github.com/takaoka/go-todo/internal/repository"
	"github.com/takaoka/go-todo/internal/router"
	"github.com/takaoka/go-todo/internal/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})

	if err != nil {
		log.Fatalf("failed to connect database: %v", err) // 「DBへの接続に失敗しました: （エラー内容）」
	}

	err = db.AutoMigrate(&model.Todo{})
	if err != nil {
		log.Fatalf("failed to migrate: %v", err) // 「マイグレーション（テーブル作成）に失敗しました: （エラー内容）」
	}

	repo := repository.NewTodoRepository(db)
	svc := service.NewTodoService(repo)
	h := handler.NewTodoHandler(svc)

	r := router.New(h)
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err) // 「サーバーの起動に失敗しました」（ポートが使用中など）
	}
}
