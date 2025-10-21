package session

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Session はセッションデータを保持します
type Session struct {
	ID         string
	UserID     string
	Attributes map[string]interface{} // セッション固有の属性情報（role, department など）
	TTL        time.Time              // セッションの有効期限
}

// Store はセッションストレージです
type Store struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	config   *Config
}

// NewStore は Store を生成します
func NewStore(config *Config) *Store {
	store := &Store{
		sessions: make(map[string]*Session),
		config:   config,
	}

	// TTL ベースでセッションをクリーンアップする goroutine を起動
	go store.cleanupExpiredSessions()

	return store
}

// Create は新しいセッションを作成します
func (s *Store) Create(userID string) (*Session, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	session := &Session{
		ID:         sessionID,
		UserID:     userID,
		Attributes: make(map[string]interface{}),
		TTL:        time.Now().Add(s.config.TTL),
	}

	s.mu.Lock()
	s.sessions[sessionID] = session
	s.mu.Unlock()

	return session, nil
}

// Get はセッションIDからセッションを取得します
func (s *Store) Get(sessionID string) (*Session, bool) {
	s.mu.RLock()
	session, exists := s.sessions[sessionID]
	s.mu.RUnlock()

	if !exists {
		return nil, false
	}

	// セッションが期限切れかチェック
	if time.Now().After(session.TTL) {
		s.Delete(sessionID)
		return nil, false
	}

	return session, true
}

// Update はセッションを更新します
func (s *Store) Update(sessionID string, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, exists := s.sessions[sessionID]; exists {
		session.UserID = userID
		session.TTL = time.Now().Add(s.config.TTL)
	}
}

// Delete はセッションを削除します
func (s *Store) Delete(sessionID string) {
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()
}

// SetData はセッションにデータを保存します
func (s *Store) SetData(sessionID string, key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, exists := s.sessions[sessionID]; exists {
		session.Attributes[key] = value
	}
}

// GetData はセッションからデータを取得します
func (s *Store) GetData(sessionID string, key string) (interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if session, exists := s.sessions[sessionID]; exists {
		value, ok := session.Attributes[key]
		return value, ok
	}

	return nil, false
}

// cleanupExpiredSessions は期限切れセッションを定期的に削除します
func (s *Store) cleanupExpiredSessions() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()

		now := time.Now()
		for sessionID, session := range s.sessions {
			if now.After(session.TTL) {
				delete(s.sessions, sessionID)
			}
		}

		s.mu.Unlock()
	}
}

// generateSessionID はセキュアなセッションID を生成します
func generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
