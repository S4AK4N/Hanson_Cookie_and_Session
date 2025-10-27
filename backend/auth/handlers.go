package auth

import (
	"encoding/json"
	"net/http"

	"handson-cookie-session/backend/cookie"
	"handson-cookie-session/backend/session"
)

// LoginRequest はログインリクエストの JSON ボディです
type LoginRequest struct {
	UserID string `json:"userID"`
}

// LoginResponse はログインレスポンスの JSON ボディです
type LoginResponse struct {
	OK     bool   `json:"ok"`
	UserID string `json:"userID"`
}

// HandleLogin は POST /api/login を処理します。
// 1. リクエストボディから userID を取得
// 2. セッションを作成（sessionStore.Create）
// 3. セッションID を Cookie で返す（HttpOnly/Secure/SameSite 付き）
func HandleLogin(cfg *session.Config, store *session.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		// リクエストボディをパース
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
			http.Error(w, `{"error": "invalid request"}`, http.StatusBadRequest)
			return
		}

		// セッション作成（SessionID 生成 + メモリに保存）
		sess, err := store.Create(req.UserID)
		if err != nil {
			http.Error(w, `{"error": "failed to create session"}`, http.StatusInternalServerError)
			return
		}

		// セッション ID を Cookie でクライアントに返す
		cookie.SetSessionCookie(w, cfg, sess.ID)

		// レスポンス
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(LoginResponse{
			OK:     true,
			UserID: req.UserID,
		})
	}
}

// LogoutResponse はログアウトレスポンスです
type LogoutResponse struct {
	OK bool `json:"ok"`
}

// HandleLogout は POST /api/logout を処理します。
// 1. Cookie からセッションID を取得
// 2. Store からセッションを削除
// 3. Cookie を削除指示（ブラウザから消す）
func HandleLogout(cfg *session.Config, store *session.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}

		// Cookie からセッションID を抽出
		sessionID, found := cookie.GetSessionID(r, cfg)
		if found && sessionID != "" {
			// サーバー側のセッション削除
			store.Delete(sessionID)
		}

		// クライアント側の Cookie 削除指示
		cookie.DeleteSessionCookie(w, cfg)

		// レスポンス
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(LogoutResponse{
			OK: true,
		})
	}
}
