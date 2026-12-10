package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/takaoka/go-todo/internal/handler"
)

// New はミドルウェア（CORS）とルーティングを設定した Gin のエンジンを返す
func New(h *handler.TodoHandler) *gin.Engine {
	r := gin.Default() // ログ出力とパニック時の復旧ミドルウェアが最初から付いたエンジンを作る

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000", // Next.js
			"http://localhost:8081", // Swagger UI（Try it out でブラウザから API を叩くため）
		},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	r.GET("/todos", h.GetTodos)
	r.POST("/todos", h.CreateTodo)
	r.PUT("/todos/:id", h.UpdateTodo)
	r.DELETE("/todos/:id", h.DeleteTodo)

	return r
}
