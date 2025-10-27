package auth

import (
	"net/http"

	"handson-cookie-session/backend/cookie"
	"handson-cookie-session/backend/session"
)

// CheckSessionMiddleware はリクエストの Cookie からセッション情報を検証するミドルウェアです。
// Cookie 内のセッションID を抽出 → Store で照合 → 有効期限チェック。
// 認証失敗時は 401 を返し、処理を中断します。
// 認証成功時は *Session をリクエストコンテキストに格納して後続ハンドラに渡します。
//
// 使用例:
//
//	http.HandleFunc("/api/me", CheckSessionMiddleware(cfg, store, handleMe))
func CheckSessionMiddleware(cfg *session.Config, store *session.Store, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Cookie からセッションID を抽出
		sessionID, found := cookie.GetSessionID(r, cfg)
		if !found || sessionID == "" {
			http.Error(w, `{"error": "no session"}`, http.StatusUnauthorized)
			return
		}

		// セッション本体を Store から検証
		sess, found := store.Get(sessionID)
		if !found {
			// TTL 切れまたはセッション見つからない → Cookie も削除指示
			cookie.DeleteSessionCookie(w, cfg)
			http.Error(w, `{"error": "session not found"}`, http.StatusUnauthorized)
			return
		}

		// リクエストコンテキストにセッション情報を格納（後続ハンドラで使用可能）
		// 簡易版なので直接渡すパターン。実務では context.WithValue 使用推奨
		r.Header.Set("X-Session-UserID", sess.UserID)

		// 後続ハンドラに処理を渡す
		next(w, r)
	}
}
