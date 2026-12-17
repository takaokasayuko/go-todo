package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/takaoka/go-todo/internal/config"
	"github.com/takaoka/go-todo/internal/database"
	"github.com/takaoka/go-todo/internal/model"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/gorm"
)

// setupTestDB はテスト用の PostgreSQL を起動し、テーブル作成済みの DB 接続を返す
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper() // 失敗時に、この関数の中ではなく呼び出し元の行番号を表示させる
	ctx := context.Background()

	ctr, err := postgres.Run(ctx, "postgres:17", // compose.yaml と同じバージョンにする
		postgres.WithDatabase("todo_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(), // DB が接続を受け付けるまで待つ
	)
	testcontainers.CleanupContainer(t, ctr) // テスト終了時にコンテナを捨てる予約。err の確認より先に書く
	require.NoError(t, err)

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable") // 接続先の文字列を取得する
	require.NoError(t, err)

	db, err := database.New(&config.Config{DatabaseURL: dsn}) // 本番と同じ関数で接続する（AutoMigrate も実行される）
	require.NoError(t, err)
	return db
}

func TestTodoRepository_Create(t *testing.T) {
	t.Run("保存すると ID が採番され、DB から取得できる", func(t *testing.T) {
		repo := NewTodoRepository(setupTestDB(t)) // モックではなく、本物の DB を渡す
		todo := &model.Todo{Title: "牛乳を買う"}

		err := repo.Create(todo)

		require.NoError(t, err)
		assert.NotZero(t, todo.ID) // 0 でない＝ID が書き戻された
		got, err := repo.FindByID(todo.ID)
		require.NoError(t, err)
		assert.Equal(t, todo, got) // 保存したものと同じ内容が取れるか
	})
}

func TestTodoRepository_FindAll(t *testing.T) {
	t.Run("ID の順に全件返す", func(t *testing.T) {
		repo := NewTodoRepository(setupTestDB(t))
		first := &model.Todo{Title: "a"}
		second := &model.Todo{Title: "b"}
		require.NoError(t, repo.Create(first))
		require.NoError(t, repo.Create(second))

		first.Title = "a2"
		require.NoError(t, repo.Update(first)) // 更新して、DB 内の並びを崩す

		// 実行
		got, err := repo.FindAll()

		// 確認
		require.NoError(t, err)
		assert.Equal(t, []model.Todo{*first, *second}, got)
	})

	t.Run("0件なら空のスライスを返す", func(t *testing.T) {
		repo := NewTodoRepository(setupTestDB(t))

		got, err := repo.FindAll()

		require.NoError(t, err)
		assert.Equal(t, []model.Todo{}, got)
	})
}

func TestTodoRepository_FindByID(t *testing.T) {
	t.Run("ID が一致する Todo を返す", func(t *testing.T) {
		repo := NewTodoRepository(setupTestDB(t))
		first := &model.Todo{Title: "a"}
		second := &model.Todo{Title: "b"}
		require.NoError(t, repo.Create(first))
		require.NoError(t, repo.Create(second))

		got, err := repo.FindByID(second.ID) // 2件目を取得する

		require.NoError(t, err)
		assert.Equal(t, second, got)
	})

	t.Run("見つからないと ErrNotFound", func(t *testing.T) {
		repo := NewTodoRepository(setupTestDB(t))

		got, err := repo.FindByID(99)

		assert.Nil(t, got)
		assert.ErrorIs(t, err, ErrNotFound) // GORM のエラーが付け替えられているか
	})
}

func TestTodoRepository_Update(t *testing.T) {
	t.Run("title と completed が保存される", func(t *testing.T) {
		// 準備
		repo := NewTodoRepository(setupTestDB(t))
		todo := &model.Todo{Title: "old"}
		require.NoError(t, repo.Create(todo))

		// 実行
		todo.Title = "new"
		todo.Completed = true
		err := repo.Update(todo)

		// 確認：DB から取り直す
		require.NoError(t, err)
		got, err := repo.FindByID(todo.ID)
		require.NoError(t, err)
		assert.Equal(t, "new", got.Title)
		assert.True(t, got.Completed)
	})

	t.Run("completed を false に戻せる", func(t *testing.T) {
		// 準備
		repo := NewTodoRepository(setupTestDB(t))
		todo := &model.Todo{Title: "old", Completed: true}
		require.NoError(t, repo.Create(todo))

		// 実行
		todo.Completed = false
		err := repo.Update(todo)

		// 確認：DB から取り直す
		require.NoError(t, err)
		got, err := repo.FindByID(todo.ID)
		require.NoError(t, err)
		assert.Equal(t, "old", got.Title)
		assert.False(t, got.Completed)
	})
}

func TestTodoRepository_Delete(t *testing.T) {
	t.Run("指定した Todo だけが削除される", func(t *testing.T) {
		// 準備
		repo := NewTodoRepository(setupTestDB(t))
		first := &model.Todo{Title: "a"}
		second := &model.Todo{Title: "b"}
		require.NoError(t, repo.Create(first))
		require.NoError(t, repo.Create(second))

		// 実行
		err := repo.Delete(first)

		// 確認
		require.NoError(t, err)

		_, err = repo.FindByID(first.ID)
		assert.ErrorIs(t, err, ErrNotFound)

		got, err := repo.FindByID(second.ID)
		require.NoError(t, err)
		assert.Equal(t, second, got)
	})
}
