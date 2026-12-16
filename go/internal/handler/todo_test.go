package handler_test

// ↑本来はpackage handlerだがここでrouterパッケージをインポートしたいが
// routerでhandlerをインポートしているのでパッケージ名を変える

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/takaoka/go-todo/internal/handler"
	"github.com/takaoka/go-todo/internal/model"
	"github.com/takaoka/go-todo/internal/router"
	"github.com/takaoka/go-todo/internal/service"
)

// ---- service のモック ----

// mockService は service.TodoService の偽物
type mockService struct {
	mock.Mock
}

func (m *mockService) List() ([]model.Todo, error) {
	args := m.Called()
	todos, _ := args.Get(0).([]model.Todo) // 型アサーション。nil を Return したときもパニックしないよう「値, ok」の形で受ける
	return todos, args.Error(1)
}

func (m *mockService) Create(title string) (*model.Todo, error) {
	args := m.Called(title)
	todo, _ := args.Get(0).(*model.Todo)
	return todo, args.Error(1)
}

func (m *mockService) Update(id uint, title *string, completed *bool) (*model.Todo, error) {
	args := m.Called(id, title, completed)
	todo, _ := args.Get(0).(*model.Todo)
	return todo, args.Error(1)
}

func (m *mockService) Delete(id uint) error {
	return m.Called(id).Error(0)
}

// ---- テスト ----

func TestGetTodos(t *testing.T) {
	t.Run("200 と一覧を返す", func(t *testing.T) {
		svc := new(mockService)
		want := []model.Todo{
			{ID: 1, Title: "a", Completed: true},
			{ID: 2, Title: "b", Completed: false},
		}
		// ①準備
		svc.On("List").Return(want, nil)
		w := httptest.NewRecorder()
		// Getでリクエスト本文がないのでnil
		req := httptest.NewRequest(http.MethodGet, "/todos", nil)

		setupRouter(svc).ServeHTTP(w, req) // ②実行

		// ③確認
		assert.Equal(t, http.StatusOK, w.Code)
		var got []model.Todo
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		assert.Equal(t, want, got)
		svc.AssertExpectations(t)
	})

	t.Run("0件なら 200 と空配列を返す", func(t *testing.T) {
		svc := new(mockService)
		svc.On("List").Return([]model.Todo{}, nil)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/todos", nil)

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `[]`, w.Body.String())
		svc.AssertExpectations(t)
	})

	t.Run("service がエラーなら 500", func(t *testing.T) {
		svc := new(mockService)
		// serviceがエラーならデータは返さないのでnil
		svc.On("List").Return(nil, errors.New("db down"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/todos", nil)

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, `{"error": "Failed to get todos"}`, w.Body.String())
		svc.AssertExpectations(t)
	})
}

func TestCreateTodo(t *testing.T) {
	t.Run("正常系：201 と作成した Todo を返す", func(t *testing.T) {
		svc := new(mockService)
		svc.On("Create", "牛乳を買う").Return(&model.Todo{ID: 1, Title: "牛乳を買う"}, nil)
		w := httptest.NewRecorder() // レスポンスを記録する入れ物（ブラウザの代わり）
		// strings.NewReader 文字列をリクエスト本文として読めるようにするもの
		req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":"牛乳を買う"}`))
		req.Header.Set("Content-Type", "application/json")

		setupRouter(svc).ServeHTTP(w, req) // サーバーを起動せずに、リクエストを1件だけ処理させる

		assert.Equal(t, http.StatusCreated, w.Code)
		// JSONEq(t, 期待するJSON文字列, 実際のJSON文字列) 文字列の比較
		assert.JSONEq(t, `{"id":1,"title":"牛乳を買う","completed":false}`, w.Body.String())
		svc.AssertExpectations(t)
	})

	t.Run("title が空なら 400 で、service は呼ばれない", func(t *testing.T) {
		svc := new(mockService)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":""}`))

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		svc.AssertNotCalled(t, "Create", mock.Anything) // バリデーションで止まっていること
	})

	t.Run("service がエラーなら 500", func(t *testing.T) {
		svc := new(mockService)
		svc.On("Create", "x").Return(nil, errors.New("db down")) // DB が落ちた状況を再現
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/todos", strings.NewReader(`{"title":"x"}`))

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, `{"error":"Failed to create todo"}`, w.Body.String()) // 内部のエラー内容が外に漏れていないこと
		svc.AssertExpectations(t)
	})
}

// テーブル駆動テスト：ケースをスライスに並べて、ループで回す
func TestUpdateTodo(t *testing.T) {
	title := "new"

	tests := []struct {
		name     string               // テスト名（t.Run に渡す）
		path     string               // リクエスト先のパス
		body     string               // 送るリクエスト本文（JSON）
		setup    func(m *mockService) // モックの設定（ケースごとに変える）
		wantCode int                  // 期待するステータスコード
		wantBody string               // 期待するレスポンス本文（JSON）。空なら確認しない
	}{
		{
			name: "title だけ更新して 200",
			path: "/todos/1",
			body: `{"title":"new"}`,
			setup: func(m *mockService) {
				// completed は未送信なので nil。ただし「*bool 型の nil」と書かないと一致しない
				m.On("Update", uint(1), &title, (*bool)(nil)).Return(&model.Todo{ID: 1, Title: "new"}, nil)
			},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"title":"new","completed":false}`,
		},
		{
			name: "completed だけ送ると 200",
			path: "/todos/1",
			body: `{"completed":true}`,
			setup: func(m *mockService) {
				m.On("Update", uint(1), (*string)(nil), new(true)).Return(&model.Todo{ID: 1, Title: "old", Completed: true}, nil)
			},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"title":"old","completed":true}`,
		},
		{
			name:     "ID が数値でないと 400",
			path:     "/todos/abc",
			body:     `{"title":"new"}`,
			setup:    func(m *mockService) {}, //service呼ばれないので空
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"Invalid ID"}`,
		},
		{
			name:     "title が空文字なら 400",
			path:     "/todos/1",
			body:     `{"title":""}`,
			setup:    func(m *mockService) {},
			wantCode: http.StatusBadRequest,
			// バリデーションのエラー文言なのでwantBody不要
		},
		{
			name:     "JSON が不正なら 400",
			path:     "/todos/1",
			body:     `{"title":`,
			setup:    func(m *mockService) {},
			wantCode: http.StatusBadRequest,
		},
		{
			name: "見つからないと 404",
			path: "/todos/99",
			body: `{"completed":true}`,
			setup: func(m *mockService) {
				m.On("Update", uint(99), mock.Anything, mock.Anything).Return(nil, service.ErrNotFound)
			},
			wantCode: http.StatusNotFound,
			wantBody: `{"error":"Todo not found"}`,
		},
		{
			name: "service がエラーなら 500",
			path: "/todos/1",
			body: `{"title":"new"}`,
			setup: func(m *mockService) {
				m.On("Update", uint(1), &title, (*bool)(nil)).Return(nil, errors.New("db down"))
			},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"Failed to update todo"}`,
		},
	}

	for _, tt := range tests { // _ はインデックスを捨てる
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setup(svc)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPut, tt.path, strings.NewReader(tt.body))

			setupRouter(svc).ServeHTTP(w, req)

			assert.Equal(t, tt.wantCode, w.Code)
			if tt.wantBody != "" {
				assert.JSONEq(t, tt.wantBody, w.Body.String())
			}
			svc.AssertExpectations(t)
		})
	}
}

func TestDeleteTodo(t *testing.T) {
	t.Run("204 で本文なしを返す", func(t *testing.T) {
		svc := new(mockService)
		svc.On("Delete", uint(1)).Return(nil)
		w := httptest.NewRecorder()
		// 送る本文がないのでnil
		req := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Empty(t, w.Body.String()) // 本文空
		svc.AssertExpectations(t)
	})

	t.Run("ID が数値でないと 400 で service は呼ばれない", func(t *testing.T) {
		svc := new(mockService)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/todos/abc", nil)

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.JSONEq(t, `{"error":"Invalid ID"}`, w.Body.String())
		svc.AssertNotCalled(t, "Delete", mock.Anything)
	})

	t.Run("見つからないと 404", func(t *testing.T) {
		svc := new(mockService)
		svc.On("Delete", uint(99)).Return(service.ErrNotFound)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/todos/99", nil)

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.JSONEq(t, `{"error":"Todo not found"}`, w.Body.String())
		svc.AssertExpectations(t)
	})

	t.Run("service がエラーなら 500", func(t *testing.T) {
		svc := new(mockService)
		svc.On("Delete", uint(1)).Return(errors.New("db down"))
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)

		setupRouter(svc).ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.JSONEq(t, `{"error":"Failed to delete todo"}`, w.Body.String())
		svc.AssertExpectations(t)
	})
}

func setupRouter(svc *mockService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return router.New(handler.NewTodoHandler(svc)) // 本物のルーティング（router.go）をそのまま使う
}
