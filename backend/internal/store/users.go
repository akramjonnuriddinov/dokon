package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"dokon/backend/internal/auth"
	"dokon/backend/internal/db"
)

// User is what the client sees; hashes never leave the store.
type User struct {
	ID        int64     `json:"id"`
	Role      string    `json:"role"`
	Name      string    `json:"name"`
	Username  *string   `json:"username,omitempty"`
	Locale    string    `json:"locale"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func toUser(u db.User) User {
	return User{
		ID: u.ID, Role: u.Role, Name: u.Name, Username: u.Username,
		Locale: u.Locale, IsActive: u.IsActive, CreatedAt: u.CreatedAt,
	}
}

// EnsureOwner creates the first owner account on an empty database.
func (s *Store) EnsureOwner(ctx context.Context, username, password string) error {
	n, err := s.q.CountUsers(ctx)
	if err != nil || n > 0 {
		return err
	}
	hash, err := auth.HashSecret(password)
	if err != nil {
		return err
	}
	_, err = s.q.CreateUser(ctx, db.CreateUserParams{
		Role: "owner", Name: username, Username: &username, PasswordHash: &hash, Locale: "uz",
	})
	return err
}

func (s *Store) GetUser(ctx context.Context, id int64) (User, error) {
	u, err := s.q.GetUser(ctx, id)
	if err != nil {
		return User{}, notFound(err)
	}
	return toUser(u), nil
}

// ActiveUser is used on token refresh: a deactivated user loses access at once.
func (s *Store) ActiveUser(ctx context.Context, id int64) (User, error) {
	u, err := s.GetUser(ctx, id)
	if err == nil && !u.IsActive {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) LoginOwner(ctx context.Context, username, password string) (User, error) {
	u, err := s.q.GetOwnerByUsername(ctx, clean(username))
	if errors.Is(err, pgx.ErrNoRows) {
		// Same cost as a real check so usernames cannot be probed by timing.
		auth.CheckSecret(dummyHash(), password)
		return User{}, Fail(CodeInvalidLogin)
	}
	if err != nil {
		return User{}, err
	}
	return s.checkLogin(ctx, u, u.PasswordHash, password, CodeInvalidLogin)
}

func (s *Store) LoginPin(ctx context.Context, userID int64, pin string) (User, error) {
	u, err := s.q.GetUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, Fail(CodeInvalidPin)
	}
	if err != nil {
		return User{}, err
	}
	return s.checkLogin(ctx, u, u.PinHash, pin, CodeInvalidPin)
}

func (s *Store) checkLogin(ctx context.Context, u db.User, hash *string, secret, failCode string) (User, error) {
	if !u.IsActive || hash == nil {
		return User{}, Fail(failCode)
	}
	if u.LockedUntil != nil && u.LockedUntil.After(time.Now()) {
		return User{}, lockedError(*u.LockedUntil)
	}
	if !auth.CheckSecret(*hash, secret) {
		lockedUntil, err := s.q.RecordLoginFailure(ctx, u.ID)
		if err != nil {
			return User{}, err
		}
		if lockedUntil != nil && lockedUntil.After(time.Now()) {
			return User{}, lockedError(*lockedUntil)
		}
		return User{}, Fail(failCode)
	}
	if u.FailedLogins > 0 || u.LockedUntil != nil {
		if err := s.q.ResetLoginFailures(ctx, u.ID); err != nil {
			return User{}, err
		}
	}
	return toUser(u), nil
}

var dummyHash = sync.OnceValue(func() string {
	h, _ := auth.HashSecret("dummy-password")
	return h
})

func lockedError(until time.Time) *Error {
	return FailWith(CodeAccountLocked, map[string]any{"minutes": int(math.Ceil(time.Until(until).Minutes()))})
}

type PinUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (s *Store) PinUsers(ctx context.Context) ([]PinUser, error) {
	rows, err := s.q.ListPinUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PinUser, len(rows))
	for i, r := range rows {
		out[i] = PinUser{ID: r.ID, Name: r.Name}
	}
	return out, nil
}

func (s *Store) SaveRefreshToken(ctx context.Context, userID int64, hash string, expires time.Time) error {
	return s.q.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{UserID: userID, TokenHash: hash, ExpiresAt: expires})
}

// UseRefreshToken revokes the token and returns its user; unknown, expired or
// reused tokens fail.
func (s *Store) UseRefreshToken(ctx context.Context, hash string) (User, error) {
	userID, err := s.q.UseRefreshToken(ctx, hash)
	if err != nil {
		return User{}, notFound(err)
	}
	return s.ActiveUser(ctx, userID)
}

func (s *Store) RevokeRefreshToken(ctx context.Context, hash string) error {
	return s.q.RevokeRefreshToken(ctx, hash)
}

func (s *Store) CleanupRefreshTokens(ctx context.Context) error {
	return s.q.DeleteExpiredRefreshTokens(ctx)
}

func (s *Store) SetLocale(ctx context.Context, userID int64, locale string) error {
	if locale != "uz" && locale != "ru" {
		return Invalid("locale", "invalid")
	}
	return s.q.SetUserLocale(ctx, db.SetUserLocaleParams{ID: userID, Locale: locale})
}

func (s *Store) ChangePassword(ctx context.Context, userID int64, current, next string) error {
	u, err := s.q.GetUser(ctx, userID)
	if err != nil {
		return notFound(err)
	}
	if u.PasswordHash == nil || !auth.CheckSecret(*u.PasswordHash, current) {
		return Invalid("current", "wrong")
	}
	if !lengthBetween(next, 6, 72) {
		return Invalid("next", "length")
	}
	hash, err := auth.HashSecret(next)
	if err != nil {
		return err
	}
	if err := s.q.SetUserPassword(ctx, db.SetUserPasswordParams{ID: userID, PasswordHash: &hash}); err != nil {
		return err
	}
	return s.q.RevokeUserRefreshTokens(ctx, userID)
}

func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]User, len(rows))
	for i, r := range rows {
		out[i] = toUser(r)
	}
	return out, nil
}

// CreateSeller adds a seller who logs in with a PIN on the shop device.
func (s *Store) CreateSeller(ctx context.Context, name, pin string) (User, error) {
	name = clean(name)
	if !lengthBetween(name, 1, 60) {
		return User{}, Invalid("name", "required")
	}
	if !ValidPin(pin) {
		return User{}, Invalid("pin", "format")
	}
	hash, err := auth.HashSecret(pin)
	if err != nil {
		return User{}, err
	}
	u, err := s.q.CreateUser(ctx, db.CreateUserParams{Role: "seller", Name: name, PinHash: &hash, Locale: "uz"})
	if err != nil {
		return User{}, err
	}
	return toUser(u), nil
}

func (s *Store) UpdateUser(ctx context.Context, actorID, id int64, name string, active bool) (User, error) {
	name = clean(name)
	if !lengthBetween(name, 1, 60) {
		return User{}, Invalid("name", "required")
	}
	if id == actorID && !active {
		return User{}, Fail(CodeCannotChangeSelf)
	}
	u, err := s.q.UpdateUser(ctx, db.UpdateUserParams{ID: id, Name: name, IsActive: active})
	if err != nil {
		return User{}, notFound(err)
	}
	if !active {
		if err := s.q.RevokeUserRefreshTokens(ctx, id); err != nil {
			return User{}, err
		}
	}
	return toUser(u), nil
}

func (s *Store) SetPin(ctx context.Context, id int64, pin string) error {
	if !ValidPin(pin) {
		return Invalid("pin", "format")
	}
	if _, err := s.q.GetUser(ctx, id); err != nil {
		return notFound(err)
	}
	hash, err := auth.HashSecret(pin)
	if err != nil {
		return err
	}
	return s.q.SetUserPin(ctx, db.SetUserPinParams{ID: id, PinHash: &hash})
}

// Settings are simple key/value pairs (shop name, phone).
var settingKeys = map[string]int{"shop_name": 80, "shop_phone": 30, "shop_address": 200}

func (s *Store) Settings(ctx context.Context) (map[string]string, error) {
	rows, err := s.q.ListSettings(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, r := range rows {
		// The table also holds internal values (jwt_secret): only shop settings leave the store.
		if _, ok := settingKeys[r.Key]; ok {
			out[r.Key] = r.Value
		}
	}
	return out, nil
}

// JWTSecret returns the token signing secret kept in the database, creating a
// random one on first start. Used when JWT_SECRET is not configured.
func (s *Store) JWTSecret(ctx context.Context) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO settings (key, value) VALUES ('jwt_secret', $1) ON CONFLICT (key) DO NOTHING`,
		hex.EncodeToString(buf)); err != nil {
		return "", err
	}
	var secret string
	err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = 'jwt_secret'`).Scan(&secret)
	return secret, err
}

func (s *Store) SaveSettings(ctx context.Context, values map[string]string) (map[string]string, error) {
	err := s.tx(ctx, func(q *db.Queries) error {
		for key, value := range values {
			max, ok := settingKeys[key]
			if !ok {
				continue
			}
			value = clean(value)
			if !lengthBetween(value, 0, max) {
				return Invalid(key, "length")
			}
			if err := q.UpsertSetting(ctx, db.UpsertSettingParams{Key: key, Value: value}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Settings(ctx)
}
