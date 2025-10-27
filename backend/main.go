package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"handson-cookie-session/backend/auth"
	"handson-cookie-session/backend/session"
)

func main() {
	// ポート取得（デフォルト: 8080）
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// セッション設定とストア初期化
	cfg := session.NewConfig()
	store := session.NewStore(cfg)

	// ルーティング
	http.HandleFunc("/api/health", handleHealth)
	http.HandleFunc("/api/login", auth.HandleLogin(cfg, store))
	http.HandleFunc("/api/logout", auth.HandleLogout(cfg, store))

	// 保護されたエンドポイント（middleware でセッション検証）
	http.HandleFunc("/api/me", auth.CheckSessionMiddleware(cfg, store, auth.HandleMe()))
	http.HandleFunc("/api/counter", auth.CheckSessionMiddleware(cfg, store, auth.HandleCounter(cfg, store)))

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
