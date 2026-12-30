package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// --- GIFs & Stickers State ---

func (s *Store) SaveGif(ctx context.Context, userID, docID int64, unsave bool) error {
	if unsave {
		_, err := s.pool.Exec(ctx, `DELETE FROM user_saved_gifs WHERE user_id = $1 AND doc_id = $2`, userID, docID)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_saved_gifs (user_id, doc_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
	`, userID, docID)
	return err
}

func (s *Store) ListSavedGifs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT doc_id FROM user_saved_gifs WHERE user_id = $1 ORDER BY saved_at DESC LIMIT 200`, userID)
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

func (s *Store) SetStickerState(ctx context.Context, userID int64, kind string, docID int64, unsave bool) error {
	if unsave {
		_, err := s.pool.Exec(ctx, `DELETE FROM user_stickers_state WHERE user_id = $1 AND kind = $2 AND doc_id = $3`, userID, kind, docID)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_stickers_state (user_id, kind, doc_id, updated_at) VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id, kind, doc_id) DO UPDATE SET updated_at = NOW()
	`, userID, kind, docID)
	return err
}

func (s *Store) ClearStickerState(ctx context.Context, userID int64, kind string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_stickers_state WHERE user_id = $1 AND kind = $2`, userID, kind)
	return err
}

func (s *Store) ListStickerState(ctx context.Context, userID int64, kind string) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT doc_id FROM user_stickers_state WHERE user_id = $1 AND kind = $2 ORDER BY sort_order ASC, updated_at DESC LIMIT 200`, userID, kind)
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

func (s *Store) InstallStickerSet(ctx context.Context, userID, setID int64, archived bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_sticker_sets (user_id, set_id, archived) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, set_id) DO UPDATE SET archived = EXCLUDED.archived
	`, userID, setID, archived)
	return err
}

func (s *Store) UninstallStickerSet(ctx context.Context, userID, setID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_sticker_sets WHERE user_id = $1 AND set_id = $2`, userID, setID)
	return err
}

func (s *Store) ReorderUserStickerSets(ctx context.Context, userID int64, order []int64) error {
	for i, setID := range order {
		_, err := s.pool.Exec(ctx, `UPDATE user_sticker_sets SET sort_order = $3 WHERE user_id = $1 AND set_id = $2`, userID, setID, i)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListInstalledStickerSets(ctx context.Context, userID int64, archived bool) ([]StickerSetRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ss.id, ss.access_hash, ss.short_name, ss.title, ss.owner_id, ss.is_emoji, ss.is_mask, ss.archived, ss.count
		FROM user_sticker_sets uss
		JOIN sticker_sets ss ON ss.id = uss.set_id
		WHERE uss.user_id = $1 AND uss.archived = $2
		ORDER BY uss.sort_order ASC, ss.id ASC
	`, userID, archived)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StickerSetRow
	for rows.Next() {
		var r StickerSetRow
		if err := rows.Scan(&r.ID, &r.AccessHash, &r.ShortName, &r.Title, &r.OwnerID, &r.IsEmoji, &r.IsMask, &r.Archived, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SearchStickerSets(ctx context.Context, q string, limit int) ([]StickerSetRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, access_hash, short_name, title, owner_id, is_emoji, is_mask, archived, count
		FROM sticker_sets WHERE title ILIKE '%' || $1 || '%' OR short_name ILIKE '%' || $1 || '%'
		ORDER BY id DESC LIMIT $2
	`, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StickerSetRow
	for rows.Next() {
		var r StickerSetRow
		if err := rows.Scan(&r.ID, &r.AccessHash, &r.ShortName, &r.Title, &r.OwnerID, &r.IsEmoji, &r.IsMask, &r.Archived, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- Forum Topics, Polls & Scheduled Extensions ---

func (s *Store) EditForumTopic(ctx context.Context, channelID int64, topicID int32, title *string, iconEmojiID *int64, closed, hidden *bool) error {
	if title != nil {
		if _, err := s.pool.Exec(ctx, `UPDATE forum_topics SET title = $3 WHERE channel_id = $1 AND topic_id = $2`, channelID, topicID, *title); err != nil {
			return err
		}
	}
	if iconEmojiID != nil {
		if _, err := s.pool.Exec(ctx, `UPDATE forum_topics SET icon_emoji_id = $3 WHERE channel_id = $1 AND topic_id = $2`, channelID, topicID, *iconEmojiID); err != nil {
			return err
		}
	}
	if closed != nil {
		if _, err := s.pool.Exec(ctx, `UPDATE forum_topics SET closed = $3 WHERE channel_id = $1 AND topic_id = $2`, channelID, topicID, *closed); err != nil {
			return err
		}
	}
	if hidden != nil {
		if _, err := s.pool.Exec(ctx, `UPDATE forum_topics SET hidden = $3 WHERE channel_id = $1 AND topic_id = $2`, channelID, topicID, *hidden); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) SetForumTopicPinned(ctx context.Context, channelID int64, topicID int32, pinned bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE forum_topics SET pinned = $3 WHERE channel_id = $1 AND topic_id = $2`, channelID, topicID, pinned)
	return err
}

func (s *Store) DeleteForumTopic(ctx context.Context, channelID int64, topicID int32) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM forum_topics WHERE channel_id = $1 AND topic_id = $2`, channelID, topicID)
	return err
}

type PollRow struct {
	ID             int64
	OwnerPeerType  int16
	OwnerPeerID    int64
	MsgID          int32
	Question       string
	OptionsJSON    json.RawMessage
	Closed         bool
	MultipleChoice bool
	Quiz           bool
	Solution       string
}

type PollVoteRow struct {
	PollID  int64
	UserID  int64
	Options []string
	Date    time.Time
}

func (s *Store) GetPoll(ctx context.Context, pollID int64) (*PollRow, error) {
	var r PollRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, owner_peer_type, owner_peer_id, msg_id, question, options_json, closed, multiple_choice, quiz, solution
		FROM polls WHERE id = $1
	`, pollID).Scan(&r.ID, &r.OwnerPeerType, &r.OwnerPeerID, &r.MsgID, &r.Question, &r.OptionsJSON, &r.Closed, &r.MultipleChoice, &r.Quiz, &r.Solution)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) ListPollVotes(ctx context.Context, pollID int64) ([]PollVoteRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT poll_id, user_id, options, date FROM poll_votes WHERE poll_id = $1 ORDER BY date DESC`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PollVoteRow
	for rows.Next() {
		var r PollVoteRow
		if err := rows.Scan(&r.PollID, &r.UserID, &r.Options, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpdatePollOptions(ctx context.Context, pollID int64, optionsJSON []byte) error {
	_, err := s.pool.Exec(ctx, `UPDATE polls SET options_json = $2 WHERE id = $1`, pollID, optionsJSON)
	return err
}

func (s *Store) GetScheduledMessagesByIDs(ctx context.Context, ownerID int64, peerType int16, peerID int64, ids []int32) ([]MessageRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT owner_id, msg_id, peer_type, peer_id, message, schedule_date
		FROM scheduled_messages
		WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT sent AND msg_id = ANY($4)
		ORDER BY schedule_date ASC
	`, ownerID, peerType, peerID, ids)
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

func (s *Store) MarkScheduledSent(ctx context.Context, ownerID int64, peerType int16, peerID int64, ids []int32) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE scheduled_messages SET sent = TRUE
		WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND msg_id = ANY($4)
	`, ownerID, peerType, peerID, ids)
	return err
}

func (s *Store) DeleteScheduledMessages(ctx context.Context, ownerID int64, peerType int16, peerID int64, ids []int32) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM scheduled_messages
		WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND msg_id = ANY($4)
	`, ownerID, peerType, peerID, ids)
	return err
}

func (s *Store) PopDueScheduledMessages(ctx context.Context, limit int) ([]MessageRow, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		UPDATE scheduled_messages SET sent = TRUE
		WHERE id IN (
			SELECT id FROM scheduled_messages WHERE NOT sent AND schedule_date <= NOW() ORDER BY schedule_date ASC LIMIT $1
		)
		RETURNING owner_id, msg_id, peer_type, peer_id, message, schedule_date
	`, limit)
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
		m.FromID = m.OwnerID
		m.Out = true
		out = append(out, m)
	}
	return out, rows.Err()
}

// --- Pins, Chat Settings, Join Requests, Views, Read Receipts ---

func (s *Store) SetMessagePinned(ctx context.Context, peerType int16, peerID int64, msgID int32, pinned bool) error {
	if peerType == PeerTypeChannel {
		_, _ = s.pool.Exec(ctx, `UPDATE channel_messages SET pinned = $3 WHERE channel_id = $1 AND msg_id = $2`, peerID, msgID, pinned)
	}
	if !pinned {
		_, err := s.pool.Exec(ctx, `DELETE FROM pinned_messages WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3`, peerType, peerID, msgID)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO pinned_messages (peer_type, peer_id, msg_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING
	`, peerType, peerID, msgID)
	return err
}

// SetMessagePinnedForOwner updates pinned state on pinned_messages and channel_messages.
func (s *Store) SetMessagePinnedForOwner(ctx context.Context, _ int64, peerType int16, peerID int64, msgID int32, pinned bool) error {
	return s.SetMessagePinned(ctx, peerType, peerID, msgID, pinned)
}

// ListPinnedMsgIDs returns the subset of msgIDs that are pinned for (peerType, peerID).
func (s *Store) ListPinnedMsgIDs(ctx context.Context, peerType int16, peerID int64, msgIDs []int32) (map[int32]bool, error) {
	out := make(map[int32]bool)
	if peerID == 0 || len(msgIDs) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT msg_id FROM pinned_messages WHERE peer_type = $1 AND peer_id = $2 AND msg_id = ANY($3)
	`, peerType, peerID, msgIDs)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err == nil {
			out[id] = true
		}
	}
	return out, rows.Err()
}

// ListAllPinnedMsgIDs returns all pinned msg_id values for (peerType, peerID).
func (s *Store) ListAllPinnedMsgIDs(ctx context.Context, peerType int16, peerID int64) (map[int32]bool, error) {
	out := make(map[int32]bool)
	if peerID == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT msg_id FROM pinned_messages WHERE peer_type = $1 AND peer_id = $2
	`, peerType, peerID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err == nil {
			out[id] = true
		}
	}
	return out, rows.Err()
}

func (s *Store) UnpinAllMessages(ctx context.Context, peerType int16, peerID int64) (int32, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM pinned_messages WHERE peer_type = $1 AND peer_id = $2`, peerType, peerID)
	if peerType == PeerTypeChannel {
		_, _ = s.pool.Exec(ctx, `UPDATE channel_messages SET pinned = FALSE WHERE channel_id = $1 AND pinned = TRUE`, peerID)
	}
	return int32(tag.RowsAffected()), err
}

type ChatSettingsRow struct {
	PeerType           int16
	PeerID             int64
	HistoryTTL         int32
	NoForwards         bool
	Theme              string
	Wallpaper          string
	AvailableReactions string
	BannedRightsJSON   json.RawMessage
	SendAsPeerType     int16
	SendAsPeerID       int64
}

func (s *Store) EnsureChatSettings(ctx context.Context, peerType int16, peerID int64) (*ChatSettingsRow, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO chat_settings (peer_type, peer_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, peerType, peerID)
	if err != nil {
		return nil, err
	}
	var c ChatSettingsRow
	err = s.pool.QueryRow(ctx, `
		SELECT peer_type, peer_id, history_ttl, noforwards, theme, wallpaper, available_reactions, banned_rights_json, send_as_peer_type, send_as_peer_id
		FROM chat_settings WHERE peer_type = $1 AND peer_id = $2
	`, peerType, peerID).Scan(&c.PeerType, &c.PeerID, &c.HistoryTTL, &c.NoForwards, &c.Theme, &c.Wallpaper, &c.AvailableReactions, &c.BannedRightsJSON, &c.SendAsPeerType, &c.SendAsPeerID)
	return &c, err
}

func (s *Store) UpdateChatSetting(ctx context.Context, peerType int16, peerID int64, setSQL string, arg any) error {
	if _, _, err := func() (int16, int64, error) { _, err := s.EnsureChatSettings(ctx, peerType, peerID); return peerType, peerID, err }(); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, fmt.Sprintf(`UPDATE chat_settings SET %s WHERE peer_type = $1 AND peer_id = $2`, setSQL), peerType, peerID, arg)
	return err
}

type JoinRequestRow struct {
	PeerType int16
	PeerID   int64
	UserID   int64
	Link     string
	About    string
	Status   string
	Date     time.Time
}

func (s *Store) CreateJoinRequest(ctx context.Context, peerType int16, peerID, userID int64, link, about string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO chat_join_requests (peer_type, peer_id, user_id, link, about, status)
		VALUES ($1, $2, $3, $4, $5, 'pending')
		ON CONFLICT (peer_type, peer_id, user_id) DO UPDATE SET status = 'pending', link = EXCLUDED.link, date = NOW()
	`, peerType, peerID, userID, link, about)
	return err
}

func (s *Store) ListJoinRequests(ctx context.Context, peerType int16, peerID int64, status string, limit int) ([]JoinRequestRow, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT peer_type, peer_id, user_id, link, about, status, date
		FROM chat_join_requests WHERE peer_type = $1 AND peer_id = $2 AND ($3 = '' OR status = $3)
		ORDER BY date DESC LIMIT $4
	`, peerType, peerID, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JoinRequestRow
	for rows.Next() {
		var r JoinRequestRow
		if err := rows.Scan(&r.PeerType, &r.PeerID, &r.UserID, &r.Link, &r.About, &r.Status, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ResolveJoinRequest(ctx context.Context, peerType int16, peerID, userID int64, approved bool) error {
	st := "declined"
	if approved {
		st = "approved"
		if peerType == PeerTypeChannel {
			_ = s.JoinChannel(ctx, peerID, userID, 0)
		} else if peerType == PeerTypeChat {
			_ = s.AddChatUser(ctx, peerID, userID, 0)
		}
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE chat_join_requests SET status = $4 WHERE peer_type = $1 AND peer_id = $2 AND user_id = $3
	`, peerType, peerID, userID, st)
	return err
}

func (s *Store) IncrementMessageViews(ctx context.Context, peerType int16, peerID int64, msgIDs []int32, incr bool) (map[int32]int32, error) {
	out := map[int32]int32{}
	for _, id := range msgIDs {
		var v int32
		if incr {
			err := s.pool.QueryRow(ctx, `
				INSERT INTO message_view_counts (peer_type, peer_id, msg_id, views) VALUES ($1, $2, $3, 1)
				ON CONFLICT (peer_type, peer_id, msg_id) DO UPDATE SET views = message_view_counts.views + 1
				RETURNING views
			`, peerType, peerID, id).Scan(&v)
			if err == nil {
				out[id] = v
			}
		} else {
			err := s.pool.QueryRow(ctx, `SELECT views FROM message_view_counts WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3`, peerType, peerID, id).Scan(&v)
			if err != nil {
				v = 1
			}
			out[id] = v
		}
	}
	return out, nil
}

func (s *Store) RecordMessageRead(ctx context.Context, peerType int16, peerID int64, msgID int32, userID int64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO message_reads (peer_type, peer_id, msg_id, user_id) VALUES ($1, $2, $3, $4)
		ON CONFLICT (peer_type, peer_id, msg_id, user_id) DO UPDATE SET read_at = NOW()
	`, peerType, peerID, msgID, userID)
	return err
}

type ReadParticipantRow struct {
	UserID int64
	ReadAt time.Time
}

func (s *Store) ListMessageReadParticipants(ctx context.Context, peerType int16, peerID int64, msgID int32) ([]ReadParticipantRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT user_id, read_at FROM message_reads WHERE peer_type = $1 AND peer_id = $2 AND msg_id >= $3 ORDER BY read_at DESC LIMIT 100
	`, peerType, peerID, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReadParticipantRow
	for rows.Next() {
		var r ReadParticipantRow
		if err := rows.Scan(&r.UserID, &r.ReadAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- Fact Check, Todo, Quick Replies, Saved Dialogs & Reaction Tags ---

type FactCheckRow struct {
	Country string
	Text    string
	Hash    int64
}

func (s *Store) SetFactCheck(ctx context.Context, peerType int16, peerID int64, msgID int32, country, text string) (int64, error) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(country + ":" + text))
	hashVal := int64(h.Sum64() & 0x7fffffffffffffff)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO fact_checks (peer_type, peer_id, msg_id, country, text, hash) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (peer_type, peer_id, msg_id) DO UPDATE SET country = EXCLUDED.country, text = EXCLUDED.text, hash = EXCLUDED.hash
	`, peerType, peerID, msgID, country, text, hashVal)
	return hashVal, err
}

func (s *Store) DeleteFactCheck(ctx context.Context, peerType int16, peerID int64, msgID int32) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM fact_checks WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3`, peerType, peerID, msgID)
	return err
}

func (s *Store) GetFactCheck(ctx context.Context, peerType int16, peerID int64, msgID int32) (*FactCheckRow, error) {
	var r FactCheckRow
	err := s.pool.QueryRow(ctx, `SELECT country, text, hash FROM fact_checks WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3`, peerType, peerID, msgID).Scan(&r.Country, &r.Text, &r.Hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) UpsertTodoItems(ctx context.Context, peerType int16, peerID int64, msgID int32, items map[int32]string) error {
	for id, txt := range items {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO todo_items (peer_type, peer_id, msg_id, item_id, text) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (peer_type, peer_id, msg_id, item_id) DO UPDATE SET text = EXCLUDED.text
		`, peerType, peerID, msgID, id, txt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) SetTodoCompleted(ctx context.Context, peerType int16, peerID int64, msgID int32, completed, incompleted []int32, userID int64) error {
	for _, id := range completed {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO todo_items (peer_type, peer_id, msg_id, item_id, completed, completed_by) VALUES ($1, $2, $3, $4, TRUE, $5)
			ON CONFLICT (peer_type, peer_id, msg_id, item_id) DO UPDATE SET completed = TRUE, completed_by = $5
		`, peerType, peerID, msg_id(msgID), id, userID)
	}
	for _, id := range incompleted {
		_, _ = s.pool.Exec(ctx, `UPDATE todo_items SET completed = FALSE, completed_by = 0 WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3 AND item_id = $4`, peerType, peerID, msgID, id)
	}
	return nil
}

func msg_id(v int32) int32 { return v }

type QuickReplyRow struct {
	ShortcutID int32
	Shortcut   string
	Count      int32
}

func (s *Store) ListQuickReplies(ctx context.Context, userID int64) ([]QuickReplyRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT q.shortcut_id, q.shortcut, COALESCE((SELECT COUNT(*)::int FROM quick_reply_messages m WHERE m.user_id = q.user_id AND m.shortcut_id = q.shortcut_id), 0)
		FROM quick_replies q WHERE q.user_id = $1 ORDER BY q.sort_order ASC, q.shortcut_id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []QuickReplyRow
	for rows.Next() {
		var r QuickReplyRow
		if err := rows.Scan(&r.ShortcutID, &r.Shortcut, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) EditQuickReplyShortcut(ctx context.Context, userID int64, shortcutID int32, shortcut string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO quick_replies (user_id, shortcut_id, shortcut) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, shortcut_id) DO UPDATE SET shortcut = EXCLUDED.shortcut
	`, userID, shortcutID, shortcut)
	return err
}

func (s *Store) DeleteQuickReplyShortcut(ctx context.Context, userID int64, shortcutID int32) error {
	_, _ = s.pool.Exec(ctx, `DELETE FROM quick_reply_messages WHERE user_id = $1 AND shortcut_id = $2`, userID, shortcutID)
	_, err := s.pool.Exec(ctx, `DELETE FROM quick_replies WHERE user_id = $1 AND shortcut_id = $2`, userID, shortcutID)
	return err
}

func (s *Store) ReorderQuickReplies(ctx context.Context, userID int64, order []int32) error {
	for i, id := range order {
		_, _ = s.pool.Exec(ctx, `UPDATE quick_replies SET sort_order = $3 WHERE user_id = $1 AND shortcut_id = $2`, userID, id, i)
	}
	return nil
}

func (s *Store) SetSavedReactionTag(ctx context.Context, userID int64, reaction, title string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO saved_reaction_tags (user_id, reaction, title) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, reaction) DO UPDATE SET title = EXCLUDED.title
	`, userID, reaction, title)
	return err
}

func (s *Store) ListSavedReactionTags(ctx context.Context, userID int64) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT reaction, title FROM saved_reaction_tags WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var r, t string
		if err := rows.Scan(&r, &t); err != nil {
			return nil, err
		}
		out[r] = t
	}
	return out, rows.Err()
}

func (s *Store) ToggleSavedDialogPin(ctx context.Context, userID int64, peerType int16, peerID int64, pinned bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO saved_dialogs (user_id, peer_type, peer_id, pinned) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, peer_type, peer_id) DO UPDATE SET pinned = EXCLUDED.pinned
	`, userID, peerType, peerID, pinned)
	return err
}

type SavedDialogRow struct {
	PeerType int16
	PeerID   int64
	TopMsgID int32
	Pinned   bool
}

func (s *Store) ListPinnedSavedDialogs(ctx context.Context, userID int64) ([]SavedDialogRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT peer_type, peer_id, top_msg_id, pinned FROM saved_dialogs WHERE user_id = $1 AND pinned ORDER BY sort_order ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SavedDialogRow
	for rows.Next() {
		var r SavedDialogRow
		if err := rows.Scan(&r.PeerType, &r.PeerID, &r.TopMsgID, &r.Pinned); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- Star Gifts Lifecycle & Premium Boosts ---

type UserStarGiftRow struct {
	ID           int64
	GiftID       int64
	FromUserID   int64
	ToUserID     int64
	Message      string
	Saved        bool
	Converted    bool
	Deleted      bool
	HideName     bool
	PinnedToTop  bool
	Date         time.Time
	GiftTitle    string
	GiftStars    int64
	StickerDocID int64
	Slug         string
	Num          int32
	ResellStars  int64
	Upgraded     bool
	Listed       bool
}

func (s *Store) SendStarGift(ctx context.Context, fromUID, toUID, giftID int64, msg string, hideName bool) (*UserStarGiftRow, error) {
	s.ensureStarGiftsSeeded(ctx)
	if _, _, err := s.EnsureStarsAccount(ctx, fromUID); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var title string
	var stars int64
	var limited bool
	var remains int32
	var docID int64
	err = tx.QueryRow(ctx, `
		SELECT title, stars, limited, remains, sticker_doc_id FROM star_gifts WHERE id = $1 FOR UPDATE
	`, giftID).Scan(&title, &stars, &limited, &remains, &docID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGiftNotFound
	}
	if err != nil {
		return nil, err
	}
	if limited {
		if remains <= 0 {
			return nil, ErrGiftSoldOut
		}
		if _, err := tx.Exec(ctx, `UPDATE star_gifts SET remains = remains - 1 WHERE id = $1`, giftID); err != nil {
			return nil, err
		}
	}

	var newBal int64
	err = tx.QueryRow(ctx, `
		UPDATE stars_accounts SET balance = balance - $2, updated_at = NOW()
		WHERE user_id = $1 AND balance >= $2 RETURNING balance
	`, fromUID, stars).Scan(&newBal)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInsufficientFunds
	}
	if err != nil {
		return nil, err
	}
	stxID := "stx_" + randHexStr(8)
	if _, err := tx.Exec(ctx, `
		INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, stxID, fromUID, PeerTypeUser, toUID, -stars, "Gift: "+title, msg); err != nil {
		return nil, err
	}

	var id int64
	var dt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO user_star_gifts (gift_id, from_user_id, to_user_id, message, saved, converted, deleted, hide_name)
		VALUES ($1, $2, $3, $4, FALSE, FALSE, FALSE, $5) RETURNING id, date
	`, giftID, fromUID, toUID, msg, hideName).Scan(&id, &dt)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &UserStarGiftRow{
		ID: id, GiftID: giftID, FromUserID: fromUID, ToUserID: toUID,
		Message: msg, Saved: false, HideName: hideName, Date: dt,
		GiftTitle: title, GiftStars: stars, StickerDocID: docID, Num: 1,
	}, nil
}

const userStarGiftSelect = `
	SELECT u.id, u.gift_id, u.from_user_id, u.to_user_id, u.message, u.saved, u.converted, u.deleted,
	       u.hide_name, u.pinned_to_top, u.date,
	       COALESCE(g.title, 'Star Gift'), COALESCE(g.stars, 50), COALESCE(g.sticker_doc_id, 0),
	       COALESCE(r.slug, ''), COALESCE(r.num, 1), COALESCE(r.resell_stars, 0),
	       COALESCE(r.upgraded, FALSE), COALESCE(r.listed, FALSE)
	FROM user_star_gifts u
	LEFT JOIN star_gifts g ON g.id = u.gift_id
	LEFT JOIN star_gift_resale r ON r.user_gift_id = u.id`

func scanUserStarGift(row pgx.Row) (UserStarGiftRow, error) {
	var r UserStarGiftRow
	err := row.Scan(
		&r.ID, &r.GiftID, &r.FromUserID, &r.ToUserID, &r.Message, &r.Saved, &r.Converted, &r.Deleted,
		&r.HideName, &r.PinnedToTop, &r.Date,
		&r.GiftTitle, &r.GiftStars, &r.StickerDocID,
		&r.Slug, &r.Num, &r.ResellStars, &r.Upgraded, &r.Listed,
	)
	return r, err
}

func (s *Store) ListUserStarGifts(ctx context.Context, ownerID int64) ([]UserStarGiftRow, error) {
	rows, err := s.pool.Query(ctx, userStarGiftSelect+`
		WHERE u.to_user_id = $1 AND NOT u.converted AND NOT u.deleted
		ORDER BY u.pinned_to_top DESC, u.id DESC LIMIT 100
	`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserStarGiftRow
	for rows.Next() {
		r, err := scanUserStarGift(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetUserStarGiftByID(ctx context.Context, id int64) (*UserStarGiftRow, error) {
	r, err := scanUserStarGift(s.pool.QueryRow(ctx, userStarGiftSelect+` WHERE u.id = $1 AND NOT u.deleted`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGiftNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) GetUniqueStarGiftBySlug(ctx context.Context, slug string) (*UserStarGiftRow, error) {
	r, err := scanUserStarGift(s.pool.QueryRow(ctx, userStarGiftSelect+`
		WHERE r.slug = $1 AND r.upgraded AND NOT u.deleted AND NOT u.converted
	`, strings.TrimSpace(slug)))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGiftNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) ListResaleStarGifts(ctx context.Context, giftID int64, sortByPrice, sortByNum bool, limit int) ([]UserStarGiftRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	orderBy := "r.user_gift_id DESC"
	if sortByPrice {
		orderBy = "r.resell_stars ASC, r.user_gift_id DESC"
	} else if sortByNum {
		orderBy = "r.num ASC, r.user_gift_id DESC"
	}
	var rows pgx.Rows
	var err error
	if giftID > 0 {
		rows, err = s.pool.Query(ctx, userStarGiftSelect+`
			WHERE r.listed AND r.upgraded AND NOT u.deleted AND NOT u.converted AND u.gift_id = $1
			ORDER BY `+orderBy+` LIMIT $2
		`, giftID, limit)
	} else {
		rows, err = s.pool.Query(ctx, userStarGiftSelect+`
			WHERE r.listed AND r.upgraded AND NOT u.deleted AND NOT u.converted
			ORDER BY `+orderBy+` LIMIT $1
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserStarGiftRow
	for rows.Next() {
		r, err := scanUserStarGift(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SaveUserStarGift(ctx context.Context, ownerID, userGiftID int64, saved bool) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE user_star_gifts SET saved = $3 WHERE id = $1 AND to_user_id = $2 AND NOT deleted
	`, userGiftID, ownerID, saved)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrForbidden
	}
	return nil
}

func (s *Store) ToggleStarGiftPinned(ctx context.Context, ownerID, userGiftID int64, pinned bool) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE user_star_gifts SET pinned_to_top = $3 WHERE id = $1 AND to_user_id = $2 AND NOT deleted
	`, userGiftID, ownerID, pinned)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrForbidden
	}
	return nil
}

func (s *Store) DeleteUserStarGift(ctx context.Context, ownerID, userGiftID int64) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE user_star_gifts SET deleted = TRUE WHERE id = $1 AND to_user_id = $2 AND NOT deleted
	`, userGiftID, ownerID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrForbidden
	}
	_, _ = s.pool.Exec(ctx, `UPDATE star_gift_resale SET listed = FALSE, resell_stars = 0 WHERE user_gift_id = $1`, userGiftID)
	return nil
}

func (s *Store) ConvertUserStarGift(ctx context.Context, userID, userGiftID int64) (int64, error) {
	if _, _, err := s.EnsureStarsAccount(ctx, userID); err != nil {
		return 0, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var giftID, ownerID int64
	var conv, del bool
	err = tx.QueryRow(ctx, `
		SELECT gift_id, to_user_id, converted, deleted FROM user_star_gifts WHERE id = $1 FOR UPDATE
	`, userGiftID).Scan(&giftID, &ownerID, &conv, &del)
	if errors.Is(err, pgx.ErrNoRows) || del {
		return 0, ErrGiftNotFound
	}
	if err != nil {
		return 0, err
	}
	if ownerID != userID {
		return 0, ErrForbidden
	}
	if conv {
		return 0, ErrGiftAlreadyConverted
	}

	var stars int64 = 50
	_ = tx.QueryRow(ctx, `SELECT stars FROM star_gifts WHERE id = $1`, giftID).Scan(&stars)
	credit := stars / 2
	if credit <= 0 {
		credit = 1
	}
	if _, err := tx.Exec(ctx, `UPDATE user_star_gifts SET converted = TRUE WHERE id = $1`, userGiftID); err != nil {
		return 0, err
	}
	_, _ = tx.Exec(ctx, `UPDATE star_gift_resale SET listed = FALSE, resell_stars = 0 WHERE user_gift_id = $1`, userGiftID)

	var newBal int64
	err = tx.QueryRow(ctx, `
		UPDATE stars_accounts SET balance = balance + $2, updated_at = NOW() WHERE user_id = $1 RETURNING balance
	`, userID, credit).Scan(&newBal)
	if err != nil {
		return 0, err
	}
	stxID := "stx_" + randHexStr(8)
	if _, err := tx.Exec(ctx, `
		INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, stxID, userID, PeerTypeUser, userID, credit, "Converted Star Gift", fmt.Sprintf("gift #%d", userGiftID)); err != nil {
		return 0, err
	}
	return newBal, tx.Commit(ctx)
}

func (s *Store) TransferUserStarGift(ctx context.Context, fromOwnerID, userGiftID, newOwnerID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var ownerID int64
	var conv, del bool
	err = tx.QueryRow(ctx, `
		SELECT to_user_id, converted, deleted FROM user_star_gifts WHERE id = $1 FOR UPDATE
	`, userGiftID).Scan(&ownerID, &conv, &del)
	if errors.Is(err, pgx.ErrNoRows) || del {
		return ErrGiftNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != fromOwnerID {
		return ErrForbidden
	}
	if conv {
		return ErrGiftAlreadyConverted
	}
	if _, err := tx.Exec(ctx, `UPDATE star_gift_resale SET owner_id = $2, listed = FALSE, resell_stars = 0 WHERE user_gift_id = $1`, userGiftID, newOwnerID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE user_star_gifts SET to_user_id = $2, pinned_to_top = FALSE WHERE id = $1`, userGiftID, newOwnerID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) UpgradeUserStarGift(ctx context.Context, ownerID, userGiftID, costStars int64) (string, error) {
	if costStars > 0 {
		if _, _, err := s.EnsureStarsAccount(ctx, ownerID); err != nil {
			return "", err
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var giftID, curOwner int64
	var conv, del bool
	err = tx.QueryRow(ctx, `
		SELECT gift_id, to_user_id, converted, deleted FROM user_star_gifts WHERE id = $1 FOR UPDATE
	`, userGiftID).Scan(&giftID, &curOwner, &conv, &del)
	if errors.Is(err, pgx.ErrNoRows) || del {
		return "", ErrGiftNotFound
	}
	if err != nil {
		return "", err
	}
	if curOwner != ownerID {
		return "", ErrForbidden
	}
	if conv {
		return "", ErrGiftAlreadyConverted
	}
	var alreadyUpgraded bool
	_ = tx.QueryRow(ctx, `SELECT upgraded FROM star_gift_resale WHERE user_gift_id = $1`, userGiftID).Scan(&alreadyUpgraded)
	if alreadyUpgraded {
		return "", ErrGiftAlreadyUpgraded
	}
	if costStars > 0 {
		var newBal int64
		err = tx.QueryRow(ctx, `
			UPDATE stars_accounts SET balance = balance - $2, updated_at = NOW()
			WHERE user_id = $1 AND balance >= $2 RETURNING balance
		`, ownerID, costStars).Scan(&newBal)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrInsufficientFunds
		}
		if err != nil {
			return "", err
		}
		stxID := "stx_" + randHexStr(8)
		if _, err := tx.Exec(ctx, `
			INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, stxID, ownerID, PeerTypeUser, ownerID, -costStars, "Upgrade Star Gift", fmt.Sprintf("gift #%d", userGiftID)); err != nil {
			return "", err
		}
	}
	var nextNum int32
	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(r.num), 0) + 1
		FROM star_gift_resale r JOIN user_star_gifts u ON u.id = r.user_gift_id
		WHERE u.gift_id = $1
	`, giftID).Scan(&nextNum)
	if nextNum <= 0 {
		nextNum = 1
	}
	slug := fmt.Sprintf("margelet_gift_%d", userGiftID)
	if _, err := tx.Exec(ctx, `
		INSERT INTO star_gift_resale (user_gift_id, owner_id, slug, num, upgraded) VALUES ($1, $2, $3, $4, TRUE)
		ON CONFLICT (user_gift_id) DO UPDATE SET upgraded = TRUE, slug = EXCLUDED.slug, owner_id = EXCLUDED.owner_id
	`, userGiftID, ownerID, slug, nextNum); err != nil {
		return "", err
	}
	return slug, tx.Commit(ctx)
}

func (s *Store) SetStarGiftResalePrice(ctx context.Context, ownerID, userGiftID, price int64) error {
	if price < 0 {
		return ErrInvalidAmount
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var curOwner int64
	var conv, del bool
	err = tx.QueryRow(ctx, `
		SELECT to_user_id, converted, deleted FROM user_star_gifts WHERE id = $1 FOR UPDATE
	`, userGiftID).Scan(&curOwner, &conv, &del)
	if errors.Is(err, pgx.ErrNoRows) || del {
		return ErrGiftNotFound
	}
	if err != nil {
		return err
	}
	if curOwner != ownerID {
		return ErrForbidden
	}
	if conv {
		return ErrGiftAlreadyConverted
	}
	slug := fmt.Sprintf("margelet_gift_%d", userGiftID)
	listed := price > 0
	if _, err := tx.Exec(ctx, `
		INSERT INTO star_gift_resale (user_gift_id, owner_id, slug, resell_stars, upgraded, listed) VALUES ($1, $2, $3, $4, TRUE, $5)
		ON CONFLICT (user_gift_id) DO UPDATE SET owner_id = $2, resell_stars = $4, listed = $5
	`, userGiftID, ownerID, slug, price, listed); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) BuyResaleStarGift(ctx context.Context, buyerUID, toUID int64, slug string) (*UserStarGiftRow, error) {
	if _, _, err := s.EnsureStarsAccount(ctx, buyerUID); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userGiftID, sellerUID, price int64
	var listed, upgraded bool
	err = tx.QueryRow(ctx, `
		SELECT user_gift_id, owner_id, resell_stars, listed, upgraded
		FROM star_gift_resale WHERE slug = $1 FOR UPDATE
	`, strings.TrimSpace(slug)).Scan(&userGiftID, &sellerUID, &price, &listed, &upgraded)
	if errors.Is(err, pgx.ErrNoRows) || !listed || !upgraded || price <= 0 {
		return nil, ErrGiftNotFound
	}
	if err != nil {
		return nil, err
	}

	var buyerBal int64
	err = tx.QueryRow(ctx, `
		UPDATE stars_accounts SET balance = balance - $2, updated_at = NOW()
		WHERE user_id = $1 AND balance >= $2 RETURNING balance
	`, buyerUID, price).Scan(&buyerBal)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInsufficientFunds
	}
	if err != nil {
		return nil, err
	}
	if _, _, err := s.EnsureStarsAccount(ctx, sellerUID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE stars_accounts SET balance = balance + $2, updated_at = NOW() WHERE user_id = $1
	`, sellerUID, price); err != nil {
		return nil, err
	}
	buyTxID := "stx_" + randHexStr(8)
	sellTxID := "stx_" + randHexStr(8)
	if _, err := tx.Exec(ctx, `
		INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, buyTxID, buyerUID, PeerTypeUser, sellerUID, -price, "Bought Collectible Gift", slug); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO stars_transactions (id, user_id, peer_type, peer_id, amount, title, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, sellTxID, sellerUID, PeerTypeUser, buyerUID, price, "Sold Collectible Gift", slug); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE user_star_gifts SET to_user_id = $2, pinned_to_top = FALSE WHERE id = $1`, userGiftID, toUID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE star_gift_resale SET owner_id = $2, listed = FALSE, resell_stars = 0 WHERE user_gift_id = $1`, userGiftID, toUID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetUserStarGiftByID(ctx, userGiftID)
}

type StarGiftCollectionRow struct {
	CollectionID int32
	Title        string
	GiftIDs      []int64
}

func (s *Store) CreateStarGiftCollection(ctx context.Context, pt int16, pid int64, title string, giftIDs []int64) (*StarGiftCollectionRow, error) {
	var maxID int32
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(collection_id), 0) + 1 FROM star_gift_collections WHERE peer_type = $1 AND peer_id = $2`, pt, pid).Scan(&maxID)
	b, _ := json.Marshal(giftIDs)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO star_gift_collections (peer_type, peer_id, collection_id, title, gift_ids_json) VALUES ($1, $2, $3, $4, $5)
	`, pt, pid, maxID, title, b)
	return &StarGiftCollectionRow{CollectionID: maxID, Title: title, GiftIDs: giftIDs}, err
}

func (s *Store) UpdateStarGiftCollection(ctx context.Context, pt int16, pid int64, colID int32, title *string, addIDs, delIDs, orderIDs []int64) (*StarGiftCollectionRow, error) {
	var curTitle string
	var raw json.RawMessage
	err := s.pool.QueryRow(ctx, `
		SELECT title, gift_ids_json FROM star_gift_collections WHERE peer_type = $1 AND peer_id = $2 AND collection_id = $3
	`, pt, pid, colID).Scan(&curTitle, &raw)
	if err != nil {
		return nil, err
	}
	var curIDs []int64
	_ = json.Unmarshal(raw, &curIDs)
	if title != nil {
		curTitle = *title
	}
	delSet := make(map[int64]bool, len(delIDs))
	for _, id := range delIDs {
		delSet[id] = true
	}
	var nextIDs []int64
	if len(orderIDs) > 0 {
		seen := make(map[int64]bool, len(orderIDs))
		for _, id := range orderIDs {
			if !delSet[id] && !seen[id] {
				seen[id] = true
				nextIDs = append(nextIDs, id)
			}
		}
	} else {
		seen := make(map[int64]bool, len(curIDs))
		for _, id := range curIDs {
			if !delSet[id] && !seen[id] {
				seen[id] = true
				nextIDs = append(nextIDs, id)
			}
		}
		for _, id := range addIDs {
			if !delSet[id] && !seen[id] {
				seen[id] = true
				nextIDs = append(nextIDs, id)
			}
		}
	}
	b, _ := json.Marshal(nextIDs)
	if _, err := s.pool.Exec(ctx, `
		UPDATE star_gift_collections SET title = $4, gift_ids_json = $5
		WHERE peer_type = $1 AND peer_id = $2 AND collection_id = $3
	`, pt, pid, colID, curTitle, b); err != nil {
		return nil, err
	}
	return &StarGiftCollectionRow{CollectionID: colID, Title: curTitle, GiftIDs: nextIDs}, nil
}

func (s *Store) ReorderStarGiftCollections(ctx context.Context, pt int16, pid int64, order []int32) error {
	for idx, colID := range order {
		if _, err := s.pool.Exec(ctx, `
			UPDATE star_gift_collections SET sort_order = $4 WHERE peer_type = $1 AND peer_id = $2 AND collection_id = $3
		`, pt, pid, colID, idx); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListStarGiftCollections(ctx context.Context, pt int16, pid int64) ([]StarGiftCollectionRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT collection_id, title, gift_ids_json FROM star_gift_collections WHERE peer_type = $1 AND peer_id = $2 ORDER BY sort_order ASC, collection_id ASC
	`, pt, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StarGiftCollectionRow
	for rows.Next() {
		var r StarGiftCollectionRow
		var raw json.RawMessage
		if err := rows.Scan(&r.CollectionID, &r.Title, &raw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &r.GiftIDs)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteStarGiftCollection(ctx context.Context, pt int16, pid int64, colID int32) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM star_gift_collections WHERE peer_type = $1 AND peer_id = $2 AND collection_id = $3`, pt, pid, colID)
	return err
}

func (s *Store) CreatePremiumGiftCode(ctx context.Context, fromUID, toUID int64, months int32) (string, error) {
	if months <= 0 {
		months = 3
	}
	slug := "margelet_prem_" + randHexStr(8)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO premium_gift_codes (slug, from_user_id, to_user_id, months) VALUES ($1, $2, $3, $4)
	`, slug, fromUID, toUID, months)
	return slug, err
}

type PremiumGiftCodeRow struct {
	Slug       string
	FromUserID int64
	ToUserID   int64
	Months     int32
	UsedBy     int64
	UsedDate   *time.Time
	CreatedAt  time.Time
}

func (s *Store) CheckPremiumGiftCode(ctx context.Context, slug string) (*PremiumGiftCodeRow, error) {
	var r PremiumGiftCodeRow
	err := s.pool.QueryRow(ctx, `
		SELECT slug, from_user_id, to_user_id, months, used_by, used_date, created_at
		FROM premium_gift_codes WHERE slug = $1
	`, strings.TrimSpace(slug)).Scan(&r.Slug, &r.FromUserID, &r.ToUserID, &r.Months, &r.UsedBy, &r.UsedDate, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrGiftCodeInvalid
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) ApplyPremiumGiftCode(ctx context.Context, userID int64, slug string) (int32, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var months int32
	var usedBy int64
	err = tx.QueryRow(ctx, `
		SELECT months, used_by FROM premium_gift_codes WHERE slug = $1 FOR UPDATE
	`, strings.TrimSpace(slug)).Scan(&months, &usedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrGiftCodeInvalid
	}
	if err != nil {
		return 0, err
	}
	if usedBy != 0 {
		return 0, ErrGiftCodeUsed
	}
	if _, err := tx.Exec(ctx, `
		UPDATE premium_gift_codes SET used_by = $2, used_date = NOW() WHERE slug = $1
	`, strings.TrimSpace(slug), userID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET is_premium = TRUE WHERE id = $1`, userID); err != nil {
		return 0, err
	}
	return months, tx.Commit(ctx)
}

type BoostRow struct {
	ID        string
	PeerType  int16
	PeerID    int64
	UserID    int64
	Slot      int32
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (s *Store) ApplyBoost(ctx context.Context, userID int64, peerType int16, peerID int64, slot int32) (*BoostRow, error) {
	id := "bst_" + randHexStr(8)
	exp := time.Now().Add(30 * 24 * time.Hour)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO boosts (id, peer_type, peer_id, user_id, slot, expires_at) VALUES ($1, $2, $3, $4, $5, $6)
	`, id, peerType, peerID, userID, slot, exp)
	return &BoostRow{ID: id, PeerType: peerType, PeerID: peerID, UserID: userID, Slot: slot, ExpiresAt: exp, CreatedAt: time.Now()}, err
}

func (s *Store) ListBoostsByUser(ctx context.Context, userID int64) ([]BoostRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, peer_type, peer_id, user_id, slot, expires_at, created_at FROM boosts WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BoostRow
	for rows.Next() {
		var r BoostRow
		if err := rows.Scan(&r.ID, &r.PeerType, &r.PeerID, &r.UserID, &r.Slot, &r.ExpiresAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListBoostsForPeer(ctx context.Context, pt int16, pid int64) ([]BoostRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, peer_type, peer_id, user_id, slot, expires_at, created_at FROM boosts WHERE peer_type = $1 AND peer_id = $2 ORDER BY created_at DESC`, pt, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BoostRow
	for rows.Next() {
		var r BoostRow
		if err := rows.Scan(&r.ID, &r.PeerType, &r.PeerID, &r.UserID, &r.Slot, &r.ExpiresAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- Wallet Transfer, Staking & TonConnect ---

func (s *Store) execWalletTransfer(ctx context.Context, fromW *WalletRow, toUID int64, toAddr string, amountNano, feeNano int64, comment, msgHash string) (*WalletTxRow, error) {
	if amountNano <= 0 || feeNano < 0 {
		return nil, ErrInvalidAmount
	}
	if _, uq, ok := NormalizeTONAddress(toAddr); ok && uq != "" {
		toAddr = uq
	}
	totalDebit := amountNano + feeNano
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var newFromBal int64
	err = tx.QueryRow(ctx, `
		UPDATE wallets SET balance_nano = balance_nano - $2, seqno = seqno + 1
		WHERE user_id = $1 AND balance_nano >= $2
		RETURNING balance_nano
	`, fromW.UserID, totalDebit).Scan(&newFromBal)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInsufficientFunds
	}
	if err != nil {
		return nil, err
	}

	if toUID != 0 && toUID != fromW.UserID {
		if _, err := tx.Exec(ctx, `UPDATE wallets SET balance_nano = balance_nano + $2 WHERE user_id = $1`, toUID, amountNano); err != nil {
			return nil, err
		}
	}

	txID := "wtx_" + randHexStr(8)
	if msgHash = strings.TrimSpace(msgHash); msgHash == "" {
		h := sha256.Sum256([]byte(txID + ":" + randHexStr(16)))
		msgHash = hex.EncodeToString(h[:])
	}
	lt := time.Now().UnixNano() / 1000
	now := time.Now()

	if _, err := tx.Exec(ctx, `
		INSERT INTO wallet_transactions (id, user_id, from_address, to_address, from_user_id, to_user_id, amount_nano, fee_nano, incoming, comment, msg_hash, lt, date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, FALSE, $9, $10, $11, $12)
	`, txID, fromW.UserID, fromW.Address, toAddr, fromW.UserID, toUID, -amountNano, feeNano, comment, msgHash, lt, now); err != nil {
		return nil, err
	}
	if toUID != 0 && toUID != fromW.UserID {
		inID := "wtx_" + randHexStr(8)
		if _, err := tx.Exec(ctx, `
			INSERT INTO wallet_transactions (id, user_id, from_address, to_address, from_user_id, to_user_id, amount_nano, fee_nano, incoming, comment, msg_hash, lt, date)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 0, TRUE, $8, $9, $10, $11)
		`, inID, toUID, fromW.Address, toAddr, fromW.UserID, toUID, amountNano, comment, msgHash, lt, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &WalletTxRow{
		ID: txID, UserID: fromW.UserID, FromAddress: fromW.Address, ToAddress: toAddr,
		FromUserID: fromW.UserID, ToUserID: toUID, AmountNano: -amountNano, FeeNano: feeNano,
		Incoming: false, Comment: comment, MsgHash: msgHash, LT: lt, Date: now,
	}, nil
}

func (s *Store) TransferWalletFunds(ctx context.Context, fromUID, toUID, amountNano, feeNano int64, comment, msgHash string) (*WalletTxRow, error) {
	fromW, err := s.EnsureWallet(ctx, fromUID)
	if err != nil {
		return nil, err
	}
	toAddr := fromW.Address
	if toUID != 0 && toUID != fromUID {
		toW, err := s.EnsureWallet(ctx, toUID)
		if err != nil {
			return nil, err
		}
		toAddr = toW.Address
	}
	return s.execWalletTransfer(ctx, fromW, toUID, toAddr, amountNano, feeNano, comment, msgHash)
}

func (s *Store) TransferWalletByAddress(ctx context.Context, fromUID int64, toAddr string, amountNano, feeNano int64, comment, msgHash string) (*WalletTxRow, error) {
	fromW, err := s.EnsureWallet(ctx, fromUID)
	if err != nil {
		return nil, err
	}
	toUID := int64(0)
	if _, uq, ok := NormalizeTONAddress(toAddr); ok && uq != "" {
		toAddr = uq
	}
	if toW, err := s.GetWalletByAddress(ctx, toAddr); err == nil && toW != nil {
		toUID = toW.UserID
		toAddr = toW.Address
	}
	return s.execWalletTransfer(ctx, fromW, toUID, toAddr, amountNano, feeNano, comment, msgHash)
}

// SpendWalletFunds atomically debits amountNano nanograms from userID's GRAM wallet
// for fiat-denominated Premium, Stars, or invoice settlements.
func (s *Store) SpendWalletFunds(ctx context.Context, userID int64, amountNano int64, comment string) (*WalletTxRow, error) {
	if amountNano <= 0 {
		return nil, ErrInvalidAmount
	}
	fromW, err := s.EnsureWallet(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.execWalletTransfer(ctx, fromW, 0, "margeleT-treasury", amountNano, 0, comment, "")
}

func (s *Store) SetWalletBackup(ctx context.Context, userID int64, enabled bool) (*WalletRow, error) {
	if _, err := s.EnsureWallet(ctx, userID); err != nil {
		return nil, err
	}
	_, _ = s.pool.Exec(ctx, `UPDATE wallets SET backup_enabled = $2 WHERE user_id = $1`, userID, enabled)
	return s.EnsureWallet(ctx, userID)
}

func (s *Store) UpdateWalletStake(ctx context.Context, userID int64, delta int64) (staked, available int64, err error) {
	w, err := s.EnsureWallet(ctx, userID)
	if err != nil {
		return 0, 0, err
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO wallet_staking (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID); err != nil {
		return 0, 0, err
	}
	if delta == 0 {
		err = s.pool.QueryRow(ctx, `SELECT staked_nano FROM wallet_staking WHERE user_id = $1`, userID).Scan(&staked)
		return staked, w.BalanceNano, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)

	if delta > 0 {
		err = tx.QueryRow(ctx, `
			UPDATE wallets SET balance_nano = balance_nano - $2 WHERE user_id = $1 AND balance_nano >= $2 RETURNING balance_nano
		`, userID, delta).Scan(&available)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, 0, ErrInsufficientFunds
		}
		if err != nil {
			return 0, 0, err
		}
		if err := tx.QueryRow(ctx, `
			UPDATE wallet_staking SET staked_nano = staked_nano + $2, updated_at = NOW() WHERE user_id = $1 RETURNING staked_nano
		`, userID, delta).Scan(&staked); err != nil {
			return 0, 0, err
		}
	} else {
		amt := -delta
		err = tx.QueryRow(ctx, `
			UPDATE wallet_staking SET staked_nano = staked_nano - $2, updated_at = NOW()
			WHERE user_id = $1 AND staked_nano >= $2 RETURNING staked_nano
		`, userID, amt).Scan(&staked)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, 0, ErrInsufficientFunds
		}
		if err != nil {
			return 0, 0, err
		}
		if err := tx.QueryRow(ctx, `
			UPDATE wallets SET balance_nano = balance_nano + $2 WHERE user_id = $1 RETURNING balance_nano
		`, userID, amt).Scan(&available); err != nil {
			return 0, 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return staked, available, nil
}

func (s *Store) CreateTonConnectSession(ctx context.Context, userID int64, dappClientID, manifestURL string, nonce []byte) (int64, error) {
	id := randPosInt64()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO tonconnect_sessions (id, user_id, dapp_client_id, manifest_url, nonce) VALUES ($1, $2, $3, $4, $5)
	`, id, userID, dappClientID, manifestURL, nonce)
	return id, err
}

func (s *Store) UpdateTonConnectClientID(ctx context.Context, sessID int64, clientID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE tonconnect_sessions SET client_id = $2 WHERE id = $1`, sessID, clientID)
	return err
}

type TonConnectSessionRow struct {
	ID           int64
	DappClientID string
	ClientID     string
	Nonce        []byte
	EventSeq     int64
	Closed       bool
	Date         time.Time
}

func (s *Store) ListTonConnectSessions(ctx context.Context, userID int64) ([]TonConnectSessionRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, dapp_client_id, client_id, nonce, event_seq, closed, date FROM tonconnect_sessions WHERE user_id = $1 ORDER BY date DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TonConnectSessionRow
	for rows.Next() {
		var r TonConnectSessionRow
		if err := rows.Scan(&r.ID, &r.DappClientID, &r.ClientID, &r.Nonce, &r.EventSeq, &r.Closed, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) NextTonConnectEventID(ctx context.Context, sessID int64) (int64, error) {
	var seq int64
	err := s.pool.QueryRow(ctx, `UPDATE tonconnect_sessions SET event_seq = event_seq + 1 WHERE id = $1 RETURNING event_seq`, sessID).Scan(&seq)
	if err != nil {
		return 1, nil
	}
	return seq, nil
}

func (s *Store) CloseTonConnectSession(ctx context.Context, sessID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE tonconnect_sessions SET closed = TRUE WHERE id = $1`, sessID)
	return err
}

// --- Bot Info, Preview Media, Inline Cache, Callback Answers, Prepared Messages, Widgets ---

func (s *Store) UpdateBotInfo(ctx context.Context, botUserID int64, name, about, desc *string) error {
	if name != nil {
		_, _ = s.pool.Exec(ctx, `UPDATE users SET first_name = $2 WHERE id = $1`, botUserID, *name)
	}
	if about != nil {
		_, _ = s.pool.Exec(ctx, `UPDATE bots SET about = $2 WHERE user_id = $1`, botUserID, *about)
	}
	if desc != nil {
		_, _ = s.pool.Exec(ctx, `UPDATE bots SET description = $2 WHERE user_id = $1`, botUserID, *desc)
	}
	return nil
}

func (s *Store) SaveBotInlineResults(ctx context.Context, queryID, botID, userID int64, resultsJSON []byte, nextOffset string, cacheTime int32) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO bot_inline_cache (query_id, bot_id, user_id, results_json, next_offset, cache_time) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (query_id) DO UPDATE SET results_json = EXCLUDED.results_json, next_offset = EXCLUDED.next_offset, cache_time = EXCLUDED.cache_time
	`, queryID, botID, userID, resultsJSON, nextOffset, cacheTime)
	return err
}

func (s *Store) GetBotInlineResults(ctx context.Context, queryID int64) ([]byte, string, int32, error) {
	var raw []byte
	var off string
	var ct int32
	err := s.pool.QueryRow(ctx, `SELECT results_json, next_offset, cache_time FROM bot_inline_cache WHERE query_id = $1`, queryID).Scan(&raw, &off, &ct)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", 60, nil
	}
	return raw, off, ct, err
}

func (s *Store) SavePreparedInlineMessage(ctx context.Context, id string, botID, userID int64, resultJSON []byte, expireDate int32) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO bot_prepared_messages (id, bot_id, user_id, result_json, expire_date) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET result_json = EXCLUDED.result_json, expire_date = EXCLUDED.expire_date
	`, id, botID, userID, resultJSON, expireDate)
	return err
}

func (s *Store) GetPreparedInlineMessage(ctx context.Context, id string) ([]byte, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT result_json FROM bot_prepared_messages WHERE id = $1`, id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return raw, err
}

func (s *Store) SetBotCallbackAnswer(ctx context.Context, queryID int64, msg, url string, alert bool, cacheTime int32) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO bot_callback_answers (query_id, message, url, alert, cache_time) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (query_id) DO UPDATE SET message = EXCLUDED.message, url = EXCLUDED.url, alert = EXCLUDED.alert, cache_time = EXCLUDED.cache_time
	`, queryID, msg, url, alert, cacheTime)
	return err
}

func (s *Store) GetBotCallbackAnswer(ctx context.Context, queryID int64) (msg, url string, alert bool, cacheTime int32, found bool) {
	err := s.pool.QueryRow(ctx, `SELECT message, url, alert, cache_time FROM bot_callback_answers WHERE query_id = $1`, queryID).Scan(&msg, &url, &alert, &cacheTime)
	if err != nil {
		return "", "", false, 10, false
	}
	return msg, url, alert, cacheTime, true
}

func (s *Store) AddBotPreviewMedia(ctx context.Context, botID int64, langCode, key string, mediaJSON []byte) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO bot_preview_media (bot_id, lang_code, media_key, media_json) VALUES ($1, $2, $3, $4)
		ON CONFLICT (bot_id, lang_code, media_key) DO UPDATE SET media_json = EXCLUDED.media_json, date = NOW()
	`, botID, langCode, key, mediaJSON)
	return err
}

func (s *Store) DeleteBotPreviewMedia(ctx context.Context, botID int64, langCode, key string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM bot_preview_media WHERE bot_id = $1 AND lang_code = $2 AND media_key = $3`, botID, langCode, key)
	return err
}

func (s *Store) ListBotPreviewMedia(ctx context.Context, botID int64, langCode string) ([]json.RawMessage, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT media_json FROM bot_preview_media WHERE bot_id = $1 AND ($2 = '' OR lang_code = $2) ORDER BY sort_order ASC, date DESC
	`, botID, langCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []json.RawMessage
	for rows.Next() {
		var r json.RawMessage
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpsertWidgetData(ctx context.Context, widgetID, botID int64, pt int16, pid int64, msgID int32, pubData, chatData string) (int64, error) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(pubData))
	hashVal := int64(h.Sum64() & 0x7fffffffffffffff)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO bot_widgets (widget_id, bot_id, peer_type, peer_id, msg_id, public_data, chat_data, hash, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		ON CONFLICT (widget_id) DO UPDATE SET
			public_data = CASE WHEN EXCLUDED.public_data <> '' THEN EXCLUDED.public_data ELSE bot_widgets.public_data END,
			chat_data = CASE WHEN EXCLUDED.chat_data <> '' THEN EXCLUDED.chat_data ELSE bot_widgets.chat_data END,
			hash = EXCLUDED.hash, updated_at = NOW()
	`, widgetID, botID, pt, pid, msgID, pubData, chatData, hashVal)
	return hashVal, err
}

func (s *Store) GetWidgetPublicData(ctx context.Context, pt int16, pid int64, msgID int32, botID int64) (string, int64, bool) {
	var data string
	var h int64
	var err error
	if botID != 0 {
		err = s.pool.QueryRow(ctx, `SELECT public_data, hash FROM bot_widgets WHERE bot_id = $1 ORDER BY updated_at DESC LIMIT 1`, botID).Scan(&data, &h)
	} else {
		err = s.pool.QueryRow(ctx, `SELECT public_data, hash FROM bot_widgets WHERE peer_type = $1 AND peer_id = $2 AND msg_id = $3 LIMIT 1`, pt, pid, msgID).Scan(&data, &h)
	}
	if err != nil {
		return "", 0, false
	}
	return data, h, true
}

// --- Chat Role, Deletion, Creator Transfer, Poll Lookup & Unread Marks ---

func (s *Store) SetPollMessageID(ctx context.Context, pollID int64, msgID int32) error {
	_, err := s.pool.Exec(ctx, `UPDATE polls SET msg_id = $2 WHERE id = $1`, pollID, msgID)
	return err
}

func (s *Store) GetPollByMessage(ctx context.Context, peerType int16, peerID int64, msgID int32) (*PollRow, error) {
	var r PollRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, owner_peer_type, owner_peer_id, msg_id, question, options_json, closed, multiple_choice, quiz, solution
		FROM polls WHERE owner_peer_type = $1 AND owner_peer_id = $2 AND msg_id = $3
		ORDER BY id DESC LIMIT 1
	`, peerType, peerID, msgID).Scan(&r.ID, &r.OwnerPeerType, &r.OwnerPeerID, &r.MsgID, &r.Question, &r.OptionsJSON, &r.Closed, &r.MultipleChoice, &r.Quiz, &r.Solution)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) SetChatParticipantRole(ctx context.Context, chatID, userID int64, role string) error {
	if _, err := s.pool.Exec(ctx, `UPDATE chat_participants SET role = $3 WHERE chat_id = $1 AND user_id = $2`, chatID, userID, role); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE chats SET version = version + 1 WHERE id = $1`, chatID)
	return err
}

func (s *Store) SetChatPhotoID(ctx context.Context, chatID, photoID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE chats SET photo_id = $2, version = version + 1 WHERE id = $1`, chatID, photoID)
	return err
}

func (s *Store) DeleteChat(ctx context.Context, chatID int64) error {
	if _, err := s.pool.Exec(ctx, `UPDATE chats SET deactivated = TRUE, version = version + 1 WHERE id = $1`, chatID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM chat_participants WHERE chat_id = $1`, chatID)
	return err
}

func (s *Store) TransferChatCreator(ctx context.Context, peerType int16, peerID, newCreatorID int64) error {
	if peerType == PeerTypeChannel {
		if _, err := s.pool.Exec(ctx, `UPDATE channels SET creator_id = $2 WHERE id = $1`, peerID, newCreatorID); err != nil {
			return err
		}
		return s.SetChannelParticipantRole(ctx, peerID, newCreatorID, "creator", "")
	}
	if _, err := s.pool.Exec(ctx, `UPDATE chats SET creator_id = $2, version = version + 1 WHERE id = $1`, peerID, newCreatorID); err != nil {
		return err
	}
	return s.SetChatParticipantRole(ctx, peerID, newCreatorID, "creator")
}

func (s *Store) SetDialogUnreadMark(ctx context.Context, userID int64, peerType int16, peerID int64, unread bool) error {
	key := fmt.Sprintf("%d:%d", peerType, peerID)
	if unread {
		if err := s.SetKV(ctx, userID, "dialog_unread_mark", key, map[string]any{"peer_type": peerType, "peer_id": peerID}); err != nil {
			return err
		}
	} else {
		_ = s.DeleteKV(ctx, userID, "dialog_unread_mark", key)
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE dialogs
		SET unread_count = CASE WHEN $4 THEN GREATEST(unread_count, 1) ELSE 0 END, updated_at = NOW()
		WHERE user_id = $1 AND peer_type = $2 AND peer_id = $3
	`, userID, peerType, peerID, unread)
	return err
}
