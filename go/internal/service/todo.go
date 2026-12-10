package service

import (
	"fmt"

	"github.com/takaoka/go-todo/internal/model"
	"github.com/takaoka/go-todo/internal/repository"
)

// ErrNotFound は Todo が見つからないときのエラー
// repository.ErrNotFound と同じ値なので、service では付け替えずにそのまま返せる
var ErrNotFound = repository.ErrNotFound

// TodoService は Todo の業務ロジックをまとめたインターフェース。handler はこれだけを知っていればよい
type TodoService interface {
	List() ([]model.Todo, error)
	Create(title string) (*model.Todo, error)
	Update(id uint, title *string, completed *bool) (*model.Todo, error)
	Delete(id uint) error
}

// todoService は TodoService の実装。DBアクセスは repository に任せる
type todoService struct {
	repo repository.TodoRepository
}

// NewTodoService は repository を受け取って TodoService を作る
func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

// List は Todo を全件取得する
func (s *todoService) List() ([]model.Todo, error) {
	return s.repo.FindAll()
}

// Create は title から Todo を作成し、作成した Todo（ID 入り）を返す
func (s *todoService) Create(title string) (*model.Todo, error) {
	todo := model.Todo{Title: title}
	if err := s.repo.Create(&todo); err != nil {
		return nil, err
	}
	return &todo, nil
}

// Update は ID で Todo を取得し、nil でない項目だけ上書きして保存する。
// 見つからないときは ErrNotFound を返す
func (s *todoService) Update(id uint, title *string, completed *bool) (*model.Todo, error) {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("find todo id=%d: %w", id, err)
	}

	if title != nil {
		todo.Title = *title
	}

	if completed != nil {
		todo.Completed = *completed
	}

	if err := s.repo.Update(todo); err != nil {
		return nil, fmt.Errorf("update todo id=%d: %w", id, err)
	}

	return todo, nil
}

// Delete は ID で Todo を取得して削除する。見つからないときは ErrNotFound を返す
func (s *todoService) Delete(id uint) error {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	return s.repo.Delete(todo)
}
