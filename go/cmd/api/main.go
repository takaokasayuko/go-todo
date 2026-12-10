// Command api は Todo アプリの API サーバー。
// 依存の組み立て（config → DB → repository → service → handler → router）は wire が生成した initializeRouter（wire_gen.go）が行い、
// main は :8080 での起動だけを担当する
package main

import "log"

func main() {
	r, err := initializeRouter() // wire_gen.go に生成された関数
	if err != nil {
		log.Fatal(err)
	}
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
