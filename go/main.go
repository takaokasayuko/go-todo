package main

import (
	"errors"
	"log" // ログ出力の標準パッケージ
	"net/http"
	"os" // 環境変数を読むための標準パッケージ
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Todo モデル（テーブルの構造になる）
type Todo struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var db *gorm.DB

// DBを初期化
func initDB() {
	// DSN（接続先の情報をまとめた文字列）は環境変数 DATABASE_URL から読む
	dsn := os.Getenv("DATABASE_URL") // 未設定なら ""（string のゼロ値）が返る
	if dsn == "" {
		// 設定漏れのまま意図しないDBに繋がないよう、起動を止める
		log.Fatal("DATABASE_URL is not set") // 「DATABASE_URL が設定されていません」
	}

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err) // 「DBへの接続に失敗しました: （エラー内容）」
	}

	err = db.AutoMigrate(&Todo{})
	if err != nil {
		log.Fatalf("failed to migrate: %v", err) // 「マイグレーション（テーブル作成）に失敗しました: （エラー内容）」
	}
}

type createTodoRequest struct {
	Title string `json:"title" binding:"required,max=255"`
}

// TODO作成
func createTodo(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) // バリデーションエラーの内容（例：title が未入力）をそのまま返す
		return
	}

	todo := Todo{Title: req.Title}

	if err := db.Create(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"}) // 「Todoの作成に失敗しました」
		return                                                                          // Goでは return しないと次の行に進んでしまう
	}

	c.JSON(http.StatusCreated, todo)
}

// TODO一覧を取得
func getTodos(c *gin.Context) {
	var todos []Todo

	if err := db.Find(&todos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get todos"}) // 「Todo一覧の取得に失敗しました」
		return
	}
	c.JSON(http.StatusOK, todos)
}

type updateTodoRequest struct {
	Title     *string `json:"title" binding:"omitempty,min=1,max=255"`
	Completed *bool   `json:"completed"`
}

// TODO更新
func updateTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"}) // 「IDが不正です」（数値に変換できない）
		return
	}

	var todo Todo

	err = db.First(&todo, id).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"}) // 「Todoが見つかりません」
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get todo"}) // 「Todoの取得に失敗しました」
		return
	}

	var input updateTodoRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) // バリデーションエラーの内容（例：title が未入力）をそのまま返す
		return
	}

	//値を更新
	if input.Title != nil {
		todo.Title = *input.Title // ポインタが指す先の中身の値を取り出す（デリファレンス）
	}
	if input.Completed != nil {
		todo.Completed = *input.Completed
	}

	if err := db.Save(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo"}) // 「Todoの更新に失敗しました」
		return
	}

	c.JSON(http.StatusOK, todo)
}

// TODO削除
func deleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"}) // 「IDが不正です」（数値に変換できない）
		return
	}

	var todo Todo

	err = db.First(&todo, id).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"}) // 「Todoが見つかりません」
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get todo"}) // 「Todoの取得に失敗しました」
		return
	}

	if err := db.Delete(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete todo"}) // 「Todoの削除に失敗しました」
		return
	}

	c.Status(http.StatusNoContent)
}

func main() {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000", // Next.js
			"http://localhost:8081", // Swagger UI（Try it out でブラウザから API を叩くため）
		},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	initDB()
	// 新規追加
	r.POST("/todos", createTodo)

	// 一覧取得
	r.GET("/todos", getTodos)

	// 更新
	r.PUT("/todos/:id", updateTodo)

	// 削除
	r.DELETE("/todos/:id", deleteTodo)

	// サーバー起動
	r.Run(":8080")
}
