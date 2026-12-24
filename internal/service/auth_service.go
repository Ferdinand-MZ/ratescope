package service

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/crypto/argon2"
	"golang.org/x/time/rate"
	"spk-deposito/internal/model"
)

const (
	SessionCookieName = "spk_session"
	SessionIdleTTL    = 30 * time.Minute

	argonTime    uint32 = 3
	argonMemory  uint32 = 64 * 1024
	argonThreads uint8  = 2
	argonKeyLen  uint32 = 32
	argonSaltLen int    = 16
)

type Session struct {
	ID           string
	UserID       int64
	Email        string
	NamaLengkap  string
	Role         model.Role
	CSRFToken    string
	CreatedAt    time.Time
	LastActivity time.Time
}

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewSessionStore() *SessionStore {
	s := &SessionStore{
		sessions: make(map[string]*Session),
	}
	go s.cleanupLoop()
	return s
}

func (s *SessionStore) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		s.mu.Lock()
		for id, sess := range s.sessions {
			if now.Sub(sess.LastActivity) > SessionIdleTTL {
				delete(s.sessions, id)
			}
		}
		s.mu.Unlock()
	}
}

func (s *SessionStore) Create(u *model.User) (*Session, error) {
	sid, err := generateRandomToken256()
	if err != nil {
		return nil, err
	}
	csrf, err := generateRandomToken256()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	sess := &Session{
		ID:           sid,
		UserID:       u.ID,
		Email:        u.Email,
		NamaLengkap:  u.NamaLengkap,
		Role:         u.Role,
		CSRFToken:    csrf,
		CreatedAt:    now,
		LastActivity: now,
	}
	s.mu.Lock()
	s.sessions[sid] = sess
	s.mu.Unlock()
	return sess, nil
}

func (s *SessionStore) Get(id string) (*Session, bool) {
	if id == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	if !ok {
		return nil, false
	}
	now := time.Now()
	if now.Sub(sess.LastActivity) > SessionIdleTTL {
		delete(s.sessions, id)
		return nil, false
	}
	sess.LastActivity = now
	copySess := *sess
	return &copySess, true
}

func (s *SessionStore) Delete(id string) {
	if id == "" {
		return
	}
	s.mu.Lock()
	delete(s.sessions, id)
	s.mu.Unlock()
}

func (s *SessionStore) DeleteByUserID(userID int64) {
	s.mu.Lock()
	for id, sess := range s.sessions {
		if sess.UserID == userID {
			delete(s.sessions, id)
		}
	}
	s.mu.Unlock()
}

func (s *SessionStore) UpdateSessionName(userID int64, namaLengkap string) {
	s.mu.Lock()
	for _, sess := range s.sessions {
		if sess.UserID == userID {
			sess.NamaLengkap = namaLengkap
		}
	}
	s.mu.Unlock()
}

func (s *SessionStore) VerifyCSRF(sess *Session, provided string) bool {
	if sess == nil || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(sess.CSRFToken), []byte(provided)) == 1
}

func generateRandomToken256() (string, error) {
	b := make([]byte, 32) // 256 bits
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("kata sandi baru minimal 8 karakter")
	}
	if len(password) > 128 {
		return errors.New("kata sandi maksimal 128 karakter")
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		} else if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return errors.New("kata sandi baru wajib kombinasi huruf dan angka")
	}
	return nil
}

func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", errors.New("kata sandi minimal 8 karakter")
	}
	if len(password) > 128 {
		return "", errors.New("kata sandi maksimal 128 karakter")
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64Salt, b64Hash), nil
}

func VerifyPassword(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var version int
	var memory, timeCost uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &timeCost, &threads); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	computed := argon2.IDKey([]byte(password), salt, timeCost, memory, threads, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(expectedHash, computed) == 1
}

type rateEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// KeyedRateLimiter limits failed login / registration bursts using golang.org/x/time/rate.
type KeyedRateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateEntry
	limit   rate.Limit
	burst   int
}

func NewLoginRateLimiter() *KeyedRateLimiter {
	rl := &KeyedRateLimiter{
		entries: make(map[string]*rateEntry),
		limit:   rate.Every(12 * time.Second), // 5 tokens per minute
		burst:   5,
	}
	go rl.cleanupLoop()
	return rl
}

func (rl *KeyedRateLimiter) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		rl.mu.Lock()
		for k, e := range rl.entries {
			if now.Sub(e.lastSeen) > 30*time.Minute {
				delete(rl.entries, k)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *KeyedRateLimiter) getLimiter(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	e, ok := rl.entries[key]
	if !ok {
		lim := rate.NewLimiter(rl.limit, rl.burst)
		rl.entries[key] = &rateEntry{limiter: lim, lastSeen: time.Now()}
		return lim
	}
	e.lastSeen = time.Now()
	return e.limiter
}

// IsBlocked checks if the bucket currently has no available tokens (without consuming a token).
func (rl *KeyedRateLimiter) IsBlocked(key string) bool {
	lim := rl.getLimiter(key)
	return lim.Tokens() < 1.0
}

// RecordFailure consumes one token on a failed login attempt. Returns false if rate-limited.
func (rl *KeyedRateLimiter) RecordFailure(key string) bool {
	lim := rl.getLimiter(key)
	return lim.Allow()
}

// Reset clears the failure limiter for a key after a successful login.
func (rl *KeyedRateLimiter) Reset(key string) {
	rl.mu.Lock()
	delete(rl.entries, key)
	rl.mu.Unlock()
}

// AllowRequest consumes one token immediately (e.g. for registration rate limiting).
func (rl *KeyedRateLimiter) AllowRequest(key string) bool {
	lim := rl.getLimiter(key)
	return lim.Allow()
}
