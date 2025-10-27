package cookie

import (
	"net/http"
	"time"

	"handson-cookie-session/backend/session"
)

// SetSessionCookie はセッションIDを Cookie に設定します。
// - 名前は cfg.CookieName
// - 有効期限は cfg.TTL
// - HttpOnly で JS からは参照不可（セッション用）
// - SameSite, Secure, Domain は cfg に従う
func SetSessionCookie(w http.ResponseWriter, cfg *session.Config, sessionID string) {
	c := &http.Cookie{
		Name:     cfg.CookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   cfg.SecureCookie,
		SameSite: cfg.SameSite,
		Expires:  time.Now().Add(cfg.TTL),
	}
	// Domain は空の場合は未設定（localhost 開発用）
	if cfg.CookieDomain != "" {
		c.Domain = cfg.CookieDomain
	}
	http.SetCookie(w, c)
}

// DeleteSessionCookie は Cookie に格納されているセッションID を無効化し、
// 実質的に Cookie 自体を無効化します。
// - Value を空文字にして SID 値を消去
// - MaxAge = -1 または Expires を過去日時に設定して、ブラウザに「削除」を指示
// 一般的にはサーバー側の Store.Delete() と組み合わせて使用します。
func DeleteSessionCookie(w http.ResponseWriter, cfg *session.Config) {
	c := &http.Cookie{
		Name:     cfg.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   cfg.SecureCookie,
		SameSite: cfg.SameSite,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	}
	if cfg.CookieDomain != "" {
		c.Domain = cfg.CookieDomain
	}
	http.SetCookie(w, c)
}

// GetSessionID はリクエストの Cookie からセッションIDを取り出します。
func GetSessionID(r *http.Request, cfg *session.Config) (string, bool) {
	ck, err := r.Cookie(cfg.CookieName)
	if err != nil || ck == nil || ck.Value == "" {
		return "", false
	}
	return ck.Value, true
}
