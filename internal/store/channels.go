package store

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
	"github.com/jackc/pgx/v5"
)

type ChannelRow struct {
	ID                 int64
	AccessHash         int64
	Title              string
	Username           *string
	About              string
	CreatorID          int64
	Broadcast          bool
	Megagroup          bool
	Gigagroup          bool
	Forum              bool
	Signatures         bool
	SlowmodeSeconds    int32
	LinkedChatID       int64
	PhotoID            int64
	StickerSetID       int64
	NoForwards         bool
	JoinToSend         bool
	JoinRequest        bool
	PrehistoryHidden   bool
	ParticipantsHidden bool
	Antispam           bool
	ColorID            int32
	Level              int32
	PaidMessagesStars  int64
	NextMsgID          int32
	PTS                int32
	Date               time.Time
	Deleted            bool
}

type ChannelParticipantRow struct {
	ChannelID   int64
	UserID      int64
	Role        string
	InviterID   int64
	AdminRights json.RawMessage
	BannedRights json.RawMessage
	Rank        string
	Date        time.Time
}

type ChannelMessageRow struct {
	ChannelID    int64
	MsgID        int32
	FromID       int64
	Message      string
	MediaType    string
	MediaJSON    json.RawMessage
	EntitiesJSON json.RawMessage
	ReplyToMsgID int32
	TopicID      int32
	Views        int32
	Forwards     int32
	Date         time.Time
	EditDate     *time.Time
	Deleted      bool
	Pinned       bool
}

const channelSelectCols = `id, access_hash, title, username, about, creator_id,
	broadcast, megagroup, gigagroup, forum, signatures, slowmode_seconds,
	linked_chat_id, photo_id, stickerset_id, noforwards, join_to_send, join_request,
	prehistory_hidden, participants_hidden, antispam, color_id, level,
	paid_messages_stars, next_msg_id, pts, date, deleted`

func scanChannel(row pgx.Row) (*ChannelRow, error) {
	var c ChannelRow
	err := row.Scan(
		&c.ID, &c.AccessHash, &c.Title, &c.Username, &c.About, &c.CreatorID,
		&c.Broadcast, &c.Megagroup, &c.Gigagroup, &c.Forum, &c.Signatures, &c.SlowmodeSeconds,
		&c.LinkedChatID, &c.PhotoID, &c.StickerSetID, &c.NoForwards, &c.JoinToSend, &c.JoinRequest,
		&c.PrehistoryHidden, &c.ParticipantsHidden, &c.Antispam, &c.ColorID, &c.Level,
		&c.PaidMessagesStars, &c.NextMsgID, &c.PTS, &c.Date, &c.Deleted,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) CreateChannel(ctx context.Context, creatorID int64, title, about string, broadcast, megagroup, forum bool) (*ChannelRow, error) {
	id, err := s.NextID(ctx, "channel_id")
	if err != nil {
		return nil, err
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	accessHash := int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	c, err := scanChannel(tx.QueryRow(ctx, `
		INSERT INTO channels (id, access_hash, title, about, creator_id, broadcast, megagroup, forum)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+channelSelectCols, id, accessHash, title, about, creatorID, broadcast, megagroup, forum))
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO channel_participants (channel_id, user_id, role, inviter_id)
		VALUES ($1, $2, 'creator', $2)
	`, id, creatorID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, top_message_id, updated_at)
		VALUES ($1, $2, $3, 0, NOW()) ON CONFLICT DO NOTHING
	`, creatorID, PeerTypeChannel, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Store) GetChannel(ctx context.Context, channelID int64) (*ChannelRow, error) {
	return scanChannel(s.pool.QueryRow(ctx, `SELECT `+channelSelectCols+` FROM channels WHERE id = $1 AND NOT deleted`, channelID))
}

func (s *Store) GetChannelsByIDs(ctx context.Context, ids []int64) ([]*ChannelRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT `+channelSelectCols+` FROM channels WHERE id = ANY($1) AND NOT deleted`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ChannelRow
	for rows.Next() {
		c, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetChannelByUsername(ctx context.Context, username string) (*ChannelRow, error) {
	return scanChannel(s.pool.QueryRow(ctx, `SELECT `+channelSelectCols+` FROM channels WHERE LOWER(username) = LOWER($1) AND NOT deleted`, username))
}

func (s *Store) SearchChannels(ctx context.Context, q string, limit int) ([]*ChannelRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	pat := "%" + q + "%"
	rows, err := s.pool.Query(ctx, `
		SELECT `+channelSelectCols+` FROM channels
		WHERE NOT deleted AND (title ILIKE $1 OR username ILIKE $1)
		LIMIT $2
	`, pat, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ChannelRow
	for rows.Next() {
		c, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) ListChannelsByCreator(ctx context.Context, creatorID int64) ([]*ChannelRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+channelSelectCols+` FROM channels WHERE creator_id = $1 AND NOT deleted`, creatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ChannelRow
	for rows.Next() {
		c, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) ListChannelIDsForUser(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT channel_id FROM channel_participants WHERE user_id = $1`, userID)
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

func (s *Store) JoinChannel(ctx context.Context, channelID, userID, inviterID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO channel_participants (channel_id, user_id, role, inviter_id)
		VALUES ($1, $2, 'member', $3)
		ON CONFLICT (channel_id, user_id) DO NOTHING
	`, channelID, userID, inviterID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO dialogs (user_id, peer_type, peer_id, top_message_id, updated_at)
		VALUES ($1, $2, $3, COALESCE((SELECT MAX(msg_id) FROM channel_messages WHERE channel_id = $3 AND NOT deleted), 0), NOW())
		ON CONFLICT DO NOTHING
	`, userID, PeerTypeChannel, channelID)
	if err != nil {
		return err
	}
	_, _ = tx.Exec(ctx, `
		DELETE FROM user_kv WHERE user_id = $1 AND namespace = 'left_channels' AND key = $2
	`, userID, strconv.FormatInt(channelID, 10))
	return tx.Commit(ctx)
}

func (s *Store) LeaveChannel(ctx context.Context, channelID, userID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `DELETE FROM channel_participants WHERE channel_id = $1 AND user_id = $2`, channelID, userID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `DELETE FROM dialogs WHERE user_id = $1 AND peer_type = $2 AND peer_id = $3`, userID, PeerTypeChannel, channelID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO user_kv (user_id, namespace, key, value_json, updated_at)
		VALUES ($1, 'left_channels', $2, 'true'::jsonb, NOW())
		ON CONFLICT (user_id, namespace, key) DO UPDATE SET value_json = 'true'::jsonb, updated_at = NOW()
	`, userID, strconv.FormatInt(channelID, 10))
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) GetChannelParticipants(ctx context.Context, channelID int64, limit int) ([]ChannelParticipantRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx, `
		SELECT channel_id, user_id, role, inviter_id, admin_rights_json, banned_rights_json, rank, date
		FROM channel_participants WHERE channel_id = $1 ORDER BY date ASC LIMIT $2
	`, channelID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelParticipantRow
	for rows.Next() {
		var p ChannelParticipantRow
		if err := rows.Scan(&p.ChannelID, &p.UserID, &p.Role, &p.InviterID, &p.AdminRights, &p.BannedRights, &p.Rank, &p.Date); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetChannelParticipant(ctx context.Context, channelID, userID int64) (*ChannelParticipantRow, error) {
	var p ChannelParticipantRow
	err := s.pool.QueryRow(ctx, `
		SELECT channel_id, user_id, role, inviter_id, admin_rights_json, banned_rights_json, rank, date
		FROM channel_participants WHERE channel_id = $1 AND user_id = $2
	`, channelID, userID).Scan(&p.ChannelID, &p.UserID, &p.Role, &p.InviterID, &p.AdminRights, &p.BannedRights, &p.Rank, &p.Date)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (s *Store) CountChannelParticipants(ctx context.Context, channelID int64) (int32, error) {
	var n int32
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM channel_participants WHERE channel_id = $1`, channelID).Scan(&n)
	return n, err
}

func (s *Store) SetChannelParticipantRole(ctx context.Context, channelID, userID int64, role, rank string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO channel_participants (channel_id, user_id, role, rank)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (channel_id, user_id) DO UPDATE SET role = EXCLUDED.role, rank = EXCLUDED.rank
	`, channelID, userID, role, rank)
	return err
}

func (s *Store) UpdateChannelField(ctx context.Context, channelID int64, sqlSet string, arg any) error {
	_, err := s.pool.Exec(ctx, `UPDATE channels SET `+sqlSet+` WHERE id = $1`, channelID, arg)
	return err
}

func (s *Store) SendChannelMessage(
	ctx context.Context,
	channelID, fromID int64,
	text, mediaType string,
	mediaJSON, entitiesJSON []byte,
	replyToMsgID, topicID int32,
	buildUpdate func(msg ChannelMessageRow, pts int32) ([]byte, error),
) (ChannelMessageRow, int32, []int64, error) {
	if len(mediaJSON) == 0 {
		mediaJSON = []byte("{}")
	}
	if len(entitiesJSON) == 0 {
		entitiesJSON = []byte("[]")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	defer tx.Rollback(ctx)

	var msgID, pts int32
	err = tx.QueryRow(ctx, `
		UPDATE channels SET next_msg_id = next_msg_id + 1, pts = pts + 1
		WHERE id = $1 AND NOT deleted
		RETURNING next_msg_id, pts
	`, channelID).Scan(&msgID, &pts)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}

	now := time.Now().UTC()
	m := ChannelMessageRow{
		ChannelID:    channelID,
		MsgID:        msgID,
		FromID:       fromID,
		Message:      text,
		MediaType:    mediaType,
		MediaJSON:    mediaJSON,
		EntitiesJSON: entitiesJSON,
		ReplyToMsgID: replyToMsgID,
		TopicID:      topicID,
		Views:        1,
		Date:         now,
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO channel_messages (channel_id, msg_id, from_id, message, media_type, media_json, entities_json, reply_to_msg_id, topic_id, date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, channelID, msgID, fromID, text, mediaType, mediaJSON, entitiesJSON, replyToMsgID, topicID, now)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}

	if buildUpdate != nil {
		updTL, err := buildUpdate(m, pts)
		if err != nil {
			return ChannelMessageRow{}, 0, nil, err
		}
		if len(updTL) > 0 {
			_, err = tx.Exec(ctx, `
				INSERT INTO channel_pts_updates (channel_id, pts, update_tl, date) VALUES ($1, $2, $3, $4)
			`, channelID, pts, updTL, now)
			if err != nil {
				return ChannelMessageRow{}, 0, nil, err
			}
		}
	}

	// Update dialogs for all subscribers
	_, err = tx.Exec(ctx, `
		UPDATE dialogs SET top_message_id = GREATEST(top_message_id, $2),
		    unread_count = CASE WHEN user_id = $3 THEN unread_count ELSE unread_count + 1 END,
		    updated_at = $4
		WHERE peer_type = $5 AND peer_id = $1
	`, channelID, msgID, fromID, now, PeerTypeChannel)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}

	rows, err := tx.Query(ctx, `SELECT user_id FROM channel_participants WHERE channel_id = $1`, channelID)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	var memberIDs []int64
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err == nil {
			memberIDs = append(memberIDs, uid)
		}
	}
	rows.Close()

	if err := tx.Commit(ctx); err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	return m, pts, memberIDs, nil
}

func (s *Store) GetChannelHistory(ctx context.Context, channelID int64, offsetID, limit, maxID, minID int32) ([]ChannelMessageRow, error) {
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
	rows, err := s.pool.Query(ctx, `
		SELECT channel_id, msg_id, from_id, message, media_type, media_json, entities_json,
		       reply_to_msg_id, topic_id, views, forwards, date, edit_date, deleted, pinned
		FROM channel_messages
		WHERE channel_id = $1 AND NOT deleted AND msg_id < $2 AND msg_id > $3
		ORDER BY msg_id DESC LIMIT $4
	`, channelID, upper, minID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelMessageRow
	for rows.Next() {
		var m ChannelMessageRow
		if err := rows.Scan(&m.ChannelID, &m.MsgID, &m.FromID, &m.Message, &m.MediaType, &m.MediaJSON, &m.EntitiesJSON,
			&m.ReplyToMsgID, &m.TopicID, &m.Views, &m.Forwards, &m.Date, &m.EditDate, &m.Deleted, &m.Pinned); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetChannelMessagesByIDs(ctx context.Context, channelID int64, msgIDs []int32) ([]ChannelMessageRow, error) {
	if len(msgIDs) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT channel_id, msg_id, from_id, message, media_type, media_json, entities_json,
		       reply_to_msg_id, topic_id, views, forwards, date, edit_date, deleted, pinned
		FROM channel_messages
		WHERE channel_id = $1 AND NOT deleted AND msg_id = ANY($2)
	`, channelID, msgIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelMessageRow
	for rows.Next() {
		var m ChannelMessageRow
		if err := rows.Scan(&m.ChannelID, &m.MsgID, &m.FromID, &m.Message, &m.MediaType, &m.MediaJSON, &m.EntitiesJSON,
			&m.ReplyToMsgID, &m.TopicID, &m.Views, &m.Forwards, &m.Date, &m.EditDate, &m.Deleted, &m.Pinned); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) DeleteChannelMessages(ctx context.Context, channelID int64, msgIDs []int32) (int32, error) {
	pts, _, _, err := s.DeleteChannelMessagesWithMembers(ctx, channelID, msgIDs)
	return pts, err
}

func (s *Store) DeleteChannelMessagesWithMembers(ctx context.Context, channelID int64, msgIDs []int32) (int32, []int32, []int64, error) {
	if len(msgIDs) == 0 {
		return 0, nil, nil, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `
		UPDATE channel_messages SET deleted = TRUE
		WHERE channel_id = $1 AND msg_id = ANY($2) AND NOT deleted
		RETURNING msg_id
	`, channelID, msgIDs)
	if err != nil {
		return 0, nil, nil, err
	}
	var deletedIDs []int32
	for rows.Next() {
		var id int32
		if serr := rows.Scan(&id); serr == nil {
			deletedIDs = append(deletedIDs, id)
		}
	}
	rows.Close()

	var pts int32
	err = tx.QueryRow(ctx, `UPDATE channels SET pts = pts + 1 WHERE id = $1 RETURNING pts`, channelID).Scan(&pts)
	if err != nil {
		return 0, nil, nil, err
	}
	if len(deletedIDs) == 0 {
		deletedIDs = msgIDs
	}
	if updTL, merr := tl.Marshal(&tl.UpdateDeleteChannelMessages{
		ChannelId: channelID,
		Messages:  deletedIDs,
		Pts:       pts,
		PtsCount:  1,
	}); merr == nil && len(updTL) > 0 {
		_, err = tx.Exec(ctx, `INSERT INTO channel_pts_updates (channel_id, pts, update_tl, date) VALUES ($1, $2, $3, NOW())`, channelID, pts, updTL)
		if err != nil {
			return 0, nil, nil, err
		}
	}
	_, err = tx.Exec(ctx, `
		UPDATE dialogs SET
			top_message_id = COALESCE((SELECT MAX(msg_id) FROM channel_messages WHERE channel_id = $1 AND NOT deleted), 0),
			updated_at = NOW()
		WHERE peer_type = $2 AND peer_id = $1
	`, channelID, PeerTypeChannel)
	if err != nil {
		return 0, nil, nil, err
	}
	mRows, err := tx.Query(ctx, `SELECT user_id FROM channel_participants WHERE channel_id = $1`, channelID)
	if err != nil {
		return 0, nil, nil, err
	}
	var memberIDs []int64
	for mRows.Next() {
		var mid int64
		if serr := mRows.Scan(&mid); serr == nil {
			memberIDs = append(memberIDs, mid)
		}
	}
	mRows.Close()
	if err := tx.Commit(ctx); err != nil {
		return 0, nil, nil, err
	}
	return pts, deletedIDs, memberIDs, nil
}

func (s *Store) DeleteChannelHistoryWithMembers(ctx context.Context, channelID int64, maxID int32) ([]int32, int32, []int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, 0, nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `
		UPDATE channel_messages SET deleted = TRUE
		WHERE channel_id = $1 AND deleted = FALSE AND ($2 <= 0 OR msg_id <= $2)
		RETURNING msg_id
	`, channelID, maxID)
	if err != nil {
		return nil, 0, nil, err
	}
	var deletedIDs []int32
	for rows.Next() {
		var id int32
		if serr := rows.Scan(&id); serr == nil {
			deletedIDs = append(deletedIDs, id)
		}
	}
	rows.Close()
	var pts int32
	err = tx.QueryRow(ctx, `UPDATE channels SET pts = pts + 1 WHERE id = $1 RETURNING pts`, channelID).Scan(&pts)
	if err != nil {
		return nil, 0, nil, err
	}
	if len(deletedIDs) > 0 {
		if updTL, merr := tl.Marshal(&tl.UpdateDeleteChannelMessages{
			ChannelId: channelID,
			Messages:  deletedIDs,
			Pts:       pts,
			PtsCount:  1,
		}); merr == nil && len(updTL) > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO channel_pts_updates (channel_id, pts, update_tl, date) VALUES ($1, $2, $3, NOW())`, channelID, pts, updTL); err != nil {
				return nil, 0, nil, err
			}
		}
	}
	_, _ = tx.Exec(ctx, `
		UPDATE dialogs SET
			top_message_id = COALESCE((SELECT MAX(msg_id) FROM channel_messages WHERE channel_id = $1 AND NOT deleted), 0),
			updated_at = NOW()
		WHERE peer_type = $2 AND peer_id = $1
	`, channelID, PeerTypeChannel)
	mRows, err := tx.Query(ctx, `SELECT user_id FROM channel_participants WHERE channel_id = $1`, channelID)
	if err != nil {
		return nil, 0, nil, err
	}
	var memberIDs []int64
	for mRows.Next() {
		var mid int64
		if serr := mRows.Scan(&mid); serr == nil {
			memberIDs = append(memberIDs, mid)
		}
	}
	mRows.Close()
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, nil, err
	}
	return deletedIDs, pts, memberIDs, nil
}

func (s *Store) EditChannelMessage(
	ctx context.Context,
	channelID int64,
	msgID int32,
	newText string,
	entitiesJSON []byte,
	buildUpdate func(msg ChannelMessageRow, pts int32) ([]byte, error),
) (ChannelMessageRow, int32, []int64, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	defer tx.Rollback(ctx)
	now := time.Now().UTC()
	var m ChannelMessageRow
	var row pgx.Row
	if len(entitiesJSON) > 0 {
		row = tx.QueryRow(ctx, `
			UPDATE channel_messages SET message = $3, entities_json = $4, edit_date = $5
			WHERE channel_id = $1 AND msg_id = $2 AND NOT deleted
			RETURNING channel_id, msg_id, from_id, message, media_type, media_json, entities_json,
			          reply_to_msg_id, topic_id, views, forwards, date, edit_date, deleted, pinned
		`, channelID, msgID, newText, entitiesJSON, now)
	} else {
		row = tx.QueryRow(ctx, `
			UPDATE channel_messages SET message = $3, edit_date = $4
			WHERE channel_id = $1 AND msg_id = $2 AND NOT deleted
			RETURNING channel_id, msg_id, from_id, message, media_type, media_json, entities_json,
			          reply_to_msg_id, topic_id, views, forwards, date, edit_date, deleted, pinned
		`, channelID, msgID, newText, now)
	}
	if err := row.Scan(&m.ChannelID, &m.MsgID, &m.FromID, &m.Message, &m.MediaType, &m.MediaJSON, &m.EntitiesJSON,
		&m.ReplyToMsgID, &m.TopicID, &m.Views, &m.Forwards, &m.Date, &m.EditDate, &m.Deleted, &m.Pinned); err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	var pts int32
	if err := tx.QueryRow(ctx, `UPDATE channels SET pts = pts + 1 WHERE id = $1 RETURNING pts`, channelID).Scan(&pts); err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	if buildUpdate != nil {
		if updTL, merr := buildUpdate(m, pts); merr == nil && len(updTL) > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO channel_pts_updates (channel_id, pts, update_tl, date) VALUES ($1, $2, $3, $4)`, channelID, pts, updTL, now); err != nil {
				return ChannelMessageRow{}, 0, nil, err
			}
		}
	}
	mRows, err := tx.Query(ctx, `SELECT user_id FROM channel_participants WHERE channel_id = $1`, channelID)
	if err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	var memberIDs []int64
	for mRows.Next() {
		var mid int64
		if serr := mRows.Scan(&mid); serr == nil {
			memberIDs = append(memberIDs, mid)
		}
	}
	mRows.Close()
	if err := tx.Commit(ctx); err != nil {
		return ChannelMessageRow{}, 0, nil, err
	}
	return m, pts, memberIDs, nil
}

func (s *Store) GetChannelPTSDifference(ctx context.Context, channelID int64, fromPTS int32, limit int) ([][]byte, int32, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT pts, update_tl FROM channel_pts_updates
		WHERE channel_id = $1 AND pts > $2
		ORDER BY pts ASC LIMIT $3
	`, channelID, fromPTS, limit)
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

func (s *Store) LogChannelAdminAction(ctx context.Context, channelID, userID int64, action string, details any) {
	b, _ := json.Marshal(details)
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO channel_admin_log (channel_id, user_id, action, details_json) VALUES ($1, $2, $3, $4)
	`, channelID, userID, action, b)
}

func (s *Store) SearchChannelPosts(ctx context.Context, q string, limit int) ([]ChannelMessageRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	pat := "%" + q + "%"
	rows, err := s.pool.Query(ctx, `
		SELECT channel_id, msg_id, from_id, message, media_type, media_json, entities_json,
		       reply_to_msg_id, topic_id, views, forwards, date, edit_date, deleted, pinned
		FROM channel_messages
		WHERE NOT deleted AND message ILIKE $1
		ORDER BY date DESC LIMIT $2
	`, pat, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelMessageRow
	for rows.Next() {
		var m ChannelMessageRow
		if err := rows.Scan(&m.ChannelID, &m.MsgID, &m.FromID, &m.Message, &m.MediaType, &m.MediaJSON, &m.EntitiesJSON,
			&m.ReplyToMsgID, &m.TopicID, &m.Views, &m.Forwards, &m.Date, &m.EditDate, &m.Deleted, &m.Pinned); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
