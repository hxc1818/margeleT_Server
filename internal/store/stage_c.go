package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func randPosInt64() int64 {
	var b [8]byte
	_, _ = rand.Read(b[:])
	v := int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	if v == 0 {
		v = 1
	}
	return v
}

func randHexStr(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// --- 1:1 Phone Calls & Group Calls ---

type PhoneCallRow struct {
	ID                 int64
	AccessHash         int64
	AdminID            int64
	ParticipantID      int64
	Video              bool
	State              string
	GAHash             []byte
	GAOrB              []byte
	KeyFingerprint     int64
	PeerTagAdmin       []byte
	PeerTagParticipant []byte
	Date               time.Time
}

func (s *Store) CreatePhoneCall(ctx context.Context, adminID, participantID int64, video bool, gaHash, tagAdmin, tagPart []byte) (*PhoneCallRow, error) {
	id, err := s.NextID(ctx, "call_id")
	if err != nil {
		id = randPosInt64()
	}
	ah := randPosInt64()
	row := &PhoneCallRow{
		ID:                 id,
		AccessHash:         ah,
		AdminID:            adminID,
		ParticipantID:      participantID,
		Video:              video,
		State:              "requested",
		GAHash:             gaHash,
		PeerTagAdmin:       tagAdmin,
		PeerTagParticipant: tagPart,
		Date:               time.Now(),
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO phone_calls (id, access_hash, admin_id, participant_id, video, state, g_a_hash, peer_tag_admin, peer_tag_participant)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, row.ID, row.AccessHash, row.AdminID, row.ParticipantID, row.Video, row.State, row.GAHash, row.PeerTagAdmin, row.PeerTagParticipant)
	return row, err
}

func (s *Store) GetPhoneCall(ctx context.Context, id int64) (*PhoneCallRow, error) {
	var r PhoneCallRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, admin_id, participant_id, video, state, g_a_hash, g_a_or_b, key_fingerprint, peer_tag_admin, peer_tag_participant, date
		FROM phone_calls WHERE id = $1
	`, id).Scan(&r.ID, &r.AccessHash, &r.AdminID, &r.ParticipantID, &r.Video, &r.State, &r.GAHash, &r.GAOrB, &r.KeyFingerprint, &r.PeerTagAdmin, &r.PeerTagParticipant, &r.Date)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) UpdatePhoneCallState(ctx context.Context, id int64, state string, gOrB []byte, keyFP int64) (*PhoneCallRow, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE phone_calls
		SET state = $2,
		    g_a_or_b = CASE WHEN $3::bytea IS NOT NULL AND length($3::bytea) > 0 THEN $3 ELSE g_a_or_b END,
		    key_fingerprint = CASE WHEN $4 <> 0 THEN $4 ELSE key_fingerprint END
		WHERE id = $1
	`, id, state, gOrB, keyFP)
	if err != nil {
		return nil, err
	}
	return s.GetPhoneCall(ctx, id)
}

type GroupCallRow struct {
	ID                int64
	AccessHash        int64
	PeerType          int16
	PeerID            int64
	Title             string
	Active            bool
	RecordActive      bool
	RTMPStream        bool
	StreamKey         string
	ParticipantsCount int32
	Version           int32
	Date              time.Time
}

type GroupCallParticipantRow struct {
	CallID          int64
	PeerType        int16
	PeerID          int64
	Source          int32
	Muted           bool
	Volume          int32
	RaiseHandRating int64
	JoinedAt        time.Time
}

func (s *Store) CreateGroupCall(ctx context.Context, peerType int16, peerID int64, title string, rtmp bool) (*GroupCallRow, error) {
	id, err := s.NextID(ctx, "call_id")
	if err != nil {
		id = randPosInt64()
	}
	ah := randPosInt64()
	key := randHexStr(16)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO group_calls (id, access_hash, peer_type, peer_id, title, rtmp_stream, stream_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, id, ah, peerType, peerID, title, rtmp, key)
	if err != nil {
		return nil, err
	}
	return s.GetGroupCall(ctx, id)
}

func (s *Store) GetGroupCall(ctx context.Context, callID int64) (*GroupCallRow, error) {
	var r GroupCallRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, peer_type, peer_id, title, active, record_active, rtmp_stream, stream_key, participants_count, version, date
		FROM group_calls WHERE id = $1
	`, callID).Scan(&r.ID, &r.AccessHash, &r.PeerType, &r.PeerID, &r.Title, &r.Active, &r.RecordActive, &r.RTMPStream, &r.StreamKey, &r.ParticipantsCount, &r.Version, &r.Date)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) JoinGroupCall(ctx context.Context, callID int64, peerType int16, peerID int64, source int32, muted bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO group_call_participants (call_id, peer_type, peer_id, source, muted)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (call_id, peer_type, peer_id) DO UPDATE SET source = EXCLUDED.source, muted = EXCLUDED.muted
	`, callID, peerType, peerID, source, muted)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE group_calls SET participants_count = (SELECT COUNT(*) FROM group_call_participants WHERE call_id = $1), version = version + 1 WHERE id = $1
	`, callID)
	return err
}

func (s *Store) LeaveGroupCall(ctx context.Context, callID int64, source int32) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM group_call_participants WHERE call_id = $1 AND source = $2`, callID, source)
	if err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE group_calls SET participants_count = (SELECT COUNT(*) FROM group_call_participants WHERE call_id = $1), version = version + 1 WHERE id = $1
	`, callID)
	return nil
}

func (s *Store) ListGroupCallParticipants(ctx context.Context, callID int64) ([]GroupCallParticipantRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT call_id, peer_type, peer_id, source, muted, volume, raise_hand_rating, joined_at
		FROM group_call_participants WHERE call_id = $1 ORDER BY joined_at ASC
	`, callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GroupCallParticipantRow
	for rows.Next() {
		var p GroupCallParticipantRow
		if err := rows.Scan(&p.CallID, &p.PeerType, &p.PeerID, &p.Source, &p.Muted, &p.Volume, &p.RaiseHandRating, &p.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) UpdateGroupCallField(ctx context.Context, callID int64, setSQL string, arg any) error {
	_, err := s.pool.Exec(ctx, fmt.Sprintf(`UPDATE group_calls SET %s, version = version + 1 WHERE id = $1`, setSQL), callID, arg)
	return err
}

func (s *Store) DiscardGroupCall(ctx context.Context, callID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE group_calls SET active = FALSE, version = version + 1 WHERE id = $1`, callID)
	return err
}

func (s *Store) EditGroupCallParticipant(ctx context.Context, callID int64, peerType int16, peerID int64, muted *bool, vol *int32, raiseHand *bool) error {
	if muted != nil {
		_, _ = s.pool.Exec(ctx, `UPDATE group_call_participants SET muted = $4 WHERE call_id = $1 AND peer_type = $2 AND peer_id = $3`, callID, peerType, peerID, *muted)
	}
	if vol != nil {
		_, _ = s.pool.Exec(ctx, `UPDATE group_call_participants SET volume = $4 WHERE call_id = $1 AND peer_type = $2 AND peer_id = $3`, callID, peerType, peerID, *vol)
	}
	if raiseHand != nil {
		var rhr int64
		if *raiseHand {
			rhr = time.Now().UnixNano()
		}
		_, _ = s.pool.Exec(ctx, `UPDATE group_call_participants SET raise_hand_rating = $4 WHERE call_id = $1 AND peer_type = $2 AND peer_id = $3`, callID, peerType, peerID, rhr)
	}
	_, err := s.pool.Exec(ctx, `UPDATE group_calls SET version = version + 1 WHERE id = $1`, callID)
	return err
}

// --- Stars & Gifts Ledger ---

type StarsTransactionRow struct {
	ID          string
	UserID      int64
	PeerType    int16
	PeerID      int64
	Amount      int64
	Title       string
	Description string
	Date        time.Time
}

type StarGiftRow struct {
	ID           int64
	Title        string
	Stars        int64
	Limited      bool
	Total        int32
	Remains      int32
	StickerDocID int64
}

func (s *Store) EnsureStarsAccount(ctx context.Context, userID int64) (int64, int32, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO stars_accounts (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID)
	if err != nil {
		return 0, 0, err
	}
	var bal int64
	var nanos int32
	err = s.pool.QueryRow(ctx, `SELECT balance, nanos FROM stars_accounts WHERE user_id = $1`, userID).Scan(&bal, &nanos)
	return bal, nanos, err
}

func (s *Store) AddStarsTransaction(ctx context.Context, userID int64, peerType int16, peerID int64, delta int64, title, desc string) (int64, string, error) {
	if _, _, err := s.EnsureStarsAccount(ctx, userID); err != nil {
		return 0, "", err
	}
	txID := "stx_" + randHexStr(8)
	var newBal int64
	err := s.pool.QueryRow(ctx, `
		UPDATE stars_accounts SET balance = GREATEST(0, balance + $2), updated_at = NOW()
		WHERE user_id = $1 RETURNING balance
	`, userID, delta).Scan(&newBal)
	if err != nil {
		return 0, "", err
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, txID, userID, peerType, peerID, delta, title, desc)
	return newBal, txID, nil
}

func (s *Store) ListStarsTransactions(ctx context.Context, userID int64, limit int) ([]StarsTransactionRow, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, peer_type, peer_id, amount, title, description, date
		FROM stars_transactions WHERE user_id = $1 ORDER BY date DESC LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StarsTransactionRow
	for rows.Next() {
		var r StarsTransactionRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.PeerType, &r.PeerID, &r.Amount, &r.Title, &r.Description, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListStarGifts(ctx context.Context) ([]StarGiftRow, error) {
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO star_gifts (id, title, stars, limited, total, remains, sticker_doc_id)
		VALUES (5001, 'Delicious Cake', 50, false, 0, 0, 0),
		       (5002, 'Green Star', 100, true, 1000, 999, 0),
		       (5003, 'Blue Diamond', 500, true, 500, 500, 0)
		ON CONFLICT DO NOTHING
	`)
	rows, err := s.pool.Query(ctx, `SELECT id, title, stars, limited, total, remains, sticker_doc_id FROM star_gifts ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StarGiftRow
	for rows.Next() {
		var g StarGiftRow
		if err := rows.Scan(&g.ID, &g.Title, &g.Stars, &g.Limited, &g.Total, &g.Remains, &g.StickerDocID); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// --- Wallet & TON Ledger ---

type WalletRow struct {
	UserID        int64
	Address       string
	PublicKey     []byte
	BalanceNano   int64
	BackupEnabled bool
}

type WalletTxRow struct {
	ID         string
	UserID     int64
	ToAddress  string
	AmountNano int64
	Comment    string
	MsgHash    string
	Date       time.Time
}

func crc16CCITT(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// FormatTONAddress returns a valid 48-character base64url non-bounceable TON address
// (tag 0x51, workchain 0x00, deterministic 32-byte hash, CRC16-CCITT checksum).
func FormatTONAddress(userID int64) string {
	var raw [36]byte
	raw[0] = 0x51 // non-bounceable user-friendly flag ("UQ...")
	raw[1] = 0x00 // workchain 0
	h := sha256.Sum256([]byte(fmt.Sprintf("margelet-wallet:%d", userID)))
	copy(raw[2:34], h[:])
	crc := crc16CCITT(raw[:34])
	binary.BigEndian.PutUint16(raw[34:36], crc)
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

// FormatTONPublicKey returns a deterministic valid 32-byte Ed25519 public key for userID.
func FormatTONPublicKey(userID int64) []byte {
	seed := sha256.Sum256([]byte(fmt.Sprintf("margelet-wallet-ed25519:%d", userID)))
	priv := ed25519.NewKeyFromSeed(seed[:])
	pub := priv.Public().(ed25519.PublicKey)
	out := make([]byte, len(pub))
	copy(out, pub)
	return out
}

func isAllZero(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

func (s *Store) EnsureWallet(ctx context.Context, userID int64) (*WalletRow, error) {
	addr := FormatTONAddress(userID)
	pub := FormatTONPublicKey(userID)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO wallets (user_id, address, public_key) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING
	`, userID, addr, pub)
	if err != nil {
		return nil, err
	}
	var w WalletRow
	err = s.pool.QueryRow(ctx, `
		SELECT user_id, address, public_key, balance_nano, backup_enabled FROM wallets WHERE user_id = $1
	`, userID).Scan(&w.UserID, &w.Address, &w.PublicKey, &w.BalanceNano, &w.BackupEnabled)
	if err == nil && (len(w.Address) != 48 || isAllZero(w.PublicKey)) {
		// Auto-upgrade legacy non-CRC16 addresses and zero placeholder pubkeys.
		_, _ = s.pool.Exec(ctx, `UPDATE wallets SET address = $2, public_key = $3 WHERE user_id = $1`, userID, addr, pub)
		w.Address = addr
		w.PublicKey = pub
	}
	return &w, err
}

func (s *Store) GetWalletByAddress(ctx context.Context, addr string) (*WalletRow, error) {
	var w WalletRow
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, address, public_key, balance_nano, backup_enabled FROM wallets WHERE address = $1
	`, addr).Scan(&w.UserID, &w.Address, &w.PublicKey, &w.BalanceNano, &w.BackupEnabled)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Store) AddWalletTransfer(ctx context.Context, userID int64, toAddr string, amountNano int64, comment string) (*WalletTxRow, error) {
	if _, err := s.EnsureWallet(ctx, userID); err != nil {
		return nil, err
	}
	txID := "wtx_" + randHexStr(8)
	hash := randHexStr(16)
	_, err := s.pool.Exec(ctx, `UPDATE wallets SET balance_nano = GREATEST(0, balance_nano - $2) WHERE user_id = $1`, userID, amountNano)
	if err != nil {
		return nil, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO wallet_transactions (id, user_id, to_address, amount_nano, comment, msg_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, txID, userID, toAddr, -amountNano, comment, hash)
	return &WalletTxRow{ID: txID, UserID: userID, ToAddress: toAddr, AmountNano: -amountNano, Comment: comment, MsgHash: hash, Date: time.Now()}, err
}

func (s *Store) ListWalletTransactions(ctx context.Context, userID int64, limit int) ([]WalletTxRow, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, to_address, amount_nano, comment, msg_hash, date
		FROM wallet_transactions WHERE user_id = $1 ORDER BY date DESC LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WalletTxRow
	for rows.Next() {
		var r WalletTxRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.ToAddress, &r.AmountNano, &r.Comment, &r.MsgHash, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- AI Compose Tones ---

type AIToneRow struct {
	ID        int64
	UserID    int64
	Title     string
	Prompt    string
	Saved     bool
	CreatedAt time.Time
}

func (s *Store) CreateAITone(ctx context.Context, userID int64, title, prompt string) (*AIToneRow, error) {
	id := randPosInt64()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO ai_tones (id, user_id, title, prompt, saved) VALUES ($1, $2, $3, $4, TRUE)
	`, id, userID, title, prompt)
	if err != nil {
		return nil, err
	}
	return &AIToneRow{ID: id, UserID: userID, Title: title, Prompt: prompt, Saved: true, CreatedAt: time.Now()}, nil
}

func (s *Store) ListAITones(ctx context.Context, userID int64) ([]AIToneRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, user_id, title, prompt, saved, created_at FROM ai_tones WHERE user_id = $1 ORDER BY id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AIToneRow
	for rows.Next() {
		var r AIToneRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.Title, &r.Prompt, &r.Saved, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteAITone(ctx context.Context, userID, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM ai_tones WHERE user_id = $1 AND id = $2`, userID, id)
	return err
}

// --- Bots & Bot API Ecosystem ---

type BotRow struct {
	UserID       int64
	OwnerID      int64
	Token        string
	Description  string
	About        string
	CommandsJSON json.RawMessage
	WebhookURL   string
	CreatedAt    time.Time
}

type BotUpdateRow struct {
	UpdateID    int64
	BotUserID   int64
	PayloadJSON json.RawMessage
	CreatedAt   time.Time
}

func (s *Store) CreateBotUser(ctx context.Context, ownerID int64, name, username string) (*UserRow, *BotRow, error) {
	phone := fmt.Sprintf("+999%09d", randPosInt64()%1000000000)
	u, err := s.CreateUser(ctx, phone, name, "")
	if err != nil {
		return nil, nil, err
	}
	_, _ = s.pool.Exec(ctx, `UPDATE users SET is_bot = TRUE, username = $2 WHERE id = $1`, u.ID, username)
	u, _ = s.GetUserByID(ctx, u.ID)
	tok := fmt.Sprintf("%d:%s", u.ID, randHexStr(16))
	_, err = s.pool.Exec(ctx, `
		INSERT INTO bots (user_id, owner_id, token) VALUES ($1, $2, $3)
	`, u.ID, ownerID, tok)
	if err != nil {
		return nil, nil, err
	}
	b, _ := s.GetBotByUserID(ctx, u.ID)
	return u, b, nil
}

func (s *Store) GetBotByUserID(ctx context.Context, userID int64) (*BotRow, error) {
	var b BotRow
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, owner_id, token, description, about, commands_json, webhook_url, created_at
		FROM bots WHERE user_id = $1
	`, userID).Scan(&b.UserID, &b.OwnerID, &b.Token, &b.Description, &b.About, &b.CommandsJSON, &b.WebhookURL, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &b, err
}

func (s *Store) ListAdminedBots(ctx context.Context, ownerID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT user_id FROM bots WHERE owner_id = $1 ORDER BY created_at ASC`, ownerID)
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

func (s *Store) SetBotCommands(ctx context.Context, botUserID int64, cmds any) error {
	b, _ := json.Marshal(cmds)
	_, err := s.pool.Exec(ctx, `UPDATE bots SET commands_json = $2 WHERE user_id = $1`, botUserID, b)
	return err
}

func (s *Store) SetBotWebhook(ctx context.Context, botUserID int64, url string) error {
	_, err := s.pool.Exec(ctx, `UPDATE bots SET webhook_url = $2 WHERE user_id = $1`, botUserID, url)
	return err
}

func (s *Store) EnqueueBotUpdate(ctx context.Context, botUserID int64, payload any) (int64, error) {
	b, _ := json.Marshal(payload)
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO bot_updates (bot_user_id, payload_json) VALUES ($1, $2) RETURNING update_id
	`, botUserID, b).Scan(&id)
	return id, err
}

func (s *Store) ListBotUpdates(ctx context.Context, botUserID int64, offset int64, limit int) ([]BotUpdateRow, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT update_id, bot_user_id, payload_json, created_at
		FROM bot_updates WHERE bot_user_id = $1 AND update_id >= $2 ORDER BY update_id ASC LIMIT $3
	`, botUserID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BotUpdateRow
	for rows.Next() {
		var u BotUpdateRow
		if err := rows.Scan(&u.UpdateID, &u.BotUserID, &u.PayloadJSON, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// --- SMS Jobs ---

type SMSJobRow struct {
	JobID     string
	UserID    int64
	Phone     string
	Text      string
	Status    string
	CreatedAt time.Time
}

func (s *Store) GetNextSMSJob(ctx context.Context, userID int64, jobID string) (*SMSJobRow, error) {
	var j SMSJobRow
	err := s.pool.QueryRow(ctx, `
		SELECT job_id, user_id, phone, text, status, created_at FROM sms_jobs WHERE job_id = $1
	`, jobID).Scan(&j.JobID, &j.UserID, &j.Phone, &j.Text, &j.Status, &j.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return &SMSJobRow{JobID: jobID, UserID: userID, Phone: "+15550000000", Text: "Your MargeleT code is 12345", Status: "pending", CreatedAt: time.Now()}, nil
	}
	return &j, err
}

func (s *Store) FinishSMSJob(ctx context.Context, jobID, status string) error {
	_, err := s.pool.Exec(ctx, `UPDATE sms_jobs SET status = $2 WHERE job_id = $1`, jobID, status)
	return err
}
