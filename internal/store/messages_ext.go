package store

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Reactions
func (s *Store) SetReaction(ctx context.Context, peerType int16, peerID int64, msgID int32, userID int64, reaction string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `DELETE FROM message_reactions WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3 AND user_id = $4`,
		peerType, peerID, msgID, userID)
	if err != nil {
		return err
	}
	if reaction != "" {
		_, err = tx.Exec(ctx, `
			INSERT INTO message_reactions (peer_type, peer_id, msg_id, user_id, reaction)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING
		`, peerType, peerID, msgID, userID, reaction)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

type ReactionCountRow struct {
	Reaction string
	Count    int32
	Chosen   bool
}

func (s *Store) GetMessageReactions(ctx context.Context, peerType int16, peerID int64, msgID int32, viewerID int64) ([]ReactionCountRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT reaction, COUNT(*)::int, BOOL_OR(user_id = $4)
		FROM message_reactions
		WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3
		GROUP BY reaction
		ORDER BY COUNT(*) DESC
	`, peerType, peerID, msgID, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReactionCountRow
	for rows.Next() {
		var r ReactionCountRow
		if err := rows.Scan(&r.Reaction, &r.Count, &r.Chosen); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Chat Invites
type ChatInviteRow struct {
	Link          string
	PeerType      int16
	PeerID        int64
	AdminID       int64
	Title         string
	ExpireDate    *time.Time
	UsageLimit    int32
	UsageCount    int32
	RequestNeeded bool
	Revoked       bool
	Permanent     bool
	CreatedAt     time.Time
}

func (s *Store) CreateChatInvite(ctx context.Context, link string, peerType int16, peerID, adminID int64, title string, expireDate *time.Time, usageLimit int32, reqNeeded, permanent bool) (*ChatInviteRow, error) {
	var r ChatInviteRow
	err := s.pool.QueryRow(ctx, `
		INSERT INTO chat_invites (link, peer_type, peer_id, admin_id, title, expire_date, usage_limit, request_needed, permanent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING link, peer_type, peer_id, admin_id, title, expire_date, usage_limit, usage_count, request_needed, revoked, permanent, created_at
	`, link, peerType, peerID, adminID, title, expireDate, usageLimit, reqNeeded, permanent).Scan(
		&r.Link, &r.PeerType, &r.PeerID, &r.AdminID, &r.Title, &r.ExpireDate, &r.UsageLimit, &r.UsageCount, &r.RequestNeeded, &r.Revoked, &r.Permanent, &r.CreatedAt,
	)
	return &r, err
}

func (s *Store) GetChatInvite(ctx context.Context, link string) (*ChatInviteRow, error) {
	var r ChatInviteRow
	err := s.pool.QueryRow(ctx, `
		SELECT link, peer_type, peer_id, admin_id, title, expire_date, usage_limit, usage_count, request_needed, revoked, permanent, created_at
		FROM chat_invites WHERE link = $1
	`, link).Scan(&r.Link, &r.PeerType, &r.PeerID, &r.AdminID, &r.Title, &r.ExpireDate, &r.UsageLimit, &r.UsageCount, &r.RequestNeeded, &r.Revoked, &r.Permanent, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) ListChatInvites(ctx context.Context, peerType int16, peerID int64, revoked bool) ([]ChatInviteRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT link, peer_type, peer_id, admin_id, title, expire_date, usage_limit, usage_count, request_needed, revoked, permanent, created_at
		FROM chat_invites WHERE peer_type = $1 AND peer_id = $2 AND revoked = $3 ORDER BY created_at DESC
	`, peerType, peerID, revoked)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatInviteRow
	for rows.Next() {
		var r ChatInviteRow
		if err := rows.Scan(&r.Link, &r.PeerType, &r.PeerID, &r.AdminID, &r.Title, &r.ExpireDate, &r.UsageLimit, &r.UsageCount, &r.RequestNeeded, &r.Revoked, &r.Permanent, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) RevokeChatInvite(ctx context.Context, link string) (*ChatInviteRow, error) {
	var r ChatInviteRow
	err := s.pool.QueryRow(ctx, `
		UPDATE chat_invites SET revoked = TRUE WHERE link = $1
		RETURNING link, peer_type, peer_id, admin_id, title, expire_date, usage_limit, usage_count, request_needed, revoked, permanent, created_at
	`, link).Scan(&r.Link, &r.PeerType, &r.PeerID, &r.AdminID, &r.Title, &r.ExpireDate, &r.UsageLimit, &r.UsageCount, &r.RequestNeeded, &r.Revoked, &r.Permanent, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) DeleteChatInvite(ctx context.Context, link string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM chat_invites WHERE link = $1`, link)
	return err
}

// Dialog Filters
type DialogFilterRow struct {
	UserID    int64
	FilterID  int32
	Title     string
	DataJSON  json.RawMessage
	SortOrder int32
}

func (s *Store) UpsertDialogFilter(ctx context.Context, userID int64, filterID int32, title string, data any) error {
	b, _ := json.Marshal(data)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO dialog_filters (user_id, filter_id, title, data_json)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, filter_id) DO UPDATE SET title = EXCLUDED.title, data_json = EXCLUDED.data_json
	`, userID, filterID, title, b)
	return err
}

func (s *Store) DeleteDialogFilter(ctx context.Context, userID int64, filterID int32) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM dialog_filters WHERE user_id = $1 AND filter_id = $2`, userID, filterID)
	return err
}

func (s *Store) ListDialogFilters(ctx context.Context, userID int64) ([]DialogFilterRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT user_id, filter_id, title, data_json, sort_order FROM dialog_filters WHERE user_id = $1 ORDER BY sort_order ASC, filter_id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DialogFilterRow
	for rows.Next() {
		var r DialogFilterRow
		if err := rows.Scan(&r.UserID, &r.FilterID, &r.Title, &r.DataJSON, &r.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ReorderDialogFilters(ctx context.Context, userID int64, order []int32) error {
	for idx, fid := range order {
		_, _ = s.pool.Exec(ctx, `UPDATE dialog_filters SET sort_order = $3 WHERE user_id = $1 AND filter_id = $2`, userID, fid, idx)
	}
	return nil
}

// Forum Topics
type ForumTopicRow struct {
	ChannelID   int64
	TopicID     int32
	Title       string
	IconColor   int32
	IconEmojiID int64
	CreatorID   int64
	Closed      bool
	Pinned      bool
	Hidden      bool
	TopMessage  int32
	Date        time.Time
}

func (s *Store) CreateForumTopic(ctx context.Context, channelID, creatorID int64, title string, iconColor int32, iconEmojiID int64) (*ForumTopicRow, error) {
	var maxID int32
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(topic_id), 1) FROM forum_topics WHERE channel_id = $1`, channelID).Scan(&maxID)
	tid := maxID + 1
	var r ForumTopicRow
	err := s.pool.QueryRow(ctx, `
		INSERT INTO forum_topics (channel_id, topic_id, title, icon_color, icon_emoji_id, creator_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING channel_id, topic_id, title, icon_color, icon_emoji_id, creator_id, closed, pinned, hidden, top_message, date
	`, channelID, tid, title, iconColor, iconEmojiID, creatorID).Scan(
		&r.ChannelID, &r.TopicID, &r.Title, &r.IconColor, &r.IconEmojiID, &r.CreatorID, &r.Closed, &r.Pinned, &r.Hidden, &r.TopMessage, &r.Date,
	)
	return &r, err
}

func (s *Store) ListForumTopics(ctx context.Context, channelID int64, limit int) ([]ForumTopicRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT channel_id, topic_id, title, icon_color, icon_emoji_id, creator_id, closed, pinned, hidden, top_message, date
		FROM forum_topics WHERE channel_id = $1 ORDER BY pinned DESC, date DESC LIMIT $2
	`, channelID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForumTopicRow
	for rows.Next() {
		var r ForumTopicRow
		if err := rows.Scan(&r.ChannelID, &r.TopicID, &r.Title, &r.IconColor, &r.IconEmojiID, &r.CreatorID, &r.Closed, &r.Pinned, &r.Hidden, &r.TopMessage, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Polls
func (s *Store) CreatePoll(ctx context.Context, pollID int64, peerType int16, peerID int64, msgID int32, question string, optionsJSON []byte, multi, quiz bool, solution string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO polls (id, owner_peer_type, owner_peer_id, msg_id, question, options_json, multiple_choice, quiz, solution)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (id) DO NOTHING
	`, pollID, peerType, peerID, msgID, question, optionsJSON, multi, quiz, solution)
	return err
}

func (s *Store) VotePoll(ctx context.Context, pollID, userID int64, options []string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO poll_votes (poll_id, user_id, options) VALUES ($1, $2, $3)
		ON CONFLICT (poll_id, user_id) DO UPDATE SET options = EXCLUDED.options, date = NOW()
	`, pollID, userID, options)
	return err
}

// Secret Chats
type SecretChatRow struct {
	ID             int32
	AccessHash     int64
	AdminID        int64
	ParticipantID  int64
	GA             []byte
	GAOrB          []byte
	KeyFingerprint int64
	State          string
	Date           time.Time
}

func (s *Store) CreateSecretChat(ctx context.Context, adminID, participantID int64, ga []byte) (*SecretChatRow, error) {
	id64, err := s.NextID(ctx, "secret_chat_id")
	if err != nil {
		return nil, err
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	ah := int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	var r SecretChatRow
	err = s.pool.QueryRow(ctx, `
		INSERT INTO secret_chats (id, access_hash, admin_id, participant_id, g_a, state)
		VALUES ($1, $2, $3, $4, $5, 'waiting')
		RETURNING id, access_hash, admin_id, participant_id, g_a, g_a_or_b, key_fingerprint, state, date
	`, int32(id64), ah, adminID, participantID, ga).Scan(
		&r.ID, &r.AccessHash, &r.AdminID, &r.ParticipantID, &r.GA, &r.GAOrB, &r.KeyFingerprint, &r.State, &r.Date,
	)
	return &r, err
}

func (s *Store) GetSecretChat(ctx context.Context, chatID int32) (*SecretChatRow, error) {
	var r SecretChatRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, admin_id, participant_id, g_a, g_a_or_b, key_fingerprint, state, date
		FROM secret_chats WHERE id = $1
	`, chatID).Scan(&r.ID, &r.AccessHash, &r.AdminID, &r.ParticipantID, &r.GA, &r.GAOrB, &r.KeyFingerprint, &r.State, &r.Date)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) AcceptSecretChat(ctx context.Context, chatID int32, gb []byte, keyFP int64) (*SecretChatRow, error) {
	var r SecretChatRow
	err := s.pool.QueryRow(ctx, `
		UPDATE secret_chats SET g_a_or_b = $2, key_fingerprint = $3, state = 'ready'
		WHERE id = $1
		RETURNING id, access_hash, admin_id, participant_id, g_a, g_a_or_b, key_fingerprint, state, date
	`, chatID, gb, keyFP).Scan(
		&r.ID, &r.AccessHash, &r.AdminID, &r.ParticipantID, &r.GA, &r.GAOrB, &r.KeyFingerprint, &r.State, &r.Date,
	)
	return &r, err
}

func (s *Store) DiscardSecretChat(ctx context.Context, chatID int32) error {
	_, err := s.pool.Exec(ctx, `UPDATE secret_chats SET state = 'discarded' WHERE id = $1`, chatID)
	return err
}

func (s *Store) AppendSecretQTSUpdate(ctx context.Context, userID int64, buildUpdate func(qts int32) ([]byte, error)) (int32, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var qts int32
	if err := tx.QueryRow(ctx, `UPDATE users SET qts = qts + 1 WHERE id = $1 RETURNING qts`, userID).Scan(&qts); err != nil {
		return 0, err
	}
	raw, err := buildUpdate(qts)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO secret_qts_updates (user_id, qts, update_tl)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, qts) DO UPDATE SET update_tl = EXCLUDED.update_tl
	`, userID, qts, raw); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return qts, nil
}

func (s *Store) GetSecretQTSDifference(ctx context.Context, userID int64, fromQTS int32, limit int) ([][]byte, int32, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT qts, update_tl FROM secret_qts_updates
		WHERE user_id = $1 AND qts > $2
		ORDER BY qts ASC LIMIT $3
	`, userID, fromQTS, limit)
	if err != nil {
		return nil, fromQTS, err
	}
	defer rows.Close()
	var out [][]byte
	lastQTS := fromQTS
	for rows.Next() {
		var q int32
		var b []byte
		if err := rows.Scan(&q, &b); err != nil {
			return nil, lastQTS, err
		}
		out = append(out, b)
		if q > lastQTS {
			lastQTS = q
		}
	}
	return out, lastQTS, rows.Err()
}

func (s *Store) AckSecretQueue(ctx context.Context, userID int64, maxQTS int32) ([][]byte, error) {
	if maxQTS <= 0 {
		return nil, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT update_tl FROM secret_qts_updates
		WHERE user_id = $1 AND qts <= $2
		ORDER BY qts ASC
	`, userID, maxQTS)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM secret_qts_updates WHERE user_id = $1 AND qts <= $2`, userID, maxQTS); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

// Drafts, Pins & Scheduled
func (s *Store) SaveDraft(ctx context.Context, userID int64, peerType int16, peerID int64, text string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, draft_text, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id, peer_type, peer_id) DO UPDATE SET draft_text = EXCLUDED.draft_text, updated_at = NOW()
	`, userID, peerType, peerID, text)
	return err
}

func (s *Store) ClearAllDrafts(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE dialogs SET draft_text = '' WHERE user_id = $1`, userID)
	return err
}

func (s *Store) ToggleDialogPin(ctx context.Context, userID int64, peerType int16, peerID int64, pinned bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, pinned, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id, peer_type, peer_id) DO UPDATE SET pinned = EXCLUDED.pinned
	`, userID, peerType, peerID, pinned)
	return err
}

func (s *Store) SaveScheduledMessage(ctx context.Context, ownerID int64, peerType int16, peerID int64, text string, schedDate time.Time) (int32, error) {
	var msgID int32
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(msg_id), 1000) + 1 FROM scheduled_messages WHERE owner_id = $1`, ownerID).Scan(&msgID)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO scheduled_messages (owner_id, peer_type, peer_id, msg_id, message, schedule_date)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, ownerID, peerType, peerID, msgID, text, schedDate)
	return msgID, err
}

func (s *Store) ListScheduledMessages(ctx context.Context, ownerID int64, peerType int16, peerID int64) ([]MessageRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT owner_id, msg_id, peer_type, peer_id, message, schedule_date
		FROM scheduled_messages WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT sent
		ORDER BY schedule_date ASC
	`, ownerID, peerType, peerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MessageRow
	for rows.Next() {
		var m MessageRow
		if err := rows.Scan(&m.OwnerID, &m.MsgID, &m.PeerType, &m.PeerID, &m.Message, &m.Date); err != nil {
			return nil, err
		}
		m.FromID = ownerID
		m.Out = true
		out = append(out, m)
	}
	return out, rows.Err()
}
