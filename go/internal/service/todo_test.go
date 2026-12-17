package service

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/takaoka/go-todo/internal/model"
	"github.com/takaoka/go-todo/internal/repository"
)

// mockRepo は TodoRepository の偽物
type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) Create(todo *model.Todo) error {
	return m.Called(todo).Error(0)
}

func (m *mockRepo) FindAll() ([]model.Todo, error) {
	args := m.Called()
	todos, _ := args.Get(0).([]model.Todo)
	return todos, args.Error(1)
}

func (m *mockRepo) FindByID(id uint) (*model.Todo, error) {
	args := m.Called(id)

	// Return(nil, ...) のとき、1つで受ける形（todo := ...）だとパニックする
	// 「値, ok」の形で受けると、パニックせずに todo が nil になる（ok は使わないので _ で捨てる）
	todo, _ := args.Get(0).(*model.Todo)
	return todo, args.Error(1) // 2番目の戻り値を error として取り出す
}

func (m *mockRepo) Update(todo *model.Todo) error {
	return m.Called(todo).Error(0)
}

func (m *mockRepo) Delete(todo *model.Todo) error {
	return m.Called(todo).Error(0)
}

func TestTodoService_List(t *testing.T) {
	t.Run("一覧をそのまま返す", func(t *testing.T) {
		repo := new(mockRepo)
		want := []model.Todo{
			{ID: 1, Title: "a", Completed: true},
			{ID: 2, Title: "b", Completed: false},
		}
		repo.On("FindAll").Return(want, nil)

		svc := NewTodoService(repo)

		got, err := svc.List()

		require.NoError(t, err)
		assert.Equal(t, want, got) // スライスの中身を、件数・順番・全フィールドまとめて比べる
		repo.AssertExpectations(t)
	})

	t.Run("repo がエラーならエラーを返す", func(t *testing.T) {
		repo := new(mockRepo)
		dbErr := errors.New("db down")
		repo.On("FindAll").Return(nil, dbErr)

		_, err := NewTodoService(repo).List()

		assert.ErrorIs(t, err, dbErr)
		repo.AssertExpectations(t)
	})
}

func TestTodoService_Create(t *testing.T) {
	t.Run("title を入れた Todo を作成して返す", func(t *testing.T) {
		repo := new(mockRepo)
		repo.On("Create", mock.MatchedBy(func(todo *model.Todo) bool {
			return todo.Title == "牛乳を買う"
		})).
			// Run：呼ばれたときに追加で実行する処理
			Run(func(args mock.Arguments) {
				args.Get(0).(*model.Todo).ID = 1 // 0番目の引数を *model.Todo に戻して、ID を書き換える
			}).
			Return(nil)

		got, err := NewTodoService(repo).Create("牛乳を買う")
		require.NoError(t, err)
		assert.Equal(t, uint(1), got.ID) // ID も uint 型で比べる（1 だけだと int なので不一致になる）
		assert.Equal(t, "牛乳を買う", got.Title)
		assert.False(t, got.Completed)
		repo.AssertExpectations(t)
	})

	t.Run("repo がエラーなら nil とエラーを返す", func(t *testing.T) {
		repo := new(mockRepo)
		dbErr := errors.New("db down")
		repo.On("Create", mock.Anything).Return(dbErr)

		got, err := NewTodoService(repo).Create("牛乳を買う")

		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, got)
		repo.AssertExpectations(t)
	})
}

func TestTodoService_Update(t *testing.T) {
	t.Run("titleだけ送ると completed は変わらない", func(t *testing.T) {
		repo := new(mockRepo) // new(型) はゼロ値（各型の初期値）の構造体を作り、そのポインタを返す。&mockRepo{} と同じ
		existing := &model.Todo{ID: 1, Title: "old", Completed: true}

		// 「FindByID(1) が呼ばれたら existing と nil を返す」と設定する
		repo.On("FindByID", uint(1)).Return(existing, nil) // ⚠ 1 だけだと int 型になり、uint と一致せずモックが失敗する
		repo.On("Update", mock.Anything).Return(nil)       // mock.Anything は「引数は何でもよい」

		svc := NewTodoService(repo)
		newTitle := "new"

		got, err := svc.Update(1, &newTitle, nil) // &newTitle で変数のポインタを渡す（"new" に直接 & は付けられない）

		require.NoError(t, err)           // エラーなら、ここでテストを止める
		assert.Equal(t, "new", got.Title) // (t, 期待値, 実際の値) の順。PHPUnit と同じ
		assert.True(t, got.Completed)     // 送っていないので true のまま
		repo.AssertExpectations(t)        // On で設定したメソッドが本当に呼ばれたかを確認
	})

	t.Run("completedだけ送ると title は変わらない", func(t *testing.T) {
		repo := new(mockRepo)
		existing := &model.Todo{ID: 1, Title: "old", Completed: true}

		repo.On("FindByID", uint(1)).Return(existing, nil)
		repo.On("Update", mock.Anything).Return(nil)

		svc := NewTodoService(repo)

		got, err := svc.Update(1, nil, new(false))

		require.NoError(t, err) // エラーなら、ここでテストを止める
		assert.Equal(t, "old", got.Title)
		assert.False(t, got.Completed)
		repo.AssertExpectations(t) // On で設定したメソッドが本当に呼ばれたかを確認
	})

	t.Run("見つからないと ErrNotFound", func(t *testing.T) {
		repo := new(mockRepo)
		repo.On("FindByID", uint(99)).Return(nil, repository.ErrNotFound)

		_, err := NewTodoService(repo).Update(99, nil, nil)

		assert.ErrorIs(t, err, ErrNotFound)              // errors.Is と同じ判定。%w で包まれていても中身まで見る
		repo.AssertNotCalled(t, "Update", mock.Anything) // 見つからないときは Update を呼ばないこと
	})

	t.Run("repo の Update がエラーならエラーを返す", func(t *testing.T) {
		repo := new(mockRepo)
		dbErr := errors.New("db down")
		repo.On("FindByID", uint(1)).Return(&model.Todo{ID: 1, Title: "old"}, nil)
		repo.On("Update", mock.Anything).Return(dbErr)

		_, err := NewTodoService(repo).Update(1, nil, nil)

		assert.ErrorIs(t, err, dbErr)
		repo.AssertExpectations(t)
	})
}

func TestTodoService_Delete(t *testing.T) {
	t.Run("取得した Todo を削除する", func(t *testing.T) {
		repo := new(mockRepo) // new(型) はゼロ値（各型の初期値）の構造体を作り、そのポインタを返す。&mockRepo{} と同じ
		existing := &model.Todo{ID: 1, Title: "old", Completed: true}

		repo.On("FindByID", uint(1)).Return(existing, nil)
		repo.On("Delete", mock.Anything).Return(nil)

		svc := NewTodoService(repo)

		err := svc.Delete(1)

		require.NoError(t, err) // エラーなら、ここでテストを止める
		repo.AssertExpectations(t)
	})

	t.Run("見つからないと ErrNotFound", func(t *testing.T) {
		repo := new(mockRepo)
		repo.On("FindByID", uint(99)).Return(nil, repository.ErrNotFound)

		err := NewTodoService(repo).Delete(99)

		assert.ErrorIs(t, err, ErrNotFound)              // errors.Is と同じ判定。%w で包まれていても中身まで見る
		repo.AssertNotCalled(t, "Delete", mock.Anything) // 見つからないときは呼ばない
	})
}
