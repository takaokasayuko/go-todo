package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/takaoka/go-todo/internal/service"
)

// TodoHandler は Todo の HTTP リクエストを受けてレスポンスを返す
// ステータスコードを決めるのはこの層だけ
type TodoHandler struct {
	svc service.TodoService
}

// NewTodoHandler は service を受け取って TodoHandler を作る
func NewTodoHandler(svc service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

// createTodoRequest は POST /todos のリクエストボディ
type createTodoRequest struct {
	Title string `json:"title" binding:"required,max=255"`
}

// CreateTodo は POST /todos。Todo を作成して 201 を返す
func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) // バリデーションエラーの内容をそのまま返す
		return
	}

	todo, err := h.svc.Create(req.Title)

	if err != nil {
		log.Printf("CreateTodo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"}) // 「Todoの作成に失敗しました」
		return
	}
	c.JSON(http.StatusCreated, todo)
}

// GetTodos は GET /todos。Todo の一覧を 200 で返す
func (h *TodoHandler) GetTodos(c *gin.Context) {
	todos, err := h.svc.List()

	if err != nil {
		log.Printf("GetTodos: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get todos"}) // 「Todo一覧の取得に失敗しました」
		return
	}
	c.JSON(http.StatusOK, todos)
}

// updateTodoRequest は PUT /todos/:id のリクエストボディ。
// ポインタにすることで「送られていない項目（nil）」と「ゼロ値（"" や false）」を区別する
type updateTodoRequest struct {
	Title     *string `json:"title" binding:"omitempty,min=1,max=255"`
	Completed *bool   `json:"completed"`
}

// UpdateTodo は PUT /todos/:id。送られた項目だけ更新して 200 を返す。見つからなければ 404
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 0) // uint(id) に変換するため0
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"}) // 「IDが不正です」（数値に変換できない）
		return
	}

	var input updateTodoRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) // バリデーションエラーの内容（例：title が未入力）をそのまま返す
		return
	}

	todo, err := h.svc.Update(uint(id), input.Title, input.Completed)

	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"}) // 「Todoが見つかりません」
		return
	case err != nil:
		log.Printf("UpdateTodo: %v", err)                                               // serviceのエラー情報
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo"}) // 「Todoの更新に失敗しました」
		return
	}

	c.JSON(http.StatusOK, todo)
}

// DeleteTodo は DELETE /todos/:id。削除して 204 を返す。見つからなければ 404
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 0)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"}) // 「IDが不正です」（数値に変換できない）
		return
	}

	err = h.svc.Delete(uint(id))
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"}) // 「Todoが見つかりません」
		return
	case err != nil:
		log.Printf("DeleteTodo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete todo"}) // 「Todoの削除に失敗しました」
		return
	}
	c.Status(http.StatusNoContent)
}
