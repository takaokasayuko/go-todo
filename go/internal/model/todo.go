package model

// Todo はTodoアイテムを表す。todos テーブルの1行に対応する
type Todo struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
