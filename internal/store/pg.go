package store

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const (
	PeerTypeUser    int16 = 1
	PeerTypeChat    int16 = 2
	PeerTypeChannel int16 = 3
)

// Store wraps pgxpool and implements MTProto auth, messaging, contacts, chats, and file storage.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects to PostgreSQL using dsn and runs embedded migrations.
func Open(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("store: connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: ping: %w", err)
	}
	s := &Store{pool: pool}
	if err := s.Migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

// Close shuts down the PostgreSQL connection pool.
func (s *Store) Close() {
	if s != nil && s.pool != nil {
		s.pool.Close()
	}
}

// Migrate executes all embedded SQL schema migrations in sorted filename order.
func (s *Store) Migrate(ctx context.Context) error {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, name := range files {
		sqlBytes, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := s.pool.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("exec migration %s: %w", name, err)
		}
	}
	return nil
}

// SaveAuthKey implements handshake.AuthKeyStore.
func (s *Store) SaveAuthKey(ctx context.Context, authKeyID int64, authKey []byte, initialSalt int64, tempExpiresAt *time.Time) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var hashBuf [8]byte
	_, _ = rand.Read(hashBuf[:])
	authHash := int64(binary.LittleEndian.Uint64(hashBuf[:]))

	_, err = tx.Exec(ctx, `
		INSERT INTO auth_keys (auth_key_id, auth_key, temp_expires_at, hash)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (auth_key_id) DO UPDATE SET auth_key = EXCLUDED.auth_key, temp_expires_at = EXCLUDED.temp_expires_at
	`, authKeyID, authKey, tempExpiresAt, authHash)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = tx.Exec(ctx, `
		INSERT INTO auth_salts (auth_key_id, salt, valid_since, valid_until)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (auth_key_id, salt) DO NOTHING
	`, authKeyID, initialSalt, now.Add(-1*time.Hour), now.Add(24*time.Hour))
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// GetAuthKey implements session.KeyStore.
func (s *Store) GetAuthKey(ctx context.Context, authKeyID int64) (*session.AuthKeyRecord, error) {
	var rec session.AuthKeyRecord
	err := s.pool.QueryRow(ctx, `
		SELECT auth_key_id, auth_key, user_id, layer, device_model, system_version, app_version, lang_pack, lang_code
		FROM auth_keys WHERE auth_key_id = $1
	`, authKeyID).Scan(
		&rec.AuthKeyID, &rec.AuthKey, &rec.UserID, &rec.Layer,
		&rec.DeviceModel, &rec.SystemVersion, &rec.AppVersion, &rec.LangPack, &rec.LangCode,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// GetSalts implements session.KeyStore.
func (s *Store) GetSalts(ctx context.Context, authKeyID int64, limit int) (int64, []tl.FutureSalt, error) {
	if limit <= 0 {
		limit = 8
	}
	rows, err := s.pool.Query(ctx, `
		SELECT salt, valid_since, valid_until
		FROM auth_salts
		WHERE auth_key_id = $1 AND valid_until > NOW()
		ORDER BY valid_since ASC
		LIMIT $2
	`, authKeyID, limit)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	var salts []tl.FutureSalt
	for rows.Next() {
		var salt int64
		var since, until time.Time
		if err := rows.Scan(&salt, &since, &until); err != nil {
			return 0, nil, err
		}
		salts = append(salts, tl.FutureSalt{
			ValidSince: int32(since.Unix()),
			ValidUntil: int32(until.Unix()),
			Salt:       salt,
		})
	}
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}
	if len(salts) == 0 {
		var b [8]byte
		_, _ = rand.Read(b[:])
		newSalt := int64(binary.LittleEndian.Uint64(b[:]))
		now := time.Now().UTC()
		_, err := s.pool.Exec(ctx, `
			INSERT INTO auth_salts (auth_key_id, salt, valid_since, valid_until)
			VALUES ($1, $2, $3, $4)
		`, authKeyID, newSalt, now.Add(-5*time.Minute), now.Add(24*time.Hour))
		if err != nil {
			return 0, nil, err
		}
		salts = append(salts, tl.FutureSalt{
			ValidSince: int32(now.Add(-5 * time.Minute).Unix()),
			ValidUntil: int32(now.Add(24 * time.Hour).Unix()),
			Salt:       newSalt,
		})
	}
	return salts[0].Salt, salts, nil
}

// UpdateAuthKeyMeta updates layer and device info for an auth key.
func (s *Store) UpdateAuthKeyMeta(ctx context.Context, authKeyID int64, layer int32, deviceModel, systemVersion, appVersion, langPack, langCode string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE auth_keys
		SET layer = CASE WHEN $2 > 0 THEN $2 ELSE layer END,
		    device_model = CASE WHEN $3 <> '' THEN $3 ELSE device_model END,
		    system_version = CASE WHEN $4 <> '' THEN $4 ELSE system_version END,
		    app_version = CASE WHEN $5 <> '' THEN $5 ELSE app_version END,
		    lang_pack = CASE WHEN $6 <> '' THEN $6 ELSE lang_pack END,
		    lang_code = CASE WHEN $7 <> '' THEN $7 ELSE lang_code END,
		    active_at = NOW()
		WHERE auth_key_id = $1
	`, authKeyID, layer, deviceModel, systemVersion, appVersion, langPack, langCode)
	return err
}

func (s *Store) BindAuthKeyUser(ctx context.Context, authKeyID, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_keys SET user_id = $2, active_at = NOW() WHERE auth_key_id = $1`, authKeyID, userID)
	return err
}

func (s *Store) UnbindAuthKey(ctx context.Context, authKeyID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_keys SET user_id = 0 WHERE auth_key_id = $1`, authKeyID)
	return err
}

func (s *Store) BindTempAuthKey(ctx context.Context, tempAuthKeyID, permAuthKeyID int64) (int64, error) {
	var userID int64
	err := s.pool.QueryRow(ctx, `SELECT user_id FROM auth_keys WHERE auth_key_id = $1`, permAuthKeyID).Scan(&userID)
	if err != nil {
		return 0, err
	}
	_, err = s.pool.Exec(ctx, `UPDATE auth_keys SET perm_auth_key_id = $2, user_id = $3 WHERE auth_key_id = $1`,
		tempAuthKeyID, permAuthKeyID, userID)
	return userID, err
}

type AuthorizationRow struct {
	AuthKeyID     int64
	Hash          int64
	DeviceModel   string
	SystemVersion string
	AppVersion    string
	LangCode      string
	CreatedAt     time.Time
	ActiveAt      time.Time
}

func (s *Store) ListAuthorizations(ctx context.Context, userID int64) ([]AuthorizationRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT auth_key_id, hash, device_model, system_version, app_version, lang_code, created_at, active_at
		FROM auth_keys WHERE user_id = $1 ORDER BY active_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuthorizationRow
	for rows.Next() {
		var r AuthorizationRow
		if err := rows.Scan(&r.AuthKeyID, &r.Hash, &r.DeviceModel, &r.SystemVersion, &r.AppVersion, &r.LangCode, &r.CreatedAt, &r.ActiveAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ResetAuthorizationByHash(ctx context.Context, userID, hash int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_keys SET user_id = 0 WHERE user_id = $1 AND hash = $2`, userID, hash)
	return err
}

func (s *Store) ResetOtherAuthorizations(ctx context.Context, userID, keepAuthKeyID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `
		UPDATE auth_keys SET user_id = 0 WHERE user_id = $1 AND auth_key_id <> $2 RETURNING auth_key_id
	`, userID, keepAuthKeyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var removed []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		removed = append(removed, id)
	}
	return removed, rows.Err()
}

// Phone codes & QR login tokens
func (s *Store) SavePhoneCode(ctx context.Context, hash, phone, code string, authKeyID int64, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO auth_phone_codes (phone_code_hash, phone, code, auth_key_id, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, hash, phone, code, authKeyID, expiresAt)
	return err
}

type PhoneCodeRow struct {
	Hash      string
	Phone     string
	Code      string
	AuthKeyID int64
	ExpiresAt time.Time
	Consumed  bool
}

func (s *Store) GetPhoneCode(ctx context.Context, hash string) (*PhoneCodeRow, error) {
	var r PhoneCodeRow
	err := s.pool.QueryRow(ctx, `
		SELECT phone_code_hash, phone, code, auth_key_id, expires_at, consumed
		FROM auth_phone_codes WHERE phone_code_hash = $1
	`, hash).Scan(&r.Hash, &r.Phone, &r.Code, &r.AuthKeyID, &r.ExpiresAt, &r.Consumed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) ConsumePhoneCode(ctx context.Context, hash string) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_phone_codes SET consumed = TRUE WHERE phone_code_hash = $1`, hash)
	return err
}

func (s *Store) SaveLoginToken(ctx context.Context, token []byte, authKeyID int64, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO auth_login_tokens (token, auth_key_id, expires_at)
		VALUES ($1, $2, $3)
	`, token, authKeyID, expiresAt)
	return err
}

func (s *Store) AcceptLoginToken(ctx context.Context, token []byte, userID int64) (int64, error) {
	var authKeyID int64
	err := s.pool.QueryRow(ctx, `
		UPDATE auth_login_tokens SET accepted = TRUE, user_id = $2
		WHERE token = $1 AND expires_at > NOW()
		RETURNING auth_key_id
	`, token, userID).Scan(&authKeyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return authKeyID, err
}

func (s *Store) CheckLoginToken(ctx context.Context, token []byte) (accepted bool, userID int64, expiresAt time.Time, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT accepted, user_id, expires_at FROM auth_login_tokens WHERE token = $1
	`, token).Scan(&accepted, &userID, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, 0, time.Time{}, nil
	}
	return accepted, userID, expiresAt, err
}

func (s *Store) GetAcceptedLoginTokenForAuthKey(ctx context.Context, authKeyID int64) (userID int64, found bool, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT user_id FROM auth_login_tokens
		WHERE auth_key_id = $1 AND accepted = TRUE AND user_id > 0 AND expires_at > NOW()
		ORDER BY created_at DESC LIMIT 1
	`, authKeyID).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return userID, true, err
}

func (s *Store) ConsumeLoginTokensForAuthKey(ctx context.Context, authKeyID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM auth_login_tokens WHERE auth_key_id = $1`, authKeyID)
	return err
}

// Sequences
func (s *Store) NextID(ctx context.Context, name string) (int64, error) {
	var val int64
	err := s.pool.QueryRow(ctx, `
		UPDATE id_sequences SET next_val = next_val + 1 WHERE name = $1 RETURNING next_val
	`, name).Scan(&val)
	return val, err
}

// Users
type UserRow struct {
	ID              int64
	AccessHash      int64
	Phone           *string
	Username        *string
	FirstName       string
	LastName        string
	Bio             string
	IsBot           bool
	IsSupport       bool
	IsVerified      bool
	IsPremium       bool
	PhotoID         int64
	PasswordHash    []byte
	PasswordSalt    []byte
	PasswordSRPG    int32
	PasswordSRPP    []byte
	PasswordSRPV    []byte
	PasswordHint    string
	LastSeenAt      time.Time
	OnlineExpiresAt time.Time
	NextMsgID       int32
	PTS             int32
	QTS             int32
	Seq             int32
}

const userSelectCols = `id, access_hash, phone, username, first_name, last_name, bio,
	is_bot, is_support, is_verified, is_premium, photo_id,
	password_hash, password_salt, password_srp_g, password_srp_p, password_srp_v, password_hint,
	last_seen_at, online_expires_at, next_msg_id, pts, qts, seq`

func scanUser(row pgx.Row) (*UserRow, error) {
	var u UserRow
	err := row.Scan(
		&u.ID, &u.AccessHash, &u.Phone, &u.Username, &u.FirstName, &u.LastName, &u.Bio,
		&u.IsBot, &u.IsSupport, &u.IsVerified, &u.IsPremium, &u.PhotoID,
		&u.PasswordHash, &u.PasswordSalt, &u.PasswordSRPG, &u.PasswordSRPP, &u.PasswordSRPV, &u.PasswordHint,
		&u.LastSeenAt, &u.OnlineExpiresAt, &u.NextMsgID, &u.PTS, &u.QTS, &u.Seq,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) CreateUser(ctx context.Context, phone, firstName, lastName string) (*UserRow, error) {
	id, err := s.NextID(ctx, "user_id")
	if err != nil {
		return nil, err
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	accessHash := int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	var phonePtr *string
	if phone != "" {
		phonePtr = &phone
	}
	row := s.pool.QueryRow(ctx, `
		INSERT INTO users (id, access_hash, phone, first_name, last_name)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+userSelectCols, id, accessHash, phonePtr, firstName, lastName)
	return scanUser(row)
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (*UserRow, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE id = $1`, id))
}

func (s *Store) GetUserByPhone(ctx context.Context, phone string) (*UserRow, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE phone = $1`, phone))
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*UserRow, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE LOWER(username) = LOWER($1)`, username))
}

func (s *Store) GetUsersByIDs(ctx context.Context, ids []int64) ([]*UserRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT `+userSelectCols+` FROM users WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*UserRow
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) SearchUsers(ctx context.Context, q string, limit int) ([]*UserRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	pattern := "%" + q + "%"
	rows, err := s.pool.Query(ctx, `
		SELECT `+userSelectCols+` FROM users
		WHERE username ILIKE $1 OR first_name ILIKE $1 OR last_name ILIKE $1
		LIMIT $2
	`, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*UserRow
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) UpdateProfile(ctx context.Context, userID int64, firstName, lastName, bio *string) (*UserRow, error) {
	row := s.pool.QueryRow(ctx, `
		UPDATE users
		SET first_name = COALESCE($2, first_name),
		    last_name  = COALESCE($3, last_name),
		    bio        = COALESCE($4, bio)
		WHERE id = $1
		RETURNING `+userSelectCols, userID, firstName, lastName, bio)
	return scanUser(row)
}

func (s *Store) UpdateUsername(ctx context.Context, userID int64, username string) (*UserRow, error) {
	var uPtr *string
	if username != "" {
		uPtr = &username
	}
	row := s.pool.QueryRow(ctx, `
		UPDATE users SET username = $2 WHERE id = $1 RETURNING `+userSelectCols, userID, uPtr)
	return scanUser(row)
}

func (s *Store) SetUserPremium(ctx context.Context, userID int64, premium bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET is_premium = $2 WHERE id = $1`, userID, premium)
	return err
}

func (s *Store) UpdateUserStatus(ctx context.Context, userID int64, offline bool) error {
	now := time.Now().UTC()
	exp := now.Add(5 * time.Minute)
	if offline {
		exp = now.Add(-1 * time.Second)
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE users SET last_seen_at = $2, online_expires_at = $3 WHERE id = $1
	`, userID, now, exp)
	return err
}

func (s *Store) UpdatePasswordSettings(ctx context.Context, userID int64, salt, hash []byte, g int32, p, v []byte, hint string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE users
		SET password_salt = $2, password_hash = $3, password_srp_g = $4, password_srp_p = $5, password_srp_v = $6, password_hint = $7
		WHERE id = $1
	`, userID, salt, hash, g, p, v, hint)
	return err
}

func (s *Store) UpdateUserPhoto(ctx context.Context, userID, photoID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET photo_id = $2 WHERE id = $1`, userID, photoID)
	return err
}

// Contacts
type ContactRow struct {
	OwnerID       int64
	ContactUserID int64
	FirstName     string
	LastName      string
	Phone         string
	Blocked       bool
}

func (s *Store) UpsertContact(ctx context.Context, c ContactRow) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO contacts (owner_id, contact_user_id, first_name, last_name, phone, blocked)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (owner_id, contact_user_id) DO UPDATE
		SET first_name = EXCLUDED.first_name, last_name = EXCLUDED.last_name, phone = EXCLUDED.phone
	`, c.OwnerID, c.ContactUserID, c.FirstName, c.LastName, c.Phone, c.Blocked)
	return err
}

func (s *Store) ListContacts(ctx context.Context, ownerID int64) ([]ContactRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT owner_id, contact_user_id, first_name, last_name, phone, blocked
		FROM contacts WHERE owner_id = $1 AND NOT blocked ORDER BY contact_user_id ASC
	`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContactRow
	for rows.Next() {
		var r ContactRow
		if err := rows.Scan(&r.OwnerID, &r.ContactUserID, &r.FirstName, &r.LastName, &r.Phone, &r.Blocked); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteContacts(ctx context.Context, ownerID int64, targetIDs []int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM contacts WHERE owner_id = $1 AND contact_user_id = ANY($2)`, ownerID, targetIDs)
	return err
}

func (s *Store) SetBlocked(ctx context.Context, ownerID, targetID int64, blocked bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO contacts (owner_id, contact_user_id, blocked)
		VALUES ($1, $2, $3)
		ON CONFLICT (owner_id, contact_user_id) DO UPDATE SET blocked = EXCLUDED.blocked
	`, ownerID, targetID, blocked)
	return err
}

func (s *Store) ListBlocked(ctx context.Context, ownerID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT contact_user_id FROM contacts WHERE owner_id = $1 AND blocked = TRUE`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// Chats
type ChatRow struct {
	ID          int64
	Title       string
	CreatorID   int64
	Version     int32
	Date        time.Time
	Deactivated bool
	PhotoID     int64
	About       string
}

type ChatParticipantRow struct {
	ChatID    int64
	UserID    int64
	InviterID int64
	Role      string
	Date      time.Time
}

func (s *Store) CreateChat(ctx context.Context, creatorID int64, title string, memberIDs []int64) (*ChatRow, []ChatParticipantRow, error) {
	chatID, err := s.NextID(ctx, "chat_id")
	if err != nil {
		return nil, nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	var c ChatRow
	err = tx.QueryRow(ctx, `
		INSERT INTO chats (id, title, creator_id) VALUES ($1, $2, $3)
		RETURNING id, title, creator_id, version, date, deactivated, photo_id, about
	`, chatID, title, creatorID).Scan(&c.ID, &c.Title, &c.CreatorID, &c.Version, &c.Date, &c.Deactivated, &c.PhotoID, &c.About)
	if err != nil {
		return nil, nil, err
	}

	seen := map[int64]bool{creatorID: true}
	var parts []ChatParticipantRow
	_, err = tx.Exec(ctx, `
		INSERT INTO chat_participants (chat_id, user_id, inviter_id, role) VALUES ($1, $2, $2, 'creator')
	`, chatID, creatorID)
	if err != nil {
		return nil, nil, err
	}
	parts = append(parts, ChatParticipantRow{ChatID: chatID, UserID: creatorID, InviterID: creatorID, Role: "creator", Date: c.Date})
	_, err = tx.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, top_message_id, updated_at)
		VALUES ($1, $2, $3, 0, NOW()) ON CONFLICT DO NOTHING
	`, creatorID, PeerTypeChat, chatID)
	if err != nil {
		return nil, nil, err
	}

	for _, uid := range memberIDs {
		if uid == 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		_, err = tx.Exec(ctx, `
			INSERT INTO chat_participants (chat_id, user_id, inviter_id, role) VALUES ($1, $2, $3, 'member')
		`, chatID, uid, creatorID)
		if err != nil {
			return nil, nil, err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO dialogs (user_id, peer_type, peer_id, top_message_id, updated_at)
			VALUES ($1, $2, $3, 0, NOW()) ON CONFLICT DO NOTHING
		`, uid, PeerTypeChat, chatID)
		if err != nil {
			return nil, nil, err
		}
		parts = append(parts, ChatParticipantRow{ChatID: chatID, UserID: uid, InviterID: creatorID, Role: "member", Date: c.Date})
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return &c, parts, nil
}

func (s *Store) GetChat(ctx context.Context, chatID int64) (*ChatRow, error) {
	var c ChatRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, creator_id, version, date, deactivated, photo_id, about
		FROM chats WHERE id = $1
	`, chatID).Scan(&c.ID, &c.Title, &c.CreatorID, &c.Version, &c.Date, &c.Deactivated, &c.PhotoID, &c.About)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) GetChatsByIDs(ctx context.Context, chatIDs []int64) ([]*ChatRow, error) {
	if len(chatIDs) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, title, creator_id, version, date, deactivated, photo_id, about
		FROM chats WHERE id = ANY($1)
	`, chatIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ChatRow
	for rows.Next() {
		var c ChatRow
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatorID, &c.Version, &c.Date, &c.Deactivated, &c.PhotoID, &c.About); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (s *Store) GetChatParticipants(ctx context.Context, chatID int64) ([]ChatParticipantRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT chat_id, user_id, inviter_id, role, date FROM chat_participants WHERE chat_id = $1 ORDER BY date ASC
	`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatParticipantRow
	for rows.Next() {
		var p ChatParticipantRow
		if err := rows.Scan(&p.ChatID, &p.UserID, &p.InviterID, &p.Role, &p.Date); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) AddChatUser(ctx context.Context, chatID, userID, inviterID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO chat_participants (chat_id, user_id, inviter_id, role)
		VALUES ($1, $2, $3, 'member') ON CONFLICT (chat_id, user_id) DO NOTHING
	`, chatID, userID, inviterID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, top_message_id, updated_at)
		VALUES ($1, $2, $3, COALESCE((SELECT MAX(msg_id) FROM messages WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted), 0), NOW())
		ON CONFLICT DO NOTHING
	`, userID, PeerTypeChat, chatID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE chats SET version = version + 1 WHERE id = $1`, chatID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteChatUser(ctx context.Context, chatID, userID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `DELETE FROM chat_participants WHERE chat_id = $1 AND user_id = $2`, chatID, userID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE chats SET version = version + 1 WHERE id = $1`, chatID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) EditChatTitle(ctx context.Context, chatID int64, title string) error {
	_, err := s.pool.Exec(ctx, `UPDATE chats SET title = $2, version = version + 1 WHERE id = $1`, chatID, title)
	return err
}

// Messages, Dialogs & PTS Updates
type MessageRow struct {
	OwnerID      int64
	MsgID        int32
	PeerType     int16
	PeerID       int64
	FromID       int64
	Out          bool
	RandomID     int64
	Message      string
	MediaType    string
	MediaJSON    json.RawMessage
	EntitiesJSON json.RawMessage
	ReplyToMsgID int32
	Date         time.Time
	EditDate     *time.Time
	Deleted      bool
}

type DialogRow struct {
	UserID          int64
	PeerType        int16
	PeerID          int64
	TopMessageID    int32
	ReadInboxMaxID  int32
	ReadOutboxMaxID int32
	UnreadCount     int32
	Pinned          bool
	FolderID        int32
	DraftText       string
	MuteUntil       int32
	UpdatedAt       time.Time
}

type DeliveryResult struct {
	OwnerID int64
	Msg     MessageRow
	PTS     int32
}

func insertMailboxMessageTx(
	ctx context.Context,
	tx pgx.Tx,
	ownerID int64,
	peerType int16,
	peerID int64,
	fromID int64,
	out bool,
	randomID int64,
	text string,
	mediaType string,
	mediaJSON []byte,
	entitiesJSON []byte,
	replyToMsgID int32,
	now time.Time,
	buildUpdate func(msgID int32, pts int32) ([]byte, error),
) (DeliveryResult, error) {
	if len(mediaJSON) == 0 {
		mediaJSON = []byte("{}")
	}
	if len(entitiesJSON) == 0 {
		entitiesJSON = []byte("[]")
	}

	var msgID, pts int32
	err := tx.QueryRow(ctx, `
		UPDATE users SET next_msg_id = next_msg_id + 1, pts = pts + 1
		WHERE id = $1
		RETURNING next_msg_id, pts
	`, ownerID).Scan(&msgID, &pts)
	if err != nil {
		return DeliveryResult{}, err
	}

	row := MessageRow{
		OwnerID:      ownerID,
		MsgID:        msgID,
		PeerType:     peerType,
		PeerID:       peerID,
		FromID:       fromID,
		Out:          out,
		RandomID:     randomID,
		Message:      text,
		MediaType:    mediaType,
		MediaJSON:    mediaJSON,
		EntitiesJSON: entitiesJSON,
		ReplyToMsgID: replyToMsgID,
		Date:         now,
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO messages (owner_id, msg_id, peer_type, peer_id, from_id, out, random_id, message, media_type, media_json, entities_json, reply_to_msg_id, date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, ownerID, msgID, peerType, peerID, fromID, out, randomID, text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, now)
	if err != nil {
		return DeliveryResult{}, err
	}

	unreadInc := int32(0)
	readOut := int32(0)
	if out {
		readOut = msgID
	} else {
		unreadInc = 1
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, top_message_id, read_outbox_max_id, unread_count, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, peer_type, peer_id) DO UPDATE SET
			top_message_id = GREATEST(dialogs.top_message_id, EXCLUDED.top_message_id),
			read_outbox_max_id = GREATEST(dialogs.read_outbox_max_id, EXCLUDED.read_outbox_max_id),
			unread_count = CASE WHEN $6 > 0 THEN dialogs.unread_count + 1 ELSE dialogs.unread_count END,
			draft_text = CASE WHEN $8 THEN '' ELSE dialogs.draft_text END,
			updated_at = EXCLUDED.updated_at
	`, ownerID, peerType, peerID, msgID, readOut, unreadInc, now, out)
	if err != nil {
		return DeliveryResult{}, err
	}

	if buildUpdate != nil {
		updBytes, err := buildUpdate(msgID, pts)
		if err != nil {
			return DeliveryResult{}, err
		}
		if len(updBytes) > 0 {
			_, err = tx.Exec(ctx, `
				INSERT INTO pts_updates (user_id, pts, update_tl, date) VALUES ($1, $2, $3, $4)
			`, ownerID, pts, updBytes, now)
			if err != nil {
				return DeliveryResult{}, err
			}
		}
	}

	return DeliveryResult{OwnerID: ownerID, Msg: row, PTS: pts}, nil
}

// SendDirectMessage persists a 1:1 (or Saved Messages) message for sender and recipient atomically.
func (s *Store) SendDirectMessage(
	ctx context.Context,
	senderID, recipientID int64,
	randomID int64,
	text, mediaType string,
	mediaJSON, entitiesJSON []byte,
	replyToMsgID int32,
	buildUpdate func(ownerID int64, msg MessageRow, pts int32) ([]byte, error),
) (senderRes DeliveryResult, recipientRes *DeliveryResult, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return DeliveryResult{}, nil, err
	}
	defer tx.Rollback(ctx)
	now := time.Now().UTC()

	senderRes, err = insertMailboxMessageTx(
		ctx, tx, senderID, PeerTypeUser, recipientID, senderID, true, randomID,
		text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, now,
		func(msgID, pts int32) ([]byte, error) {
			if buildUpdate == nil {
				return nil, nil
			}
			tmp := MessageRow{
				OwnerID: senderID, MsgID: msgID, PeerType: PeerTypeUser, PeerID: recipientID,
				FromID: senderID, Out: true, RandomID: randomID, Message: text, MediaType: mediaType,
				MediaJSON: mediaJSON, EntitiesJSON: entitiesJSON, ReplyToMsgID: replyToMsgID, Date: now,
			}
			return buildUpdate(senderID, tmp, pts)
		},
	)
	if err != nil {
		return DeliveryResult{}, nil, err
	}

	if recipientID != senderID {
		recRes, err := insertMailboxMessageTx(
			ctx, tx, recipientID, PeerTypeUser, senderID, senderID, false, randomID,
			text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, now,
			func(msgID, pts int32) ([]byte, error) {
				if buildUpdate == nil {
					return nil, nil
				}
				tmp := MessageRow{
					OwnerID: recipientID, MsgID: msgID, PeerType: PeerTypeUser, PeerID: senderID,
					FromID: senderID, Out: false, RandomID: randomID, Message: text, MediaType: mediaType,
					MediaJSON: mediaJSON, EntitiesJSON: entitiesJSON, ReplyToMsgID: replyToMsgID, Date: now,
				}
				return buildUpdate(recipientID, tmp, pts)
			},
		)
		if err != nil {
			return DeliveryResult{}, nil, err
		}
		recipientRes = &recRes
	}

	if err := tx.Commit(ctx); err != nil {
		return DeliveryResult{}, nil, err
	}
	return senderRes, recipientRes, nil
}

// SendChatMessage persists a message for every participant of a basic chat atomically.
func (s *Store) SendChatMessage(
	ctx context.Context,
	chatID, senderID int64,
	randomID int64,
	text, mediaType string,
	mediaJSON, entitiesJSON []byte,
	replyToMsgID int32,
	buildUpdate func(ownerID int64, msg MessageRow, pts int32) ([]byte, error),
) ([]DeliveryResult, error) {
	parts, err := s.GetChatParticipants(ctx, chatID)
	if err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("chat %d has no participants", chatID)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	now := time.Now().UTC()

	results := make([]DeliveryResult, 0, len(parts))
	for _, p := range parts {
		out := p.UserID == senderID
		res, err := insertMailboxMessageTx(
			ctx, tx, p.UserID, PeerTypeChat, chatID, senderID, out, randomID,
			text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, now,
			func(msgID, pts int32) ([]byte, error) {
				if buildUpdate == nil {
					return nil, nil
				}
				tmp := MessageRow{
					OwnerID: p.UserID, MsgID: msgID, PeerType: PeerTypeChat, PeerID: chatID,
					FromID: senderID, Out: out, RandomID: randomID, Message: text, MediaType: mediaType,
					MediaJSON: mediaJSON, EntitiesJSON: entitiesJSON, ReplyToMsgID: replyToMsgID, Date: now,
				}
				return buildUpdate(p.UserID, tmp, pts)
			},
		)
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return results, nil
}

const msgSelectCols = `owner_id, msg_id, peer_type, peer_id, from_id, out, random_id,
	message, media_type, media_json, entities_json, reply_to_msg_id, date, edit_date, deleted`

func scanMessage(row pgx.Row) (MessageRow, error) {
	var m MessageRow
	err := row.Scan(
		&m.OwnerID, &m.MsgID, &m.PeerType, &m.PeerID, &m.FromID, &m.Out, &m.RandomID,
		&m.Message, &m.MediaType, &m.MediaJSON, &m.EntitiesJSON, &m.ReplyToMsgID, &m.Date, &m.EditDate, &m.Deleted,
	)
	return m, err
}

func (s *Store) GetHistory(ctx context.Context, ownerID int64, peerType int16, peerID int64, offsetID, addOffset, limit, maxID, minID int32) ([]MessageRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if maxID <= 0 {
		maxID = 2147483647
	}
	upper := maxID
	if offsetID > 0 && offsetID < upper {
		upper = offsetID
	}
	off := int(addOffset)
	if off < 0 {
		off = 0
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+msgSelectCols+`
		FROM messages
		WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted
		  AND msg_id < $4 AND msg_id > $5
		ORDER BY msg_id DESC
		LIMIT $6 OFFSET $7
	`, ownerID, peerType, peerID, upper, minID, limit, off)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MessageRow
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMessagesByIDs(ctx context.Context, ownerID int64, msgIDs []int32) ([]MessageRow, error) {
	if len(msgIDs) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+msgSelectCols+` FROM messages WHERE owner_id = $1 AND NOT deleted AND msg_id = ANY($2)
	`, ownerID, msgIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MessageRow
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// DeletedPeerBatch holds message IDs deleted in a peer's own mailbox and the resulting PTS.
type DeletedPeerBatch struct {
	OwnerID int64
	MsgIDs  []int32
	PTS     int32
}

type peerKey struct {
	OwnerID  int64
	PeerType int16
	PeerID   int64
}

func recomputeDialogTopMsgTx(ctx context.Context, tx pgx.Tx, ownerID int64, peerType int16, peerID int64) error {
	_, err := tx.Exec(ctx, `
		UPDATE dialogs SET
			top_message_id = COALESCE((
				SELECT MAX(msg_id) FROM messages
				WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted
			), 0),
			updated_at = NOW()
		WHERE user_id = $1 AND peer_type = $2 AND peer_id = $3
	`, ownerID, peerType, peerID)
	return err
}

func recordPTSDeleteUpdateTx(ctx context.Context, tx pgx.Tx, ownerID int64, deletedIDs []int32) (int32, error) {
	var pts int32
	if err := tx.QueryRow(ctx, `UPDATE users SET pts = pts + 1 WHERE id = $1 RETURNING pts`, ownerID).Scan(&pts); err != nil {
		return 0, err
	}
	if len(deletedIDs) > 0 {
		if updBytes, err := tl.Marshal(&tl.UpdateDeleteMessages{
			Messages: deletedIDs,
			Pts:      pts,
			PtsCount: 1,
		}); err == nil && len(updBytes) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO pts_updates (user_id, pts, update_tl, date) VALUES ($1, $2, $3, NOW())
			`, ownerID, pts, updBytes); err != nil {
				return 0, err
			}
		}
	}
	return pts, nil
}

// EditMessage updates text for compatibility callers without entity or peer broadcast hooks.
func (s *Store) EditMessage(ctx context.Context, ownerID int64, msgID int32, newText string) (MessageRow, int32, error) {
	m, pts, _, err := s.EditMessageWithPeers(ctx, ownerID, msgID, newText, nil, nil)
	return m, pts, err
}

// EditMessageWithPeers edits a message in ownerID's mailbox and mirrors the edit to peers' mailboxes.
func (s *Store) EditMessageWithPeers(
	ctx context.Context,
	ownerID int64,
	msgID int32,
	newText string,
	entitiesJSON []byte,
	buildUpdate func(ownerID int64, msg MessageRow, pts int32) ([]byte, error),
) (MessageRow, int32, []DeliveryResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return MessageRow{}, 0, nil, err
	}
	defer tx.Rollback(ctx)
	now := time.Now().UTC()

	var m MessageRow
	if len(entitiesJSON) > 0 {
		m, err = scanMessage(tx.QueryRow(ctx, `
			UPDATE messages SET message = $3, entities_json = $4, edit_date = $5
			WHERE owner_id = $1 AND msg_id = $2 AND NOT deleted
			RETURNING `+msgSelectCols, ownerID, msgID, newText, entitiesJSON, now))
	} else {
		m, err = scanMessage(tx.QueryRow(ctx, `
			UPDATE messages SET message = $3, edit_date = $4
			WHERE owner_id = $1 AND msg_id = $2 AND NOT deleted
			RETURNING `+msgSelectCols, ownerID, msgID, newText, now))
	}
	if err != nil {
		return MessageRow{}, 0, nil, err
	}
	var pts int32
	if err := tx.QueryRow(ctx, `UPDATE users SET pts = pts + 1 WHERE id = $1 RETURNING pts`, ownerID).Scan(&pts); err != nil {
		return MessageRow{}, 0, nil, err
	}
	if buildUpdate != nil {
		if updBytes, uerr := buildUpdate(ownerID, m, pts); uerr == nil && len(updBytes) > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO pts_updates (user_id, pts, update_tl, date) VALUES ($1, $2, $3, $4)`, ownerID, pts, updBytes, now); err != nil {
				return MessageRow{}, 0, nil, err
			}
		}
	}

	var peerEdits []DeliveryResult
	if m.PeerType == PeerTypeUser && m.PeerID != ownerID && m.FromID == ownerID {
		var rows pgx.Rows
		if m.RandomID != 0 {
			if len(entitiesJSON) > 0 {
				rows, err = tx.Query(ctx, `
					UPDATE messages SET message = $5, entities_json = $6, edit_date = $7
					WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $3 AND NOT deleted
					RETURNING `+msgSelectCols, m.PeerID, PeerTypeUser, ownerID, m.RandomID, newText, entitiesJSON, now)
			} else {
				rows, err = tx.Query(ctx, `
					UPDATE messages SET message = $5, edit_date = $6
					WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $3 AND NOT deleted
					RETURNING `+msgSelectCols, m.PeerID, PeerTypeUser, ownerID, m.RandomID, newText, now)
			}
		} else {
			rows, err = tx.Query(ctx, `
				UPDATE messages SET message = $5, edit_date = $6
				WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND from_id = $3 AND date = $4 AND NOT deleted
				RETURNING `+msgSelectCols, m.PeerID, PeerTypeUser, ownerID, m.Date, newText, now)
		}
		if err == nil {
			for rows.Next() {
				if pm, serr := scanMessage(rows); serr == nil {
					peerEdits = append(peerEdits, DeliveryResult{OwnerID: pm.OwnerID, Msg: pm})
				}
			}
			rows.Close()
		}
	} else if m.PeerType == PeerTypeChat && m.FromID == ownerID {
		var rows pgx.Rows
		if m.RandomID != 0 {
			if len(entitiesJSON) > 0 {
				rows, err = tx.Query(ctx, `
					UPDATE messages SET message = $5, entities_json = $6, edit_date = $7
					WHERE owner_id <> $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $1 AND NOT deleted
					RETURNING `+msgSelectCols, ownerID, PeerTypeChat, m.PeerID, m.RandomID, newText, entitiesJSON, now)
			} else {
				rows, err = tx.Query(ctx, `
					UPDATE messages SET message = $5, edit_date = $6
					WHERE owner_id <> $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $1 AND NOT deleted
					RETURNING `+msgSelectCols, ownerID, PeerTypeChat, m.PeerID, m.RandomID, newText, now)
			}
		} else {
			rows, err = tx.Query(ctx, `
				UPDATE messages SET message = $5, edit_date = $6
				WHERE owner_id <> $1 AND peer_type = $2 AND peer_id = $3 AND from_id = $1 AND date = $4 AND NOT deleted
				RETURNING `+msgSelectCols, ownerID, PeerTypeChat, m.PeerID, m.Date, newText, now)
		}
		if err == nil {
			for rows.Next() {
				if pm, serr := scanMessage(rows); serr == nil {
					peerEdits = append(peerEdits, DeliveryResult{OwnerID: pm.OwnerID, Msg: pm})
				}
			}
			rows.Close()
		}
	}

	for i := range peerEdits {
		var pPTS int32
		if err := tx.QueryRow(ctx, `UPDATE users SET pts = pts + 1 WHERE id = $1 RETURNING pts`, peerEdits[i].OwnerID).Scan(&pPTS); err != nil {
			return MessageRow{}, 0, nil, err
		}
		peerEdits[i].PTS = pPTS
		if buildUpdate != nil {
			if updBytes, uerr := buildUpdate(peerEdits[i].OwnerID, peerEdits[i].Msg, pPTS); uerr == nil && len(updBytes) > 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO pts_updates (user_id, pts, update_tl, date) VALUES ($1, $2, $3, $4)`, peerEdits[i].OwnerID, pPTS, updBytes, now); err != nil {
					return MessageRow{}, 0, nil, err
				}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return MessageRow{}, 0, nil, err
	}
	return m, pts, peerEdits, nil
}

// DeleteMessages deletes messages from ownerID's mailbox only.
func (s *Store) DeleteMessages(ctx context.Context, ownerID int64, msgIDs []int32) (int32, error) {
	pts, _, err := s.DeleteMessagesWithRevoke(ctx, ownerID, msgIDs, false)
	return pts, err
}

// DeleteMessagesWithRevoke deletes msgIDs for ownerID and, when revoke is true, deletes
// counterpart copies in 1:1 peers or basic chat participants' mailboxes atomically.
func (s *Store) DeleteMessagesWithRevoke(ctx context.Context, ownerID int64, msgIDs []int32, revoke bool) (int32, []DeletedPeerBatch, error) {
	if len(msgIDs) == 0 {
		return 0, nil, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT `+msgSelectCols+` FROM messages
		WHERE owner_id = $1 AND msg_id = ANY($2) AND NOT deleted
	`, ownerID, msgIDs)
	if err != nil {
		return 0, nil, err
	}
	var targets []MessageRow
	for rows.Next() {
		m, serr := scanMessage(rows)
		if serr == nil {
			targets = append(targets, m)
		}
	}
	rows.Close()

	_, err = tx.Exec(ctx, `UPDATE messages SET deleted = TRUE WHERE owner_id = $1 AND msg_id = ANY($2)`, ownerID, msgIDs)
	if err != nil {
		return 0, nil, err
	}

	affectedDialogs := make(map[peerKey]bool)
	var ownerDeletedIDs []int32
	for _, m := range targets {
		ownerDeletedIDs = append(ownerDeletedIDs, m.MsgID)
		affectedDialogs[peerKey{OwnerID: ownerID, PeerType: m.PeerType, PeerID: m.PeerID}] = true
	}
	for k := range affectedDialogs {
		if err := recomputeDialogTopMsgTx(ctx, tx, k.OwnerID, k.PeerType, k.PeerID); err != nil {
			return 0, nil, err
		}
	}
	ownerPTS, err := recordPTSDeleteUpdateTx(ctx, tx, ownerID, ownerDeletedIDs)
	if err != nil {
		return 0, nil, err
	}

	var peerBatches []DeletedPeerBatch
	if revoke && len(targets) > 0 {
		peerMsgs := make(map[int64][]int32)
		peerSeen := make(map[[2]int64]bool)
		peerDialogs := make(map[peerKey]bool)

		addPeerMatch := func(r pgx.Rows) {
			defer r.Close()
			for r.Next() {
				var pOID int64
				var pMID int32
				var pPT int16
				var pPID int64
				if serr := r.Scan(&pOID, &pMID, &pPT, &pPID); serr == nil {
					key := [2]int64{pOID, int64(pMID)}
					if !peerSeen[key] {
						peerSeen[key] = true
						peerMsgs[pOID] = append(peerMsgs[pOID], pMID)
						peerDialogs[peerKey{OwnerID: pOID, PeerType: pPT, PeerID: pPID}] = true
					}
				}
			}
		}

		for _, m := range targets {
			if m.PeerType == PeerTypeUser && m.PeerID != ownerID {
				var mr pgx.Rows
				if m.RandomID != 0 {
					mr, err = tx.Query(ctx, `
						UPDATE messages SET deleted = TRUE
						WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $5 AND NOT deleted
						RETURNING owner_id, msg_id, peer_type, peer_id
					`, m.PeerID, PeerTypeUser, ownerID, m.RandomID, m.FromID)
				} else {
					mr, err = tx.Query(ctx, `
						UPDATE messages SET deleted = TRUE
						WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND from_id = $4 AND date = $5 AND message = $6 AND NOT deleted
						RETURNING owner_id, msg_id, peer_type, peer_id
					`, m.PeerID, PeerTypeUser, ownerID, m.FromID, m.Date, m.Message)
				}
				if err == nil {
					addPeerMatch(mr)
				}
			} else if m.PeerType == PeerTypeChat {
				var mr pgx.Rows
				if m.RandomID != 0 {
					mr, err = tx.Query(ctx, `
						UPDATE messages SET deleted = TRUE
						WHERE owner_id <> $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $5 AND NOT deleted
						RETURNING owner_id, msg_id, peer_type, peer_id
					`, ownerID, PeerTypeChat, m.PeerID, m.RandomID, m.FromID)
				} else {
					mr, err = tx.Query(ctx, `
						UPDATE messages SET deleted = TRUE
						WHERE owner_id <> $1 AND peer_type = $2 AND peer_id = $3 AND from_id = $4 AND date = $5 AND message = $6 AND NOT deleted
						RETURNING owner_id, msg_id, peer_type, peer_id
					`, ownerID, PeerTypeChat, m.PeerID, m.FromID, m.Date, m.Message)
				}
				if err == nil {
					addPeerMatch(mr)
				}
			}
		}

		for dk := range peerDialogs {
			if err := recomputeDialogTopMsgTx(ctx, tx, dk.OwnerID, dk.PeerType, dk.PeerID); err != nil {
				return 0, nil, err
			}
		}
		for pOID, mids := range peerMsgs {
			sort.Slice(mids, func(i, j int) bool { return mids[i] < mids[j] })
			pPTS, err := recordPTSDeleteUpdateTx(ctx, tx, pOID, mids)
			if err != nil {
				return 0, nil, err
			}
			peerBatches = append(peerBatches, DeletedPeerBatch{
				OwnerID: pOID,
				MsgIDs:  mids,
				PTS:     pPTS,
			})
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, nil, err
	}
	return ownerPTS, peerBatches, nil
}

// DeleteHistory deletes conversation history from ownerID's mailbox only.
func (s *Store) DeleteHistory(ctx context.Context, ownerID int64, peerType int16, peerID int64, maxID int32) (int32, error) {
	pts, _, _, err := s.DeleteHistoryWithRevoke(ctx, ownerID, peerType, peerID, maxID, false, true)
	return pts, err
}

// DeleteHistoryWithRevoke deletes conversation history for ownerID and, when revoke is true
// in a 1:1 DM, deletes matching history in peerID's mailbox as well.
func (s *Store) DeleteHistoryWithRevoke(ctx context.Context, ownerID int64, peerType int16, peerID int64, maxID int32, revoke, justClear bool) (int32, []int32, *DeletedPeerBatch, error) {
	if maxID <= 0 {
		maxID = 2147483647
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, nil, err
	}
	defer tx.Rollback(ctx)

	var maxDeletedDate *time.Time
	rows, err := tx.Query(ctx, `
		UPDATE messages SET deleted = TRUE
		WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND msg_id <= $4 AND NOT deleted
		RETURNING msg_id, date
	`, ownerID, peerType, peerID, maxID)
	if err != nil {
		return 0, nil, nil, err
	}
	var deletedIDs []int32
	for rows.Next() {
		var id int32
		var dt time.Time
		if serr := rows.Scan(&id, &dt); serr == nil {
			deletedIDs = append(deletedIDs, id)
			if maxDeletedDate == nil || dt.After(*maxDeletedDate) {
				cp := dt
				maxDeletedDate = &cp
			}
		}
	}
	rows.Close()

	if !justClear && maxID >= 2147483647 {
		_, err = tx.Exec(ctx, `DELETE FROM dialogs WHERE user_id = $1 AND peer_type = $2 AND peer_id = $3`, ownerID, peerType, peerID)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE dialogs SET
				unread_count = 0,
				top_message_id = COALESCE((
					SELECT MAX(msg_id) FROM messages
					WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted
				), 0),
				updated_at = NOW()
			WHERE user_id = $1 AND peer_type = $2 AND peer_id = $3
		`, ownerID, peerType, peerID)
	}
	if err != nil {
		return 0, nil, nil, err
	}

	pts, err := recordPTSDeleteUpdateTx(ctx, tx, ownerID, deletedIDs)
	if err != nil {
		return 0, nil, nil, err
	}

	var peerBatch *DeletedPeerBatch
	if revoke && peerType == PeerTypeUser && peerID != ownerID {
		var pRows pgx.Rows
		if maxID >= 2147483647 || maxDeletedDate == nil {
			pRows, err = tx.Query(ctx, `
				UPDATE messages SET deleted = TRUE
				WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted
				RETURNING msg_id
			`, peerID, PeerTypeUser, ownerID)
		} else {
			pRows, err = tx.Query(ctx, `
				UPDATE messages SET deleted = TRUE
				WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND date <= $4 AND NOT deleted
				RETURNING msg_id
			`, peerID, PeerTypeUser, ownerID, *maxDeletedDate)
		}
		if err != nil {
			return 0, nil, nil, err
		}
		var peerDeletedIDs []int32
		for pRows.Next() {
			var pid int32
			if serr := pRows.Scan(&pid); serr == nil {
				peerDeletedIDs = append(peerDeletedIDs, pid)
			}
		}
		pRows.Close()
		if len(peerDeletedIDs) > 0 {
			if err := recomputeDialogTopMsgTx(ctx, tx, peerID, PeerTypeUser, ownerID); err != nil {
				return 0, nil, nil, err
			}
			pPTS, err := recordPTSDeleteUpdateTx(ctx, tx, peerID, peerDeletedIDs)
			if err != nil {
				return 0, nil, nil, err
			}
			peerBatch = &DeletedPeerBatch{
				OwnerID: peerID,
				MsgIDs:  peerDeletedIDs,
				PTS:     pPTS,
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, nil, nil, err
	}
	return pts, deletedIDs, peerBatch, nil
}

// FindCounterpartMsgID resolves the matching msg_id in targetOwnerID's mailbox for
// a 1:1 or basic chat message identified by (ownerID, peerType, peerID, msgID).
func (s *Store) FindCounterpartMsgID(ctx context.Context, ownerID int64, peerType int16, peerID int64, msgID int32, targetOwnerID int64) int32 {
	if targetOwnerID == ownerID {
		return msgID
	}
	if peerType == PeerTypeChannel {
		return msgID
	}
	var randomID, fromID int64
	var msgDate time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT random_id, from_id, date FROM messages
		WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND msg_id = $4 AND NOT deleted
	`, ownerID, peerType, peerID, msgID).Scan(&randomID, &fromID, &msgDate)
	if err != nil {
		return 0
	}
	targetPeerID := peerID
	if peerType == PeerTypeUser {
		targetPeerID = ownerID
	}
	var targetMsgID int32
	if randomID != 0 {
		err = s.pool.QueryRow(ctx, `
			SELECT msg_id FROM messages
			WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND random_id = $4 AND from_id = $5 AND NOT deleted
			LIMIT 1
		`, targetOwnerID, peerType, targetPeerID, randomID, fromID).Scan(&targetMsgID)
	} else {
		err = s.pool.QueryRow(ctx, `
			SELECT msg_id FROM messages
			WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND from_id = $4 AND date = $5 AND NOT deleted
			LIMIT 1
		`, targetOwnerID, peerType, targetPeerID, fromID, msgDate).Scan(&targetMsgID)
	}
	if err != nil {
		return 0
	}
	return targetMsgID
}

func (s *Store) MarkHistoryRead(ctx context.Context, ownerID int64, peerType int16, peerID int64, maxID int32) (pts int32, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	if maxID <= 0 {
		maxID = 2147483647
	}
	_, err = tx.Exec(ctx, `
		UPDATE dialogs
		SET read_inbox_max_id = GREATEST(read_inbox_max_id, LEAST(top_message_id, $4)),
		    unread_count = (
		        SELECT COUNT(*) FROM messages
		        WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT out AND NOT deleted AND msg_id > $4
		    )
		WHERE user_id = $1 AND peer_type = $2 AND peer_id = $3
	`, ownerID, peerType, peerID, maxID)
	if err != nil {
		return 0, err
	}
	err = tx.QueryRow(ctx, `UPDATE users SET pts = pts + 1 WHERE id = $1 RETURNING pts`, ownerID).Scan(&pts)
	if err != nil {
		return 0, err
	}
	return pts, tx.Commit(ctx)
}

func (s *Store) GetDialogs(ctx context.Context, ownerID int64, limit int) ([]DialogRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT user_id, peer_type, peer_id, top_message_id, read_inbox_max_id, read_outbox_max_id,
		       unread_count, pinned, folder_id, draft_text, mute_until, updated_at
		FROM dialogs WHERE user_id = $1
		ORDER BY pinned DESC, updated_at DESC
		LIMIT $2
	`, ownerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DialogRow
	for rows.Next() {
		var d DialogRow
		if err := rows.Scan(&d.UserID, &d.PeerType, &d.PeerID, &d.TopMessageID, &d.ReadInboxMaxID, &d.ReadOutboxMaxID,
			&d.UnreadCount, &d.Pinned, &d.FolderID, &d.DraftText, &d.MuteUntil, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) SearchMessages(ctx context.Context, ownerID int64, peerType int16, peerID int64, q string, limit int) ([]MessageRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	pat := "%" + q + "%"
	var rows pgx.Rows
	var err error
	if peerID != 0 {
		rows, err = s.pool.Query(ctx, `
			SELECT `+msgSelectCols+` FROM messages
			WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted AND message ILIKE $4
			ORDER BY msg_id DESC LIMIT $5
		`, ownerID, peerType, peerID, pat, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT `+msgSelectCols+` FROM messages
			WHERE owner_id = $1 AND NOT deleted AND message ILIKE $2
			ORDER BY msg_id DESC LIMIT $3
		`, ownerID, pat, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MessageRow
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListPeerMessagesForSearch loads recent non-deleted messages for in-router search filtering and counting.
func (s *Store) ListPeerMessagesForSearch(ctx context.Context, ownerID int64, peerType int16, peerID int64, limit int) ([]MessageRow, error) {
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	if peerType == PeerTypeChannel && peerID != 0 {
		rows, err := s.pool.Query(ctx, `
			SELECT channel_id, msg_id, from_id, message, media_type, media_json, entities_json,
			       reply_to_msg_id, date, edit_date, deleted
			FROM channel_messages
			WHERE channel_id = $1 AND NOT deleted
			ORDER BY msg_id DESC LIMIT $2
		`, peerID, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []MessageRow
		for rows.Next() {
			var m MessageRow
			if err := rows.Scan(
				&m.PeerID, &m.MsgID, &m.FromID, &m.Message, &m.MediaType, &m.MediaJSON,
				&m.EntitiesJSON, &m.ReplyToMsgID, &m.Date, &m.EditDate, &m.Deleted,
			); err != nil {
				return nil, err
			}
			m.OwnerID = ownerID
			m.PeerType = PeerTypeChannel
			m.Out = m.FromID == ownerID
			out = append(out, m)
		}
		return out, rows.Err()
	}

	var rows pgx.Rows
	var err error
	if peerID != 0 {
		rows, err = s.pool.Query(ctx, `
			SELECT `+msgSelectCols+` FROM messages
			WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT deleted
			ORDER BY msg_id DESC LIMIT $4
		`, ownerID, peerType, peerID, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT `+msgSelectCols+` FROM messages
			WHERE owner_id = $1 AND NOT deleted
			ORDER BY date DESC, msg_id DESC LIMIT $2
		`, ownerID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MessageRow
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetPTSDifference(ctx context.Context, userID int64, fromPTS int32, limit int) ([][]byte, int32, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT pts, update_tl FROM pts_updates
		WHERE user_id = $1 AND pts > $2
		ORDER BY pts ASC LIMIT $3
	`, userID, fromPTS, limit)
	if err != nil {
		return nil, fromPTS, err
	}
	defer rows.Close()
	var out [][]byte
	lastPTS := fromPTS
	for rows.Next() {
		var p int32
		var b []byte
		if err := rows.Scan(&p, &b); err != nil {
			return nil, lastPTS, err
		}
		out = append(out, b)
		if p > lastPTS {
			lastPTS = p
		}
	}
	return out, lastPTS, rows.Err()
}

// Files & Upload Parts
type UploadPartRow struct {
	OwnerAuthKeyID int64
	FileID         int64
	FilePart       int32
	DataPath       string
	Size           int32
	IsBig          bool
	TotalParts     int32
}

type FileRow struct {
	ID             int64
	AccessHash     int64
	FileReference  []byte
	OwnerID        int64
	Kind           string
	MimeType       string
	FileName       string
	Size           int64
	MD5Checksum    string
	BlobKey        string
	Width          int32
	Height         int32
	Duration       int32
	DCID           int32
	AttributesJSON json.RawMessage
	CreatedAt      time.Time
}

func (s *Store) SaveUploadPart(ctx context.Context, r UploadPartRow) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO upload_parts (owner_auth_key_id, file_id, file_part, data_path, size, is_big, total_parts)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (owner_auth_key_id, file_id, file_part) DO UPDATE
		SET data_path = EXCLUDED.data_path, size = EXCLUDED.size, is_big = EXCLUDED.is_big, total_parts = EXCLUDED.total_parts
	`, r.OwnerAuthKeyID, r.FileID, r.FilePart, r.DataPath, r.Size, r.IsBig, r.TotalParts)
	return err
}

func (s *Store) ListUploadParts(ctx context.Context, authKeyID, fileID int64) ([]UploadPartRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT owner_auth_key_id, file_id, file_part, data_path, size, is_big, total_parts
		FROM upload_parts WHERE owner_auth_key_id = $1 AND file_id = $2
		ORDER BY file_part ASC
	`, authKeyID, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UploadPartRow
	for rows.Next() {
		var r UploadPartRow
		if err := rows.Scan(&r.OwnerAuthKeyID, &r.FileID, &r.FilePart, &r.DataPath, &r.Size, &r.IsBig, &r.TotalParts); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteUploadParts(ctx context.Context, authKeyID, fileID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM upload_parts WHERE owner_auth_key_id = $1 AND file_id = $2`, authKeyID, fileID)
	return err
}

func (s *Store) SaveFile(ctx context.Context, f FileRow) (*FileRow, error) {
	if f.ID == 0 {
		id, err := s.NextID(ctx, "file_id")
		if err != nil {
			return nil, err
		}
		f.ID = id
	}
	if f.AccessHash == 0 {
		var b [8]byte
		_, _ = rand.Read(b[:])
		f.AccessHash = int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	}
	if len(f.FileReference) == 0 {
		f.FileReference = make([]byte, 16)
		_, _ = rand.Read(f.FileReference)
	}
	if len(f.AttributesJSON) == 0 {
		f.AttributesJSON = []byte("[]")
	}
	if f.DCID == 0 {
		f.DCID = 2
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO files (id, access_hash, file_reference, owner_id, kind, mime_type, file_name, size, md5_checksum, blob_key, width, height, duration, dc_id, attributes_json)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING created_at
	`, f.ID, f.AccessHash, f.FileReference, f.OwnerID, f.Kind, f.MimeType, f.FileName, f.Size, f.MD5Checksum, f.BlobKey, f.Width, f.Height, f.Duration, f.DCID, f.AttributesJSON).Scan(&f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) GetFileByID(ctx context.Context, fileID int64) (*FileRow, error) {
	var f FileRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, file_reference, owner_id, kind, mime_type, file_name, size, md5_checksum, blob_key, width, height, duration, dc_id, attributes_json, created_at
		FROM files WHERE id = $1
	`, fileID).Scan(
		&f.ID, &f.AccessHash, &f.FileReference, &f.OwnerID, &f.Kind, &f.MimeType, &f.FileName,
		&f.Size, &f.MD5Checksum, &f.BlobKey, &f.Width, &f.Height, &f.Duration, &f.DCID, &f.AttributesJSON, &f.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &f, err
}

func (s *Store) AddUserPhoto(ctx context.Context, userID, photoID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO user_photos (user_id, photo_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, photoID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE users SET photo_id = $2 WHERE id = $1`, userID, photoID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) ListUserPhotos(ctx context.Context, userID int64) ([]*FileRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT f.id, f.access_hash, f.file_reference, f.owner_id, f.kind, f.mime_type, f.file_name,
		       f.size, f.md5_checksum, f.blob_key, f.width, f.height, f.duration, f.dc_id, f.attributes_json, f.created_at
		FROM user_photos up
		JOIN files f ON f.id = up.photo_id
		WHERE up.user_id = $1
		ORDER BY up.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*FileRow
	for rows.Next() {
		var f FileRow
		if err := rows.Scan(
			&f.ID, &f.AccessHash, &f.FileReference, &f.OwnerID, &f.Kind, &f.MimeType, &f.FileName,
			&f.Size, &f.MD5Checksum, &f.BlobKey, &f.Width, &f.Height, &f.Duration, &f.DCID, &f.AttributesJSON, &f.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, &f)
	}
	return out, rows.Err()
}

func (s *Store) DeleteUserPhotos(ctx context.Context, userID int64, photoIDs []int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_photos WHERE user_id = $1 AND photo_id = ANY($2)`, userID, photoIDs)
	return err
}
