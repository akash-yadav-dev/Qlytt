package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

const sessionCookie = "qlytt_session"
const csrfCookie = "qlytt_csrf"

var ErrInvalidCredentials = errors.New("invalid username or password")
var ErrSetupUnavailable = errors.New("initial setup is not available")
var ErrRateLimited = errors.New("too many login attempts; try again later")

type AdminService struct {
	db            *sql.DB
	sessionTTL    time.Duration
	setupTokenTTL time.Duration
	secureCookies bool
	mu            sync.Mutex
	attempts      map[string]loginWindow
}

type loginWindow struct {
	count int
	reset time.Time
}

type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

type Session struct {
	User      User
	TokenHash []byte
	CSRFHash  []byte
	ExpiresAt time.Time
}

type SessionTokens struct {
	Session string
	CSRF    string
	User    User
}

func NewAdminService(db *sql.DB, publicURL string, sessionTTL, setupTokenTTL time.Duration) *AdminService {
	secure := false
	if parsed, err := url.Parse(publicURL); err == nil && parsed.Scheme == "https" {
		secure = true
	}
	return &AdminService{db: db, sessionTTL: sessionTTL, setupTokenTTL: setupTokenTTL, secureCookies: secure, attempts: make(map[string]loginWindow)}
}

func (s *AdminService) EnsureSetupToken(ctx context.Context) (string, bool, error) {
	var users int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		return "", false, err
	}
	if users > 0 {
		return "", false, nil
	}
	raw := randomString(24)
	hash := digest(raw)
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM setup_tokens WHERE consumed_at IS NULL"); err != nil {
		return "", false, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO setup_tokens(token_hash, created_at, expires_at) VALUES (?, ?, ?)", hash, now.UnixMilli(), now.Add(s.setupTokenTTL).UnixMilli()); err != nil {
		return "", false, err
	}
	if err := tx.Commit(); err != nil {
		return "", false, err
	}
	return raw, true, nil
}

func (s *AdminService) Setup(ctx context.Context, setupToken, displayName, username, password string) (SessionTokens, error) {
	if err := validateAccount(displayName, username, password); err != nil {
		return SessionTokens{}, err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return SessionTokens{}, err
	}
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SessionTokens{}, err
	}
	defer tx.Rollback()
	var users int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		return SessionTokens{}, err
	}
	if users > 0 {
		return SessionTokens{}, ErrSetupUnavailable
	}
	result, err := tx.ExecContext(ctx, "UPDATE setup_tokens SET consumed_at = ? WHERE token_hash = ? AND consumed_at IS NULL AND expires_at > ?", now.UnixMilli(), digest(setupToken), now.UnixMilli())
	if err != nil {
		return SessionTokens{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return SessionTokens{}, ErrSetupUnavailable
	}
	user := User{ID: randomString(18), Username: strings.TrimSpace(username), DisplayName: strings.TrimSpace(displayName), Role: "owner"}
	if _, err := tx.ExecContext(ctx, "INSERT INTO users(id, username, display_name, password_hash, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)", user.ID, user.Username, user.DisplayName, passwordHash, user.Role, now.UnixMilli(), now.UnixMilli()); err != nil {
		return SessionTokens{}, err
	}
	tokens, err := s.createSessionTx(ctx, tx, user, now)
	if err != nil {
		return SessionTokens{}, err
	}
	if err := tx.Commit(); err != nil {
		return SessionTokens{}, err
	}
	return tokens, nil
}

func (s *AdminService) Login(ctx context.Context, remoteAddr, username, password string) (SessionTokens, error) {
	key := remoteAddr + "|" + strings.ToLower(strings.TrimSpace(username))
	if !s.allowAttempt(key) {
		return SessionTokens{}, ErrRateLimited
	}
	var user User
	var passwordHash string
	err := s.db.QueryRowContext(ctx, "SELECT id, username, display_name, role, password_hash FROM users WHERE username = ?", strings.TrimSpace(username)).Scan(&user.ID, &user.Username, &user.DisplayName, &user.Role, &passwordHash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return SessionTokens{}, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		argon2.IDKey([]byte(password), make([]byte, 16), 2, 19*1024, 1, 32)
	}
	valid := err == nil && verifyPassword(password, passwordHash)
	now := time.Now().UTC()
	_, _ = s.db.ExecContext(ctx, "INSERT INTO login_audit(username, remote_addr, succeeded, created_at) VALUES (?, ?, ?, ?)", username, remoteAddr, boolInt(valid), now.UnixMilli())
	if !valid {
		s.noteFailure(key)
		return SessionTokens{}, ErrInvalidCredentials
	}
	s.clearFailures(key)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SessionTokens{}, err
	}
	defer tx.Rollback()
	tokens, err := s.createSessionTx(ctx, tx, user, now)
	if err != nil {
		return SessionTokens{}, err
	}
	if err := tx.Commit(); err != nil {
		return SessionTokens{}, err
	}
	return tokens, nil
}

func (s *AdminService) Authenticate(ctx context.Context, request *http.Request) (Session, error) {
	cookie, err := request.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		return Session{}, ErrInvalidCredentials
	}
	var session Session
	var expires int64
	err = s.db.QueryRowContext(ctx, `SELECT u.id, u.username, u.display_name, u.role, s.token_hash, s.csrf_hash, s.expires_at
		FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = ? AND s.expires_at > ?`, digest(cookie.Value), time.Now().UTC().UnixMilli()).Scan(&session.User.ID, &session.User.Username, &session.User.DisplayName, &session.User.Role, &session.TokenHash, &session.CSRFHash, &expires)
	if err != nil {
		return Session{}, ErrInvalidCredentials
	}
	session.ExpiresAt = time.UnixMilli(expires).UTC()
	_, _ = s.db.ExecContext(ctx, "UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?", time.Now().UTC().UnixMilli(), session.TokenHash)
	return session, nil
}

func (s *AdminService) ValidateCSRF(request *http.Request, session Session) bool {
	header := request.Header.Get("X-CSRF-Token")
	cookie, err := request.Cookie(csrfCookie)
	if err != nil || header == "" || cookie.Value == "" || subtle.ConstantTimeCompare([]byte(header), []byte(cookie.Value)) != 1 {
		return false
	}
	return subtle.ConstantTimeCompare(digest(header), session.CSRFHash) == 1
}

func (s *AdminService) Logout(ctx context.Context, request *http.Request) {
	if cookie, err := request.Cookie(sessionCookie); err == nil {
		_, _ = s.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", digest(cookie.Value))
	}
}

func (s *AdminService) SetupRequired(ctx context.Context) bool {
	var count int
	return s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count) == nil && count == 0
}

func (s *AdminService) SetCookies(w http.ResponseWriter, tokens SessionTokens) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: tokens.Session, Path: "/", HttpOnly: true, Secure: s.secureCookies, SameSite: http.SameSiteStrictMode, MaxAge: int(s.sessionTTL.Seconds())})
	http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: tokens.CSRF, Path: "/", HttpOnly: false, Secure: s.secureCookies, SameSite: http.SameSiteStrictMode, MaxAge: int(s.sessionTTL.Seconds())})
}

func (s *AdminService) ClearCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", HttpOnly: true, Secure: s.secureCookies, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: "", Path: "/", HttpOnly: false, Secure: s.secureCookies, SameSite: http.SameSiteStrictMode, MaxAge: -1})
}

func (s *AdminService) createSessionTx(ctx context.Context, tx *sql.Tx, user User, now time.Time) (SessionTokens, error) {
	sessionToken, csrfToken := randomString(32), randomString(32)
	_, err := tx.ExecContext(ctx, "INSERT INTO sessions(token_hash, user_id, csrf_hash, created_at, expires_at, last_seen_at) VALUES (?, ?, ?, ?, ?, ?)", digest(sessionToken), user.ID, digest(csrfToken), now.UnixMilli(), now.Add(s.sessionTTL).UnixMilli(), now.UnixMilli())
	return SessionTokens{Session: sessionToken, CSRF: csrfToken, User: user}, err
}

func (s *AdminService) allowAttempt(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	window := s.attempts[key]
	return time.Now().After(window.reset) || window.count < 5
}
func (s *AdminService) noteFailure(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	window := s.attempts[key]
	if time.Now().After(window.reset) {
		window = loginWindow{reset: time.Now().Add(15 * time.Minute)}
	}
	window.count++
	s.attempts[key] = window
}
func (s *AdminService) clearFailures(key string) { s.mu.Lock(); delete(s.attempts, key); s.mu.Unlock() }

func validateAccount(displayName, username, password string) error {
	if len(strings.TrimSpace(displayName)) < 2 {
		return errors.New("display name must contain at least 2 characters")
	}
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(username) > 64 {
		return errors.New("username must contain 3 to 64 characters")
	}
	for _, char := range username {
		if !(char == '-' || char == '_' || char == '.' || char >= '0' && char <= '9' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z') {
			return errors.New("username contains unsupported characters")
		}
	}
	if len(password) < 12 || len(password) > 1024 {
		return errors.New("password must contain 12 to 1024 characters")
	}
	return nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	memory, iterations, parallelism, keyLength := uint32(19*1024), uint32(2), uint8(1), uint32(32)
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", memory, iterations, parallelism, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func randomString(size int) string {
	raw := make([]byte, size)
	if _, err := rand.Read(raw); err != nil {
		panic("qlytt: crypto/rand unavailable: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}
func digest(value string) []byte { sum := sha256.Sum256([]byte(value)); return sum[:] }
func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func ParseForwardedRemoteAddr(request *http.Request) string {
	value := request.RemoteAddr
	if host, _, err := net.SplitHostPort(value); err == nil {
		return host
	}
	return value
}

func SessionResponse(tokens SessionTokens) map[string]any {
	return map[string]any{"authenticated": true, "user": tokens.User}
}

func ExistingSessionResponse(session Session) map[string]any {
	return map[string]any{"authenticated": true, "user": session.User, "expiresAt": session.ExpiresAt.Format(time.RFC3339)}
}

func UnauthenticatedResponse(setupRequired bool) map[string]any {
	return map[string]any{"authenticated": false, "setupRequired": setupRequired}
}
