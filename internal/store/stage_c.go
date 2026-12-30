package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrInvalidAmount        = errors.New("invalid amount")
	ErrGiftNotFound         = errors.New("gift not found")
	ErrGiftSoldOut          = errors.New("gift sold out")
	ErrForbidden            = errors.New("forbidden")
	ErrGiftAlreadyUpgraded  = errors.New("gift already upgraded")
	ErrGiftAlreadyConverted = errors.New("gift already converted")
	ErrGiftCodeInvalid      = errors.New("gift code invalid")
	ErrGiftCodeUsed         = errors.New("gift code already used")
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
	ID                      int64
	AccessHash              int64
	AdminID                 int64
	ParticipantID           int64
	Video                   bool
	State                   string
	GAHash                  []byte
	GAOrB                   []byte
	GB                      []byte
	KeyFingerprint          int64
	PeerTagAdmin            []byte
	PeerTagParticipant      []byte
	AdminProtocolJSON       []byte
	ParticipantProtocolJSON []byte
	Date                    time.Time
}

func (s *Store) CreatePhoneCall(ctx context.Context, adminID, participantID int64, video bool, gaHash, tagAdmin, tagPart []byte) (*PhoneCallRow, error) {
	return s.CreatePhoneCallWithProtocol(ctx, adminID, participantID, video, gaHash, tagAdmin, tagPart, nil)
}

func (s *Store) CreatePhoneCallWithProtocol(ctx context.Context, adminID, participantID int64, video bool, gaHash, tagAdmin, tagPart, adminProtoJSON []byte) (*PhoneCallRow, error) {
	id, err := s.NextID(ctx, "call_id")
	if err != nil {
		id = randPosInt64()
	}
	ah := randPosInt64()
	if len(adminProtoJSON) == 0 {
		adminProtoJSON = []byte("{}")
	}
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
		AdminProtocolJSON:  adminProtoJSON,
		Date:               time.Now(),
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO phone_calls (id, access_hash, admin_id, participant_id, video, state, g_a_hash, peer_tag_admin, peer_tag_participant, admin_protocol_json)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb)
	`, row.ID, row.AccessHash, row.AdminID, row.ParticipantID, row.Video, row.State, row.GAHash, row.PeerTagAdmin, row.PeerTagParticipant, string(adminProtoJSON))
	return row, err
}

func (s *Store) GetPhoneCall(ctx context.Context, id int64) (*PhoneCallRow, error) {
	var r PhoneCallRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, admin_id, participant_id, video, state, g_a_hash,
		       COALESCE(g_a_or_b, ''::bytea), COALESCE(g_b, ''::bytea),
		       key_fingerprint, peer_tag_admin, peer_tag_participant,
		       COALESCE(admin_protocol_json, '{}'::jsonb), COALESCE(participant_protocol_json, '{}'::jsonb), date
		FROM phone_calls WHERE id = $1
	`, id).Scan(
		&r.ID, &r.AccessHash, &r.AdminID, &r.ParticipantID, &r.Video, &r.State,
		&r.GAHash, &r.GAOrB, &r.GB, &r.KeyFingerprint, &r.PeerTagAdmin, &r.PeerTagParticipant,
		&r.AdminProtocolJSON, &r.ParticipantProtocolJSON, &r.Date,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) AcceptPhoneCall(ctx context.Context, id int64, gb, participantProtoJSON []byte) (*PhoneCallRow, error) {
	if len(participantProtoJSON) == 0 {
		participantProtoJSON = []byte("{}")
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE phone_calls
		SET state = 'accepted',
		    g_b = CASE WHEN $2::bytea IS NOT NULL AND length($2::bytea) > 0 THEN $2 ELSE g_b END,
		    participant_protocol_json = $3::jsonb
		WHERE id = $1
	`, id, gb, string(participantProtoJSON))
	if err != nil {
		return nil, err
	}
	return s.GetPhoneCall(ctx, id)
}

func (s *Store) ConfirmPhoneCall(ctx context.Context, id int64, ga []byte, keyFP int64, adminProtoJSON []byte) (*PhoneCallRow, error) {
	protoStr := string(adminProtoJSON)
	if len(adminProtoJSON) == 0 {
		protoStr = ""
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE phone_calls
		SET state = 'active',
		    g_a_or_b = CASE WHEN $2::bytea IS NOT NULL AND length($2::bytea) > 0 THEN $2 ELSE g_a_or_b END,
		    key_fingerprint = CASE WHEN $3 <> 0 THEN $3 ELSE key_fingerprint END,
		    admin_protocol_json = CASE WHEN $4 <> '' THEN $4::jsonb ELSE admin_protocol_json END
		WHERE id = $1
	`, id, ga, keyFP, protoStr)
	if err != nil {
		return nil, err
	}
	return s.GetPhoneCall(ctx, id)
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
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, "", err
	}
	defer tx.Rollback(ctx)

	var newBal int64
	if delta < 0 {
		need := -delta
		err = tx.QueryRow(ctx, `
			UPDATE stars_accounts SET balance = balance - $2, updated_at = NOW()
			WHERE user_id = $1 AND balance >= $2 RETURNING balance
		`, userID, need).Scan(&newBal)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", ErrInsufficientFunds
		}
	} else {
		err = tx.QueryRow(ctx, `
			UPDATE stars_accounts SET balance = balance + $2, updated_at = NOW()
			WHERE user_id = $1 RETURNING balance
		`, userID, delta).Scan(&newBal)
	}
	if err != nil {
		return 0, "", err
	}
	txID := "stx_" + randHexStr(8)
	if _, err := tx.Exec(ctx, `
		INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, txID, userID, peerType, peerID, delta, title, desc); err != nil {
		return 0, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, "", err
	}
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

func (s *Store) ensureStarGiftsSeeded(ctx context.Context) {
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO star_gifts (id, title, stars, limited, total, remains, sticker_doc_id)
		VALUES (5001, 'Delicious Cake', 50, false, 0, 0, 0),
		       (5002, 'Green Star', 100, true, 1000, 999, 0),
		       (5003, 'Blue Diamond', 500, true, 500, 500, 0),
		       (5004, 'Red Heart', 15, false, 0, 0, 0),
		       (5005, 'Teddy Bear', 25, false, 0, 0, 0),
		       (5006, 'Ruby Rose', 250, true, 2000, 1995, 0),
		       (5007, 'Golden Trophy', 1000, true, 250, 250, 0),
		       (5008, 'Cosmic Crown', 2500, true, 100, 100, 0),
		       (5009, 'Surprise Box', 25, false, 0, 0, 0),
		       (5010, 'Flower Bouquet', 50, false, 0, 0, 0),
		       (5011, 'Space Rocket', 50, false, 0, 0, 0),
		       (5012, 'Champagne Bottle', 50, false, 0, 0, 0),
		       (5013, 'Diamond Ring', 100, false, 0, 0, 0),
		       (5014, 'Crystal Ball', 250, true, 2000, 1980, 0),
		       (5015, 'Magic Wand', 150, false, 0, 0, 0),
		       (5016, 'Party Popper', 50, false, 0, 0, 0),
		       (5017, 'Sweet Lollipop', 15, false, 0, 0, 0),
		       (5018, 'Eternal Flame', 100, false, 0, 0, 0),
		       (5019, 'Mystic Unicorn', 1000, true, 1000, 998, 0),
		       (5020, 'Sparkling Heart', 50, false, 0, 0, 0)
		ON CONFLICT DO NOTHING
	`)
}

func (s *Store) ListStarGifts(ctx context.Context) ([]StarGiftRow, error) {
	s.ensureStarGiftsSeeded(ctx)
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

func (s *Store) GetStarGiftByID(ctx context.Context, giftID int64) (*StarGiftRow, error) {
	s.ensureStarGiftsSeeded(ctx)
	var g StarGiftRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, stars, limited, total, remains, sticker_doc_id
		FROM star_gifts WHERE id = $1
	`, giftID).Scan(&g.ID, &g.Title, &g.Stars, &g.Limited, &g.Total, &g.Remains, &g.StickerDocID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGiftNotFound
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// --- Wallet & TON Ledger ---

type WalletRow struct {
	UserID           int64
	Address          string
	PublicKey        []byte
	BalanceNano      int64
	BackupEnabled    bool
	Seqno            int32
	CardStickersJSON json.RawMessage
	Mnemonic         string
	AnchorPublicKey  []byte
}

type WalletTxRow struct {
	ID          string
	UserID      int64
	FromAddress string
	ToAddress   string
	FromUserID  int64
	ToUserID    int64
	AmountNano  int64
	FeeNano     int64
	Incoming    bool
	Comment     string
	MsgHash     string
	LT          int64
	Date        time.Time
}

func (s *Store) EnsureWallet(ctx context.Context, userID int64) (*WalletRow, error) {
	mnemonic := DeterministicRotationMnemonic12(userID)
	_, pub, _, err := DeriveRotationHalfKey(mnemonic)
	if err != nil {
		return nil, err
	}
	addr, _, err := DeriveWalletRev00Address(pub)
	if err != nil {
		return nil, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO wallets (user_id, address, public_key, backup_enabled, mnemonic, anchor_public_key)
		VALUES ($1, $2, $3, TRUE, $4, $5)
		ON CONFLICT DO NOTHING
	`, userID, addr, []byte(pub), mnemonic, []byte(pub))
	if err != nil {
		return nil, err
	}
	var w WalletRow
	err = s.pool.QueryRow(ctx, `
		SELECT user_id, address, public_key, balance_nano, backup_enabled, seqno, card_stickers_json, mnemonic, anchor_public_key
		FROM wallets WHERE user_id = $1
	`, userID).Scan(&w.UserID, &w.Address, &w.PublicKey, &w.BalanceNano, &w.BackupEnabled, &w.Seqno, &w.CardStickersJSON, &w.Mnemonic, &w.AnchorPublicKey)
	if err == nil && (len(w.Address) != 48 || isAllZero(w.PublicKey) || (w.Mnemonic == "" && len(w.AnchorPublicKey) != 32)) {
		// Auto-upgrade legacy wallets (pre-0005 or non-CRC16 placeholders) to valid rev00 Rotation keys while preserving balance & seqno.
		_, _ = s.pool.Exec(ctx, `
			UPDATE wallets
			SET address = $2, public_key = $3, backup_enabled = TRUE, mnemonic = $4, anchor_public_key = $5
			WHERE user_id = $1
		`, userID, addr, []byte(pub), mnemonic, []byte(pub))
		w.Address = addr
		w.PublicKey = []byte(pub)
		w.BackupEnabled = true
		w.Mnemonic = mnemonic
		w.AnchorPublicKey = []byte(pub)
	}
	return &w, err
}

func (s *Store) GetWalletByAddress(ctx context.Context, addr string) (*WalletRow, error) {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return nil, pgx.ErrNoRows
	}
	_, uq, ok := NormalizeTONAddress(trimmed)
	lookup := trimmed
	if ok && uq != "" {
		lookup = uq
	}
	var w WalletRow
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, address, public_key, balance_nano, backup_enabled, seqno, card_stickers_json, mnemonic, anchor_public_key
		FROM wallets WHERE address = $1 OR address = $2
	`, lookup, trimmed).Scan(&w.UserID, &w.Address, &w.PublicKey, &w.BalanceNano, &w.BackupEnabled, &w.Seqno, &w.CardStickersJSON, &w.Mnemonic, &w.AnchorPublicKey)
	if err != nil {
		return nil, err
	}
	if w.Mnemonic == "" && len(w.AnchorPublicKey) != 32 {
		return s.EnsureWallet(ctx, w.UserID)
	}
	return &w, nil
}

// ReplaceWallet switches userID's wallet metadata to a new or imported wallet while preserving balance.
func (s *Store) ReplaceWallet(ctx context.Context, userID int64, address string, pubKey, anchorPubKey []byte, mnemonic string, backupEnabled bool) (*WalletRow, error) {
	if _, err := s.EnsureWallet(ctx, userID); err != nil {
		return nil, err
	}
	if _, err := s.pool.Exec(ctx, `
		UPDATE wallets
		SET address = $2, public_key = $3, anchor_public_key = $4, mnemonic = $5, backup_enabled = $6, seqno = 0
		WHERE user_id = $1
	`, userID, address, pubKey, anchorPubKey, mnemonic, backupEnabled); err != nil {
		return nil, err
	}
	return s.EnsureWallet(ctx, userID)
}

// UpdateWalletBackup stores the combined recovery mnemonic (and optional rotated public key) and updates backup_enabled.
func (s *Store) UpdateWalletBackup(ctx context.Context, userID int64, mnemonic string, newPubKey []byte, enabled bool) (*WalletRow, error) {
	if _, err := s.EnsureWallet(ctx, userID); err != nil {
		return nil, err
	}
	if len(newPubKey) > 0 {
		if _, err := s.pool.Exec(ctx, `
			UPDATE wallets
			SET backup_enabled = $2, mnemonic = $3, public_key = $4
			WHERE user_id = $1
		`, userID, enabled, mnemonic, newPubKey); err != nil {
			return nil, err
		}
	} else {
		if _, err := s.pool.Exec(ctx, `
			UPDATE wallets
			SET backup_enabled = $2, mnemonic = $3
			WHERE user_id = $1
		`, userID, enabled, mnemonic); err != nil {
			return nil, err
		}
	}
	return s.EnsureWallet(ctx, userID)
}

func (s *Store) SetWalletCardStickers(ctx context.Context, userID int64, stickersJSON json.RawMessage) error {
	if _, err := s.EnsureWallet(ctx, userID); err != nil {
		return err
	}
	if len(stickersJSON) == 0 {
		stickersJSON = json.RawMessage(`[]`)
	}
	_, err := s.pool.Exec(ctx, `UPDATE wallets SET card_stickers_json = $2 WHERE user_id = $1`, userID, stickersJSON)
	return err
}

func (s *Store) AddWalletTransfer(ctx context.Context, userID int64, toAddr string, amountNano int64, comment string) (*WalletTxRow, error) {
	return s.TransferWalletByAddress(ctx, userID, toAddr, amountNano, 5000000, comment, "")
}

func (s *Store) ListWalletTransactions(ctx context.Context, userID int64, limit int) ([]WalletTxRow, error) {
	return s.ListWalletTransactionsFiltered(ctx, userID, true, true, limit)
}

func (s *Store) ListWalletTransactionsFiltered(ctx context.Context, userID int64, inbound, outbound bool, limit int) ([]WalletTxRow, error) {
	if limit <= 0 {
		limit = 20
	}
	if !inbound && !outbound {
		inbound, outbound = true, true
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, from_address, to_address, from_user_id, to_user_id,
		       amount_nano, fee_nano, incoming, comment, msg_hash, lt, date
		FROM wallet_transactions
		WHERE user_id = $1
		  AND (($2 AND (incoming OR amount_nano > 0)) OR ($3 AND (NOT incoming AND amount_nano <= 0)))
		ORDER BY date DESC, lt DESC LIMIT $4
	`, userID, inbound, outbound, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WalletTxRow
	for rows.Next() {
		var r WalletTxRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.FromAddress, &r.ToAddress, &r.FromUserID, &r.ToUserID, &r.AmountNano, &r.FeeNano, &r.Incoming, &r.Comment, &r.MsgHash, &r.LT, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListWalletTransactionsByIDs(ctx context.Context, userID int64, ids []string) ([]WalletTxRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, from_address, to_address, from_user_id, to_user_id,
		       amount_nano, fee_nano, incoming, comment, msg_hash, lt, date
		FROM wallet_transactions
		WHERE user_id = $1 AND id = ANY($2)
		ORDER BY date DESC, lt DESC
	`, userID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WalletTxRow
	for rows.Next() {
		var r WalletTxRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.FromAddress, &r.ToAddress, &r.FromUserID, &r.ToUserID, &r.AmountNano, &r.FeeNano, &r.Incoming, &r.Comment, &r.MsgHash, &r.LT, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListWalletTransactionsByMsgHash(ctx context.Context, hashes []string) ([]WalletTxRow, error) {
	if len(hashes) == 0 {
		return nil, nil
	}
	seen := make(map[string]bool, len(hashes)*3)
	var expanded []string
	addVariant := func(v string) {
		if v != "" && !seen[v] {
			seen[v] = true
			expanded = append(expanded, v)
		}
	}
	for _, h := range hashes {
		t := strings.TrimSpace(h)
		if t == "" {
			continue
		}
		addVariant(t)
		if len(t) == 64 {
			if raw, err := hex.DecodeString(t); err == nil {
				addVariant(base64.StdEncoding.EncodeToString(raw))
				addVariant(base64.RawURLEncoding.EncodeToString(raw))
			}
		} else {
			for _, dec := range []func(string) ([]byte, error){
				base64.StdEncoding.DecodeString,
				base64.RawStdEncoding.DecodeString,
				base64.URLEncoding.DecodeString,
				base64.RawURLEncoding.DecodeString,
			} {
				if raw, err := dec(t); err == nil && len(raw) > 0 {
					addVariant(hex.EncodeToString(raw))
					addVariant(base64.StdEncoding.EncodeToString(raw))
					break
				}
			}
		}
	}
	if len(expanded) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, from_address, to_address, from_user_id, to_user_id,
		       amount_nano, fee_nano, incoming, comment, msg_hash, lt, date
		FROM wallet_transactions
		WHERE msg_hash = ANY($1)
		ORDER BY date DESC, lt DESC
	`, expanded)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WalletTxRow
	for rows.Next() {
		var r WalletTxRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.FromAddress, &r.ToAddress, &r.FromUserID, &r.ToUserID, &r.AmountNano, &r.FeeNano, &r.Incoming, &r.Comment, &r.MsgHash, &r.LT, &r.Date); err != nil {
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
