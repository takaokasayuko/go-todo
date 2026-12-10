package repository

import (
	"errors"

	"github.com/takaoka/go-todo/internal/model"
	"gorm.io/gorm"
)

// ErrNotFound は対象のデータが見つからないときに返すエラー。
// GORM の gorm.ErrRecordNotFound を付け替えたもので、上の層（service）は errors.Is でこれと比べて判定する
var ErrNotFound = errors.New("record not found")

// TodoRepository は Todo のDBアクセスをまとめたインターフェース
type TodoRepository interface {
	Create(todo *model.Todo) error
	FindAll() ([]model.Todo, error)
	FindByID(id uint) (*model.Todo, error) // 更新・削除の前の存在確認に使う
	Update(todo *model.Todo) error
	Delete(todo *model.Todo) error
}

// todoRepository は TodoRepository の GORM を使った実装
type todoRepository struct {
	db *gorm.DB // グローバル変数ではなく、フィールドで持つ
}

// NewTodoRepository は DB接続を受け取って TodoRepository を作る
func NewTodoRepository(db *gorm.DB) TodoRepository {
	return &todoRepository{db: db}
}

// Create は Todo を新規作成する。作成後、採番された ID が todo に書き戻される
func (r *todoRepository) Create(todo *model.Todo) error {
	return r.db.Create(todo).Error
}

// FindAll は Todo を全件取得する
func (r *todoRepository) FindAll() ([]model.Todo, error) {
	var todos []model.Todo

	// 更新するたびに並び順が適当になるのでOrderで固定化
	if err := r.db.Order("id").Find(&todos).Error; err != nil {
		return nil, err // 失敗したらデータは返さず、エラーだけ返す
	}
	return todos, nil
}

// FindByID は ID で Todo を1件取得する。見つからないときは ErrNotFound を返す
func (r *todoRepository) FindByID(id uint) (*model.Todo, error) {
	var todo model.Todo
	err := r.db.First(&todo, id).Error

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, ErrNotFound
	case err != nil:
		return nil, err
	}
	return &todo, nil
}

// Update は Todo の全項目を保存する
func (r *todoRepository) Update(todo *model.Todo) error {
	return r.db.Save(todo).Error
	// ①Updateの書き方
	// return r.db.Model(todo).Updates(map[string]any{
	// 	"title":     todo.Title,
	// 	"completed": todo.Completed,
	// }).Error

	// ②Update構造体のまま渡す場合
	// return r.db.Model(todo).Select("title", "completed").Updates(todo).Error
}

// Delete は Todo を削除する
func (r *todoRepository) Delete(todo *model.Todo) error {
	return r.db.Delete(todo).Error
}
