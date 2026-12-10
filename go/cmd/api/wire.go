//go:build wireinject

// ↑ ビルドタグ（ビルドに含めるファイルの条件）。通常のビルドでは無視され、wire が読むときだけ使われる
//   この行の直後には空行が必要

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/takaoka/go-todo/internal/config"
	"github.com/takaoka/go-todo/internal/database"
	"github.com/takaoka/go-todo/internal/handler"
	"github.com/takaoka/go-todo/internal/repository"
	"github.com/takaoka/go-todo/internal/router"
	"github.com/takaoka/go-todo/internal/service"
)

// initializeRouter は「最終的に *gin.Engine が欲しい」という宣言（= インジェクタ）
// 小文字で始まる関数名なので、main パッケージの中からだけ使える（非公開）
func initializeRouter() (*gin.Engine, error) {
	wire.Build(
		config.Load,
		database.New,
		repository.NewTodoRepository,
		service.NewTodoService,
		handler.NewTodoHandler,
		router.New,
	)
	return nil, nil // ダミー。中身は wire_gen.go で生成されたものが実際に使われる
}
