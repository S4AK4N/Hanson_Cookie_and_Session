package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	// ポート取得（デフォルト: 8080）
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// ルーティング
	http.HandleFunc("/api/health", handleHealth)

	// 静的ファイル配信（public/ ディレクトリ）
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

	// サーバ起動
	addr := ":" + port
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// handleHealth - ヘルスチェックエンドポイント
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]bool{"ok": true}
	json.NewEncoder(w).Encode(response)
}
