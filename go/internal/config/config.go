package config

import (
	"errors"
	"os"
)

// Config はアプリの設定値をまとめたもの
type Config struct {
	DatabaseURL string
}

// Load は環境変数から設定を読み込む。必須の値がなければエラーを返す
func Load() (*Config, error) {
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		// 設定漏れのまま意図しないDBに繋がないよう、エラーを返す
		// （起動を止めるかは呼び出し側で判断）
		return nil, errors.New("DATABASE_URL is not set") // 「DATABASE_URL が設定されていません」
	}

	return &Config{DatabaseURL: dsn}, nil
}
