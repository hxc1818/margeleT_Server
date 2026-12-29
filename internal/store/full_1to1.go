package store

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("not found")

// PeerRef identifies any stored user, chat, or channel peer.
type PeerRef struct {
	PeerType int16 `json:"peer_type"`
	PeerID   int64 `json:"peer_id"`
}

// --- Wave 1: Stickers & Default 3D Sticker Pack ---

type StickerItemRow struct {
	SetID      int64
	DocumentID int64
	Emoticon   string
	SortOrder  int32
}

const (
	Default3DStickerSetID        int64  = 2000000001
	Default3DStickerSetShortName string = "margelet_3d_pack"
	Default3DStickerSetTitle     string = "MargeleT 3D Pack"
)

var default3DStickerEmojis = []struct {
	DocID    int64
	Emoticon string
}{
	{9005001, "🎂"},
	{9005002, "🌟"},
	{9005003, "💎"},
	{9005004, "❤️"},
	{9005005, "🧸"},
	{9005006, "🌹"},
	{9005007, "🏆"},
	{9005008, "👑"},
	{9005009, "🎁"},
	{9005010, "💐"},
	{9005011, "🚀"},
	{9005012, "🍾"},
	{9005013, "💍"},
	{9005014, "🔮"},
	{9005015, "🪄"},
	{9005016, "🎉"},
	{9005017, "🍭"},
	{9005018, "🔥"},
	{9005019, "🦄"},
	{9005020, "💖"},
}

func (s *Store) getStickerSetByID(ctx context.Context, setID int64) (*StickerSetRow, error) {
	var r StickerSetRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, short_name, title, owner_id, is_emoji, is_mask, archived, count
		FROM sticker_sets WHERE id = $1
	`, setID).Scan(&r.ID, &r.AccessHash, &r.ShortName, &r.Title, &r.OwnerID, &r.IsEmoji, &r.IsMask, &r.Archived, &r.Count)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) listStickerItems(ctx context.Context, setID int64) ([]StickerItemRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT set_id, document_id, emoticon, sort_order
		FROM sticker_items WHERE set_id = $1
		ORDER BY sort_order ASC, document_id ASC
	`, setID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []StickerItemRow
	for rows.Next() {
		var it StickerItemRow
		if err := rows.Scan(&it.SetID, &it.DocumentID, &it.Emoticon, &it.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) recountStickerSet(ctx context.Context, setID int64) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sticker_sets
		SET count = (SELECT COUNT(*) FROM sticker_items WHERE set_id = $1)
		WHERE id = $1
	`, setID)
	return err
}

// GetStickerSetWithItems resolves a sticker set by ID or shortName and returns its metadata and items.
func (s *Store) GetStickerSetWithItems(ctx context.Context, setID int64, shortName string) (*StickerSetRow, []StickerItemRow, error) {
	var row *StickerSetRow
	var err error
	if setID != 0 {
		row, err = s.getStickerSetByID(ctx, setID)
	} else if strings.TrimSpace(shortName) != "" {
		row, err = s.GetStickerSetByShortName(ctx, strings.TrimSpace(shortName))
	}
	if err != nil || row == nil {
		return nil, nil, err
	}
	items, err := s.listStickerItems(ctx, row.ID)
	return row, items, err
}

// EnsureDefaultStickerSet guarantees the built-in 20-item 512x512 3D sticker pack exists
// and installs it for userID if they currently have zero installed sets.
func (s *Store) EnsureDefaultStickerSet(ctx context.Context, userID int64) (*StickerSetRow, []StickerItemRow, error) {
	ah := Default3DStickerSetID ^ 0x51a7c3
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sticker_sets (id, access_hash, short_name, title, owner_id, is_emoji, is_mask, count)
		VALUES ($1, $2, $3, $4, 0, FALSE, FALSE, $5)
		ON CONFLICT (id) DO NOTHING
	`, Default3DStickerSetID, ah, Default3DStickerSetShortName, Default3DStickerSetTitle, len(default3DStickerEmojis))
	if err != nil {
		return nil, nil, err
	}
	for idx, it := range default3DStickerEmojis {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO sticker_items (set_id, document_id, emoticon, sort_order)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (set_id, document_id) DO NOTHING
		`, Default3DStickerSetID, it.DocID, it.Emoticon, idx)
	}
	if userID > 0 {
		var installed int
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_sticker_sets WHERE user_id = $1`, userID).Scan(&installed)
		if installed == 0 {
			_ = s.InstallStickerSet(ctx, userID, Default3DStickerSetID, false)
		}
	}
	return s.GetStickerSetWithItems(ctx, Default3DStickerSetID, "")
}

func (s *Store) findSetByDocID(ctx context.Context, ownerID, docID int64) (int64, error) {
	var setID int64
	err := s.pool.QueryRow(ctx, `
		SELECT si.set_id FROM sticker_items si
		JOIN sticker_sets ss ON ss.id = si.set_id
		WHERE si.document_id = $1 AND ($2 = 0 OR ss.owner_id = $2 OR ss.owner_id = 0)
		LIMIT 1
	`, docID, ownerID).Scan(&setID)
	return setID, err
}

func (s *Store) AddStickerToSet(ctx context.Context, ownerID, setID int64, shortName string, docID int64, emoticon string) (*StickerSetRow, []StickerItemRow, error) {
	ss, _, err := s.GetStickerSetWithItems(ctx, setID, shortName)
	if err != nil || ss == nil {
		return nil, nil, ErrNotFound
	}
	if ss.OwnerID != 0 && ss.OwnerID != ownerID {
		return nil, nil, ErrForbidden
	}
	var nextOrder int32
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(sort_order) + 1, 0) FROM sticker_items WHERE set_id = $1`, ss.ID).Scan(&nextOrder)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sticker_items (set_id, document_id, emoticon, sort_order)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (set_id, document_id) DO UPDATE SET emoticon = EXCLUDED.emoticon
	`, ss.ID, docID, emoticon, nextOrder)
	if err != nil {
		return nil, nil, err
	}
	_ = s.recountStickerSet(ctx, ss.ID)
	return s.GetStickerSetWithItems(ctx, ss.ID, "")
}

func (s *Store) RemoveStickerFromSet(ctx context.Context, ownerID, docID int64) (*StickerSetRow, []StickerItemRow, error) {
	setID, err := s.findSetByDocID(ctx, ownerID, docID)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM sticker_items WHERE set_id = $1 AND document_id = $2`, setID, docID)
	_ = s.recountStickerSet(ctx, setID)
	return s.GetStickerSetWithItems(ctx, setID, "")
}

func (s *Store) ChangeStickerPosition(ctx context.Context, ownerID, docID int64, newPos int32) (*StickerSetRow, []StickerItemRow, error) {
	setID, err := s.findSetByDocID(ctx, ownerID, docID)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	items, err := s.listStickerItems(ctx, setID)
	if err != nil {
		return nil, nil, err
	}
	var moved *StickerItemRow
	rest := make([]StickerItemRow, 0, len(items))
	for _, it := range items {
		if it.DocumentID == docID && moved == nil {
			cp := it
			moved = &cp
		} else {
			rest = append(rest, it)
		}
	}
	if moved == nil {
		return nil, nil, ErrNotFound
	}
	idx := int(newPos)
	if idx < 0 {
		idx = 0
	}
	if idx > len(rest) {
		idx = len(rest)
	}
	reordered := make([]StickerItemRow, 0, len(items))
	reordered = append(reordered, rest[:idx]...)
	reordered = append(reordered, *moved)
	reordered = append(reordered, rest[idx:]...)
	for i, it := range reordered {
		_, _ = s.pool.Exec(ctx, `UPDATE sticker_items SET sort_order = $3 WHERE set_id = $1 AND document_id = $2`, setID, it.DocumentID, i)
	}
	return s.GetStickerSetWithItems(ctx, setID, "")
}

func (s *Store) RenameStickerSet(ctx context.Context, ownerID, setID int64, shortName, title string) (*StickerSetRow, []StickerItemRow, error) {
	ss, _, err := s.GetStickerSetWithItems(ctx, setID, shortName)
	if err != nil || ss == nil {
		return nil, nil, ErrNotFound
	}
	if ss.OwnerID != 0 && ss.OwnerID != ownerID {
		return nil, nil, ErrForbidden
	}
	_, err = s.pool.Exec(ctx, `UPDATE sticker_sets SET title = $2 WHERE id = $1`, ss.ID, title)
	if err != nil {
		return nil, nil, err
	}
	return s.GetStickerSetWithItems(ctx, ss.ID, "")
}

func (s *Store) DeleteStickerSet(ctx context.Context, ownerID, setID int64, shortName string) error {
	ss, _, err := s.GetStickerSetWithItems(ctx, setID, shortName)
	if err != nil || ss == nil {
		return nil
	}
	if ss.OwnerID != 0 && ss.OwnerID != ownerID {
		return ErrForbidden
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM sticker_items WHERE set_id = $1`, ss.ID)
	_, _ = s.pool.Exec(ctx, `DELETE FROM user_sticker_sets WHERE set_id = $1`, ss.ID)
	_, err = s.pool.Exec(ctx, `DELETE FROM sticker_sets WHERE id = $1`, ss.ID)
	return err
}

func (s *Store) ChangeStickerEmoji(ctx context.Context, ownerID, docID int64, emoticon string) (*StickerSetRow, []StickerItemRow, error) {
	setID, err := s.findSetByDocID(ctx, ownerID, docID)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	_, err = s.pool.Exec(ctx, `UPDATE sticker_items SET emoticon = $3 WHERE set_id = $1 AND document_id = $2`, setID, docID, emoticon)
	if err != nil {
		return nil, nil, err
	}
	return s.GetStickerSetWithItems(ctx, setID, "")
}

func (s *Store) ReplaceStickerInSet(ctx context.Context, ownerID, oldDocID, newDocID int64, emoticon string) (*StickerSetRow, []StickerItemRow, error) {
	setID, err := s.findSetByDocID(ctx, ownerID, oldDocID)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE sticker_items SET document_id = $3, emoticon = CASE WHEN $4 <> '' THEN $4 ELSE emoticon END
		WHERE set_id = $1 AND document_id = $2
	`, setID, oldDocID, newDocID, emoticon)
	if err != nil {
		return nil, nil, err
	}
	return s.GetStickerSetWithItems(ctx, setID, "")
}

func (s *Store) SearchStickersByEmoji(ctx context.Context, emoticon string) ([]StickerItemRow, error) {
	q := strings.TrimSpace(emoticon)
	rows, err := s.pool.Query(ctx, `
		SELECT set_id, document_id, emoticon, sort_order
		FROM sticker_items
		WHERE ($1 = '' OR emoticon = $1)
		ORDER BY sort_order ASC, document_id ASC
		LIMIT 40
	`, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []StickerItemRow
	for rows.Next() {
		var it StickerItemRow
		if err := rows.Scan(&it.SetID, &it.DocumentID, &it.Emoticon, &it.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// --- Wave 3: Folders & Chatlists ---

type ChatlistInviteRow struct {
	Slug      string
	UserID    int64
	FilterID  int32
	Title     string
	Peers     []PeerRef
	CreatedAt time.Time
}

func (s *Store) SetDialogsFolder(ctx context.Context, userID int64, peers []PeerRef, folderID int32) error {
	for _, p := range peers {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO dialogs (user_id, peer_type, peer_id, folder_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, peer_type, peer_id) DO UPDATE SET folder_id = EXCLUDED.folder_id
		`, userID, p.PeerType, p.PeerID, folderID)
	}
	return nil
}

func (s *Store) UpsertChatlistInvite(ctx context.Context, slug string, userID int64, filterID int32, title string, peers []PeerRef) (*ChatlistInviteRow, error) {
	pj, _ := json.Marshal(peers)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO chatlist_invites (slug, user_id, filter_id, title, peers_json)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, peers_json = EXCLUDED.peers_json
	`, slug, userID, filterID, title, pj)
	if err != nil {
		return nil, err
	}
	return s.GetChatlistInviteBySlug(ctx, slug)
}

func (s *Store) DeleteChatlistInvite(ctx context.Context, userID int64, slug string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM chatlist_invites WHERE slug = $1 AND user_id = $2`, slug, userID)
	return err
}

func (s *Store) ListChatlistInvitesByFilter(ctx context.Context, userID int64, filterID int32) ([]ChatlistInviteRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT slug, user_id, filter_id, title, peers_json, created_at
		FROM chatlist_invites
		WHERE user_id = $1 AND ($2 = 0 OR filter_id = $2)
		ORDER BY created_at DESC
	`, userID, filterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatlistInviteRow
	for rows.Next() {
		var r ChatlistInviteRow
		var pj json.RawMessage
		if err := rows.Scan(&r.Slug, &r.UserID, &r.FilterID, &r.Title, &pj, &r.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(pj, &r.Peers)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetChatlistInviteBySlug(ctx context.Context, slug string) (*ChatlistInviteRow, error) {
	var r ChatlistInviteRow
	var pj json.RawMessage
	err := s.pool.QueryRow(ctx, `
		SELECT slug, user_id, filter_id, title, peers_json, created_at
		FROM chatlist_invites WHERE slug = $1
	`, slug).Scan(&r.Slug, &r.UserID, &r.FilterID, &r.Title, &pj, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(pj, &r.Peers)
	return &r, nil
}

// --- Wave 3: Channels Extended ---

type ChannelAdminLogRow struct {
	ID      int64
	UserID  int64
	Action  string
	Details json.RawMessage
	Date    time.Time
}

func (s *Store) ListChannelAdminLog(ctx context.Context, channelID int64, limit int) ([]ChannelAdminLogRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, action, details_json, date
		FROM channel_admin_log WHERE channel_id = $1
		ORDER BY id DESC LIMIT $2
	`, channelID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelAdminLogRow
	for rows.Next() {
		var r ChannelAdminLogRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.Action, &r.Details, &r.Date); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteChannelHistory(ctx context.Context, channelID int64, maxID int32) (int32, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE channel_messages SET deleted = TRUE
		WHERE channel_id = $1 AND deleted = FALSE AND ($2 <= 0 OR msg_id <= $2)
	`, channelID, maxID)
	return int32(tag.RowsAffected()), err
}

func (s *Store) DeleteChannelParticipantHistory(ctx context.Context, channelID, participantID int64) (int32, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE channel_messages SET deleted = TRUE
		WHERE channel_id = $1 AND deleted = FALSE AND from_id = $2
	`, channelID, participantID)
	return int32(tag.RowsAffected()), err
}

func (s *Store) ListLeftChannels(ctx context.Context, userID int64, offset int32) ([]*ChannelRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id FROM channels c
		WHERE c.deleted = FALSE
		  AND NOT EXISTS (SELECT 1 FROM channel_participants cp WHERE cp.channel_id = c.id AND cp.user_id = $1)
		  AND (
			c.creator_id = $1
			OR EXISTS (SELECT 1 FROM user_kv kv WHERE kv.user_id = $1 AND kv.namespace = 'left_channels' AND kv.key = c.id::text)
		  )
		ORDER BY c.id DESC OFFSET $2 LIMIT 50
	`, userID, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return s.GetChannelsByIDs(ctx, ids)
}

func (s *Store) ListInactiveChannels(ctx context.Context, userID int64) ([]*ChannelRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id FROM channels c
		JOIN channel_participants cp ON cp.channel_id = c.id AND cp.user_id = $1
		WHERE c.deleted = FALSE
		  AND COALESCE((SELECT MAX(cm.date) FROM channel_messages cm WHERE cm.channel_id = c.id), c.date) < NOW() - INTERVAL '30 days'
		ORDER BY c.id DESC LIMIT 50
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return s.GetChannelsByIDs(ctx, ids)
}

type PeerUsernameRow struct {
	Username string
	Active   bool
	Position int32
}

func (s *Store) UpsertPeerUsername(ctx context.Context, ownerType int16, ownerID int64, username string, active bool) error {
	var pos int32
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(position)+1, 0) FROM peer_usernames WHERE owner_type=$1 AND owner_id=$2`, ownerType, ownerID).Scan(&pos)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO peer_usernames (owner_type, owner_id, username, active, position)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (owner_type, owner_id, username) DO UPDATE SET active = EXCLUDED.active
	`, ownerType, ownerID, username, active, pos)
	return err
}

func (s *Store) TogglePeerUsername(ctx context.Context, ownerType int16, ownerID int64, username string, active bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE peer_usernames SET active = $4 WHERE owner_type = $1 AND owner_id = $2 AND LOWER(username) = LOWER($3)
	`, ownerType, ownerID, username, active)
	return err
}

func (s *Store) ReorderPeerUsernames(ctx context.Context, ownerType int16, ownerID int64, order []string) error {
	for i, u := range order {
		_, err := s.pool.Exec(ctx, `
			UPDATE peer_usernames SET position = $4 WHERE owner_type = $1 AND owner_id = $2 AND LOWER(username) = LOWER($3)
		`, ownerType, ownerID, u, i)
		if err != nil {
			return err
		}
	}
	return nil
}

// --- Wave 4: Stories & Contacts ---

type StoryViewRow struct {
	StoryID  int64
	ViewerID int64
	Reaction string
	ViewedAt time.Time
}

func (s *Store) MarkStoriesRead(ctx context.Context, viewerID int64, peerType int16, peerID int64, maxID int32) ([]int32, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, story_id FROM stories
		WHERE peer_type = $1 AND peer_id = $2 AND deleted = FALSE AND story_id <= $3
		ORDER BY story_id ASC
	`, peerType, peerID, maxID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type pair struct {
		pk int64
		id int32
	}
	var pairs []pair
	var readIDs []int32
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.pk, &p.id); err == nil {
			pairs = append(pairs, p)
			readIDs = append(readIDs, p.id)
		}
	}
	for _, p := range pairs {
		tag, _ := s.pool.Exec(ctx, `
			INSERT INTO story_views (story_id, viewer_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, p.pk, viewerID)
		if tag.RowsAffected() > 0 {
			_, _ = s.pool.Exec(ctx, `UPDATE stories SET views_count = views_count + 1 WHERE id = $1`, p.pk)
		}
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO story_peer_state (user_id, peer_id, max_read_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, peer_id) DO UPDATE SET max_read_id = GREATEST(story_peer_state.max_read_id, EXCLUDED.max_read_id)
	`, viewerID, peerID, maxID)
	return readIDs, nil
}

func (s *Store) RecordStoryReaction(ctx context.Context, viewerID int64, peerType int16, peerID int64, storyID int32, reaction string) error {
	var pk int64
	err := s.pool.QueryRow(ctx, `SELECT id FROM stories WHERE peer_type=$1 AND peer_id=$2 AND story_id=$3`, peerType, peerID, storyID).Scan(&pk)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO story_views (story_id, viewer_id, reaction) VALUES ($1, $2, $3)
		ON CONFLICT (story_id, viewer_id) DO UPDATE SET reaction = EXCLUDED.reaction
	`, pk, viewerID, reaction)
	if err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE stories SET reactions_count = (SELECT COUNT(*) FROM story_views WHERE story_id = $1 AND reaction <> '')
		WHERE id = $1
	`, pk)
	return nil
}

func (s *Store) ListStoryViews(ctx context.Context, peerType int16, peerID int64, storyID int32, reactionsOnly bool) ([]StoryViewRow, error) {
	q := `
		SELECT sv.story_id, sv.viewer_id, sv.reaction, sv.viewed_at
		FROM story_views sv
		JOIN stories st ON st.id = sv.story_id
		WHERE st.peer_type = $1 AND st.peer_id = $2 AND st.story_id = $3
	`
	if reactionsOnly {
		q += ` AND sv.reaction <> ''`
	}
	q += ` ORDER BY sv.viewed_at DESC LIMIT 100`
	rows, err := s.pool.Query(ctx, q, peerType, peerID, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoryViewRow
	for rows.Next() {
		var r StoryViewRow
		if err := rows.Scan(&r.StoryID, &r.ViewerID, &r.Reaction, &r.ViewedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) SetStoryPinned(ctx context.Context, peerType int16, peerID int64, ids []int32, pinned bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE stories SET pinned = $4 WHERE peer_type = $1 AND peer_id = $2 AND story_id = ANY($3)
	`, peerType, peerID, ids, pinned)
	return err
}

func (s *Store) SetStoryPinnedToTop(ctx context.Context, peerType int16, peerID int64, ids []int32, pinnedTop bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE stories SET pinned_to_top = $4 WHERE peer_type = $1 AND peer_id = $2 AND story_id = ANY($3)
	`, peerType, peerID, ids, pinnedTop)
	return err
}

func (s *Store) SetStoryPeerHidden(ctx context.Context, userID, peerID int64, hidden bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO story_peer_state (user_id, peer_id, hidden)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, peer_id) DO UPDATE SET hidden = EXCLUDED.hidden
	`, userID, peerID, hidden)
	return err
}

func (s *Store) ListPeerStoryReadMaxIDs(ctx context.Context, viewerID int64, peerIDs []int64) (map[int64]int32, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT peer_id, max_read_id FROM story_peer_state WHERE user_id = $1 AND peer_id = ANY($2)
	`, viewerID, peerIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]int32)
	for rows.Next() {
		var pid int64
		var mid int32
		if err := rows.Scan(&pid, &mid); err == nil {
			out[pid] = mid
		}
	}
	return out, rows.Err()
}

func (s *Store) SearchPublicStories(ctx context.Context, q string, limit int) ([]StoryRow, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT peer_type, peer_id, story_id, from_id, caption, media_json, pinned, views_count, date, expire_date, deleted
		FROM stories WHERE deleted = FALSE AND expire_date > NOW() AND ($1 = '' OR caption ILIKE '%' || $1 || '%')
		ORDER BY date DESC LIMIT $2
	`, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoryRow
	for rows.Next() {
		var r StoryRow
		if err := rows.Scan(&r.PeerType, &r.PeerID, &r.StoryID, &r.FromID, &r.Caption, &r.MediaJSON, &r.Pinned, &r.ViewsCount, &r.Date, &r.ExpireDate, &r.Deleted); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type TopPeerRow struct {
	PeerID int64
	Rating float64
}

func (s *Store) ListTopPeers(ctx context.Context, userID int64, limit int) ([]TopPeerRow, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT peer_id, COUNT(*)::float8 AS rating
		FROM messages
		WHERE owner_id = $1 AND deleted = FALSE AND peer_type = $2
		GROUP BY peer_id
		ORDER BY rating DESC
		LIMIT $3
	`, userID, PeerTypeUser, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TopPeerRow
	for rows.Next() {
		var r TopPeerRow
		if err := rows.Scan(&r.PeerID, &r.Rating); err == nil {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

func (s *Store) SetContactNote(ctx context.Context, userID, targetID int64, note string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO contact_notes (user_id, target_user_id, note, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id, target_user_id) DO UPDATE SET note = EXCLUDED.note, updated_at = NOW()
	`, userID, targetID, note)
	return err
}

func (s *Store) GetContactNote(ctx context.Context, userID, targetID int64) (note string, closeFriend bool, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT note, close_friend FROM contact_notes WHERE user_id = $1 AND target_user_id = $2
	`, userID, targetID).Scan(&note, &closeFriend)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return note, closeFriend, err
}

func (s *Store) IsBlocked(ctx context.Context, ownerID, targetID int64) (bool, error) {
	var blocked bool
	err := s.pool.QueryRow(ctx, `
		SELECT blocked FROM contacts WHERE owner_id = $1 AND contact_user_id = $2
	`, ownerID, targetID).Scan(&blocked)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return blocked, err
}

func (s *Store) IsContact(ctx context.Context, ownerID, targetID int64) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `
		SELECT TRUE FROM contacts WHERE owner_id = $1 AND contact_user_id = $2 AND NOT blocked
	`, ownerID, targetID).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return exists, err
}

func (s *Store) SetBlockedList(ctx context.Context, ownerID int64, blockedIDs []int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE contacts SET blocked = FALSE WHERE owner_id = $1`, ownerID); err != nil {
		return err
	}
	for _, tid := range blockedIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO contacts (owner_id, contact_user_id, blocked) VALUES ($1, $2, TRUE)
			ON CONFLICT (owner_id, contact_user_id) DO UPDATE SET blocked = TRUE
		`, ownerID, tid); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) EditCloseFriends(ctx context.Context, userID int64, friendIDs []int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, _ = tx.Exec(ctx, `UPDATE contact_notes SET close_friend = FALSE WHERE user_id = $1`, userID)
	for _, fid := range friendIDs {
		_, err = tx.Exec(ctx, `
			INSERT INTO contact_notes (user_id, target_user_id, close_friend, updated_at)
			VALUES ($1, $2, TRUE, NOW())
			ON CONFLICT (user_id, target_user_id) DO UPDATE SET close_friend = TRUE, updated_at = NOW()
		`, userID, fid)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteContactsByPhone(ctx context.Context, userID int64, phones []string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM contacts WHERE owner_id = $1 AND phone = ANY($2)`, userID, phones)
	return err
}

// --- Wave 4: Account Notify / Privacy / Passport / WebAuth ---

type NotifySettingsRow struct {
	MuteUntil    int32
	Silent       bool
	ShowPreviews bool
	StoriesMuted bool
	SoundJSON    json.RawMessage
}

func (s *Store) GetNotifySettings(ctx context.Context, userID int64, peerKey string) (*NotifySettingsRow, error) {
	var r NotifySettingsRow
	err := s.pool.QueryRow(ctx, `
		SELECT mute_until, silent, show_previews, stories_muted, sound_json
		FROM user_notify_settings WHERE user_id = $1 AND peer_key = $2
	`, userID, peerKey).Scan(&r.MuteUntil, &r.Silent, &r.ShowPreviews, &r.StoriesMuted, &r.SoundJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return &NotifySettingsRow{ShowPreviews: true}, nil
	}
	return &r, err
}

func (s *Store) SetNotifySettings(ctx context.Context, userID int64, peerKey string, r NotifySettingsRow) error {
	if len(r.SoundJSON) == 0 {
		r.SoundJSON = json.RawMessage(`{}`)
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_notify_settings (user_id, peer_key, mute_until, silent, show_previews, stories_muted, sound_json)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, peer_key) DO UPDATE
		SET mute_until = EXCLUDED.mute_until, silent = EXCLUDED.silent,
		    show_previews = EXCLUDED.show_previews, stories_muted = EXCLUDED.stories_muted,
		    sound_json = EXCLUDED.sound_json
	`, userID, peerKey, r.MuteUntil, r.Silent, r.ShowPreviews, r.StoriesMuted, r.SoundJSON)
	return err
}

func (s *Store) ResetNotifySettings(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_notify_settings WHERE user_id = $1`, userID)
	return err
}

func (s *Store) SetPrivacyRules(ctx context.Context, userID int64, keyName string, rulesJSON []byte) error {
	if len(rulesJSON) == 0 {
		rulesJSON = []byte(`[]`)
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_privacy_rules (user_id, key_name, rules_json, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id, key_name) DO UPDATE SET rules_json = EXCLUDED.rules_json, updated_at = NOW()
	`, userID, keyName, rulesJSON)
	return err
}

func (s *Store) GetPrivacyRules(ctx context.Context, userID int64, keyName string) (json.RawMessage, error) {
	var raw json.RawMessage
	err := s.pool.QueryRow(ctx, `
		SELECT rules_json FROM user_privacy_rules WHERE user_id = $1 AND key_name = $2
	`, userID, keyName).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return raw, err
}

func (s *Store) SaveSecureValue(ctx context.Context, userID int64, typeName string, valJSON []byte) error {
	if len(valJSON) == 0 {
		valJSON = []byte(`{}`)
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_secure_values (user_id, type_name, value_json, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id, type_name) DO UPDATE SET value_json = EXCLUDED.value_json, updated_at = NOW()
	`, userID, typeName, valJSON)
	return err
}

func (s *Store) ListSecureValues(ctx context.Context, userID int64, types []string) (map[string]json.RawMessage, error) {
	var rows pgx.Rows
	var err error
	if len(types) > 0 {
		rows, err = s.pool.Query(ctx, `SELECT type_name, value_json FROM user_secure_values WHERE user_id = $1 AND type_name = ANY($2)`, userID, types)
	} else {
		rows, err = s.pool.Query(ctx, `SELECT type_name, value_json FROM user_secure_values WHERE user_id = $1`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]json.RawMessage)
	for rows.Next() {
		var k string
		var v json.RawMessage
		if err := rows.Scan(&k, &v); err == nil {
			out[k] = v
		}
	}
	return out, rows.Err()
}

func (s *Store) DeleteSecureValue(ctx context.Context, userID int64, types []string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_secure_values WHERE user_id = $1 AND type_name = ANY($2)`, userID, types)
	return err
}

type WebAuthRow struct {
	Hash        int64
	BotID       int64
	Domain      string
	Browser     string
	Platform    string
	IP          string
	Region      string
	DateCreated time.Time
	DateActive  time.Time
}

func (s *Store) ListWebAuthorizations(ctx context.Context, userID int64) ([]WebAuthRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT hash, bot_id, domain, browser, platform, ip, region, date_created, date_active
		FROM web_authorizations WHERE user_id = $1 ORDER BY date_active DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WebAuthRow
	for rows.Next() {
		var r WebAuthRow
		if err := rows.Scan(&r.Hash, &r.BotID, &r.Domain, &r.Browser, &r.Platform, &r.IP, &r.Region, &r.DateCreated, &r.DateActive); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteWebAuthorization(ctx context.Context, userID, hash int64) error {
	if hash == 0 {
		_, err := s.pool.Exec(ctx, `DELETE FROM web_authorizations WHERE user_id = $1`, userID)
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM web_authorizations WHERE user_id = $1 AND hash = $2`, userID, hash)
	return err
}

func (s *Store) ChangeUserPhone(ctx context.Context, userID int64, newPhone string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET phone = $2 WHERE id = $1`, userID, newPhone)
	return err
}

// --- Wave 5: Messages / Calls / Bots / Payments / Stats / Communities / Feed / Wallet NFT ---

func (s *Store) CountMessagesByFilter(ctx context.Context, ownerID int64, pt int16, pid int64, filterKind string) (int32, error) {
	cond := "deleted = FALSE"
	switch filterKind {
	case "photo":
		cond += " AND media_type = 'photo'"
	case "video":
		cond += " AND media_type IN ('video', 'round')"
	case "document":
		cond += " AND media_type = 'document'"
	case "voice":
		cond += " AND media_type IN ('voice', 'round')"
	case "music":
		cond += " AND media_type = 'audio'"
	case "gif":
		cond += " AND media_type IN ('gif', 'animation')"
	case "url":
		cond += " AND message ~* 'https?://'"
	case "pinned":
		var cnt int32
		err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM pinned_messages WHERE peer_type = $1 AND peer_id = $2`, pt, pid).Scan(&cnt)
		return cnt, err
	}
	var cnt int32
	if pt == PeerTypeChannel {
		err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM channel_messages WHERE channel_id = $1 AND `+cond, pid).Scan(&cnt)
		return cnt, err
	}
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM messages WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND `+cond, ownerID, pt, pid).Scan(&cnt)
	return cnt, err
}

func (s *Store) MarkMessagesFlag(ctx context.Context, ownerID int64, pt int16, pid int64, flagCol string, ids []int32) (int32, error) {
	if flagCol != "contents_read" && flagCol != "mentions_read" && flagCol != "reactions_read" {
		return 0, nil
	}
	var q string
	var args []any
	if len(ids) > 0 {
		q = fmt.Sprintf(`UPDATE messages SET %s = TRUE WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND msg_id = ANY($4) AND NOT %s`, flagCol, flagCol)
		args = []any{ownerID, pt, pid, ids}
	} else {
		q = fmt.Sprintf(`UPDATE messages SET %s = TRUE WHERE owner_id = $1 AND peer_type = $2 AND peer_id = $3 AND NOT %s`, flagCol, flagCol)
		args = []any{ownerID, pt, pid}
	}
	tag, err := s.pool.Exec(ctx, q, args...)
	return int32(tag.RowsAffected()), err
}

func (s *Store) ReorderPinnedDialogs(ctx context.Context, userID int64, folderID int32, peers []PeerRef) error {
	for i, p := range peers {
		_, _ = s.pool.Exec(ctx, `
			UPDATE dialogs SET pinned = TRUE, pin_order = $5
			WHERE user_id = $1 AND folder_id = $2 AND peer_type = $3 AND peer_id = $4
		`, userID, folderID, p.PeerType, p.PeerID, i)
	}
	return nil
}

func (s *Store) DeleteCallHistory(ctx context.Context, userID int64) (int32, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM phone_calls WHERE admin_id = $1 OR participant_id = $1`, userID)
	return int32(tag.RowsAffected()), err
}

func (s *Store) InviteGroupCallParticipants(ctx context.Context, callID int64, userIDs []int64) error {
	for _, uid := range userIDs {
		src := int32(binary.BigEndian.Uint32(sha256.New().Sum([]byte(fmt.Sprintf("%d:%d", callID, uid)))[:4]) & 0x7fffffff)
		if src == 0 {
			src = int32(uid & 0x7fffffff)
		}
		_, err := s.pool.Exec(ctx, `
			INSERT INTO group_call_participants (call_id, peer_type, peer_id, source, muted)
			VALUES ($1, $2, $3, $4, TRUE)
			ON CONFLICT DO NOTHING
		`, callID, PeerTypeUser, uid, src)
		if err != nil {
			return err
		}
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE group_calls SET participants_count = (SELECT COUNT(*) FROM group_call_participants WHERE call_id = $1), version = version + 1
		WHERE id = $1
	`, callID)
	return nil
}

func (s *Store) SetGroupCallPresentation(ctx context.Context, callID, userID int64, active bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE group_call_participants SET presentation_active = $4
		WHERE call_id = $1 AND peer_type = $2 AND peer_id = $3
	`, callID, PeerTypeUser, userID, active)
	return err
}

func (s *Store) SetGroupCallInviteHash(ctx context.Context, callID int64, hash string) (string, error) {
	_, err := s.pool.Exec(ctx, `UPDATE group_calls SET invite_hash = $2 WHERE id = $1`, callID, hash)
	return hash, err
}

func (s *Store) SetBotMenuButton(ctx context.Context, botUserID int64, menuJSON []byte) error {
	tag, err := s.pool.Exec(ctx, `UPDATE bots SET menu_button_json = $2 WHERE user_id = $1`, botUserID, menuJSON)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		_, err = s.pool.Exec(ctx, `
			INSERT INTO user_kv (user_id, namespace, key, value_json, updated_at)
			VALUES ($1, 'bot_menu_button', 'default', $2, NOW())
			ON CONFLICT (user_id, namespace, key) DO UPDATE SET value_json = EXCLUDED.value_json, updated_at = NOW()
		`, botUserID, menuJSON)
	}
	return err
}

func (s *Store) GetBotMenuButton(ctx context.Context, botUserID int64) (json.RawMessage, error) {
	var raw json.RawMessage
	err := s.pool.QueryRow(ctx, `SELECT menu_button_json FROM bots WHERE user_id = $1`, botUserID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		var kvRaw json.RawMessage
		kerr := s.pool.QueryRow(ctx, `SELECT value_json FROM user_kv WHERE user_id = $1 AND namespace = 'bot_menu_button' AND key = 'default'`, botUserID).Scan(&kvRaw)
		if errors.Is(kerr, pgx.ErrNoRows) {
			return json.RawMessage(`{}`), nil
		}
		return kvRaw, kerr
	}
	return raw, err
}

func (s *Store) SetBotDefaultRights(ctx context.Context, botUserID int64, isBroadcast bool, rights int32) error {
	col := "default_group_rights"
	if isBroadcast {
		col = "default_broadcast_rights"
	}
	_, err := s.pool.Exec(ctx, fmt.Sprintf(`UPDATE bots SET %s = $2 WHERE user_id = $1`, col), botUserID, rights)
	return err
}

func (s *Store) ListPopularBots(ctx context.Context, limit int) ([]BotRow, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT user_id, owner_id, token, description, about, commands_json, webhook_url, created_at
		FROM bots ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BotRow
	for rows.Next() {
		var b BotRow
		if err := rows.Scan(&b.UserID, &b.OwnerID, &b.Token, &b.Description, &b.About, &b.CommandsJSON, &b.WebhookURL, &b.CreatedAt); err == nil {
			out = append(out, b)
		}
	}
	return out, rows.Err()
}

type StarRefConnectionRow struct {
	ID                 int64
	UserID             int64
	PeerType           int16
	PeerID             int64
	BotID              int64
	CommissionPermille int32
	DurationMonths     int32
	URL                string
	Revenue            int64
	Revoked            bool
	CreatedAt          time.Time
}

func (s *Store) CreateStarRefConnection(ctx context.Context, userID int64, pt int16, pid, botID int64, permille, months int32, url string) (*StarRefConnectionRow, error) {
	var r StarRefConnectionRow
	err := s.pool.QueryRow(ctx, `
		INSERT INTO star_ref_connections (user_id, peer_type, peer_id, bot_id, commission_permille, duration_months, url)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, peer_type, peer_id, bot_id, commission_permille, duration_months, url, revenue, revoked, created_at
	`, userID, pt, pid, botID, permille, months, url).Scan(
		&r.ID, &r.UserID, &r.PeerType, &r.PeerID, &r.BotID, &r.CommissionPermille, &r.DurationMonths, &r.URL, &r.Revenue, &r.Revoked, &r.CreatedAt,
	)
	return &r, err
}

func (s *Store) EditStarRefConnection(ctx context.Context, userID int64, link string, revoked bool) (*StarRefConnectionRow, error) {
	var r StarRefConnectionRow
	err := s.pool.QueryRow(ctx, `
		UPDATE star_ref_connections SET revoked = $3 WHERE user_id = $1 AND url = $2
		RETURNING id, user_id, peer_type, peer_id, bot_id, commission_permille, duration_months, url, revenue, revoked, created_at
	`, userID, link, revoked).Scan(
		&r.ID, &r.UserID, &r.PeerType, &r.PeerID, &r.BotID, &r.CommissionPermille, &r.DurationMonths, &r.URL, &r.Revenue, &r.Revoked, &r.CreatedAt,
	)
	return &r, err
}

func (s *Store) ListStarRefConnections(ctx context.Context, userID int64, pt int16, pid int64) ([]StarRefConnectionRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, peer_type, peer_id, bot_id, commission_permille, duration_months, url, revenue, revoked, created_at
		FROM star_ref_connections
		WHERE user_id = $1 AND ($2 = 0 OR (peer_type = $2 AND peer_id = $3))
		ORDER BY created_at DESC
	`, userID, pt, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StarRefConnectionRow
	for rows.Next() {
		var r StarRefConnectionRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.PeerType, &r.PeerID, &r.BotID, &r.CommissionPermille, &r.DurationMonths, &r.URL, &r.Revenue, &r.Revoked, &r.CreatedAt); err == nil {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

type ExportedInvoiceRow struct {
	Slug        string
	UserID      int64
	PayloadJSON json.RawMessage
	URL         string
}

func (s *Store) SaveExportedInvoice(ctx context.Context, slug string, userID int64, payload any, url string) error {
	b, _ := json.Marshal(payload)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO exported_invoices (slug, user_id, payload_json, url) VALUES ($1, $2, $3, $4)
		ON CONFLICT (slug) DO NOTHING
	`, slug, userID, b, url)
	return err
}

func (s *Store) GetExportedInvoice(ctx context.Context, slug string) (*ExportedInvoiceRow, error) {
	var r ExportedInvoiceRow
	err := s.pool.QueryRow(ctx, `
		SELECT slug, user_id, payload_json, url FROM exported_invoices WHERE slug = $1
	`, slug).Scan(&r.Slug, &r.UserID, &r.PayloadJSON, &r.URL)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

func (s *Store) GetRealMessageStats(ctx context.Context, pt int16, pid int64, msgID int32) (views, forwards, reactions int32) {
	_ = s.pool.QueryRow(ctx, `SELECT views, forwards FROM message_view_counts WHERE peer_type=$1 AND peer_id=$2 AND msg_id=$3`, pt, pid, msgID).Scan(&views, &forwards)
	if views == 0 && pt == PeerTypeChannel {
		_ = s.pool.QueryRow(ctx, `SELECT views, forwards FROM channel_messages WHERE channel_id=$1 AND msg_id=$2`, pid, msgID).Scan(&views, &forwards)
	}
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM message_reactions WHERE peer_type=$1 AND peer_id=$2 AND msg_id=$3`, pt, pid, msgID).Scan(&reactions)
	return views, forwards, reactions
}

func (s *Store) GetRealPollOptionCounts(ctx context.Context, pollID int64) (map[string]int32, error) {
	rows, err := s.pool.Query(ctx, `SELECT options FROM poll_votes WHERE poll_id = $1`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := make(map[string]int32)
	for rows.Next() {
		var opts []string
		if err := rows.Scan(&opts); err == nil {
			for _, o := range opts {
				counts[o]++
			}
		}
	}
	return counts, rows.Err()
}

func (s *Store) SetCommunityPeerStatus(ctx context.Context, communityID int64, pt int16, pid int64, status string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO community_peers (community_id, peer_type, peer_id, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (community_id, peer_type, peer_id) DO UPDATE SET status = EXCLUDED.status
	`, communityID, pt, pid, status)
	return err
}

func (s *Store) ListCommunityPeers(ctx context.Context, communityID int64, status string) ([]PeerRef, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT peer_type, peer_id FROM community_peers
		WHERE community_id = $1 AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC
	`, communityID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PeerRef
	for rows.Next() {
		var p PeerRef
		if err := rows.Scan(&p.PeerType, &p.PeerID); err == nil {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}

func (s *Store) ListUserJoinedChannels(ctx context.Context, userID int64) ([]*ChannelRow, error) {
	ids, err := s.ListChannelIDsForUser(ctx, userID)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return s.GetChannelsByIDs(ctx, ids)
}

func (s *Store) SetFeedPostReaction(ctx context.Context, userID, channelID int64, msgID int32, reaction int16) error {
	if reaction == 0 {
		_, err := s.pool.Exec(ctx, `DELETE FROM feed_post_reactions WHERE user_id=$1 AND channel_id=$2 AND msg_id=$3`, userID, channelID, msgID)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO feed_post_reactions (user_id, channel_id, msg_id, reaction, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id, channel_id, msg_id) DO UPDATE SET reaction = EXCLUDED.reaction, updated_at = NOW()
	`, userID, channelID, msgID, reaction)
	return err
}

func (s *Store) SetFeedHiddenChannel(ctx context.Context, userID, channelID int64, hidden bool) error {
	if !hidden {
		_, err := s.pool.Exec(ctx, `DELETE FROM feed_hidden_channels WHERE user_id=$1 AND channel_id=$2`, userID, channelID)
		return err
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO feed_hidden_channels (user_id, channel_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, channelID)
	return err
}

func (s *Store) ListFeedHiddenChannels(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT channel_id FROM feed_hidden_channels WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

func (s *Store) AddEphemeralMessage(ctx context.Context, pt int16, pid, senderID int64, msg string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO ephemeral_messages (peer_type, peer_id, sender_id, message) VALUES ($1, $2, $3, $4) RETURNING id
	`, pt, pid, senderID, msg).Scan(&id)
	return id, err
}

func (s *Store) EditEphemeralMessage(ctx context.Context, id int64, msg string) error {
	_, err := s.pool.Exec(ctx, `UPDATE ephemeral_messages SET message = $2 WHERE id = $1`, id, msg)
	return err
}

func (s *Store) DeleteEphemeralMessage(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM ephemeral_messages WHERE id = $1`, id)
	return err
}

func (s *Store) SetEphemeralWelcome(ctx context.Context, userID, peerID int64, text string) error {
	if text == "" {
		if peerID == 0 {
			_, err := s.pool.Exec(ctx, `DELETE FROM ephemeral_welcome WHERE user_id = $1`, userID)
			return err
		}
		_, err := s.pool.Exec(ctx, `DELETE FROM ephemeral_welcome WHERE user_id = $1 AND peer_id = $2`, userID, peerID)
		return err
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO ephemeral_welcome (user_id, peer_id, text, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id, peer_id) DO UPDATE SET text = EXCLUDED.text, updated_at = NOW()
	`, userID, peerID, text)
	return err
}

type WelcomeMessageRow struct {
	PeerID int64
	Text   string
}

func (s *Store) ListEphemeralWelcome(ctx context.Context, userID int64) ([]WelcomeMessageRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT peer_id, text FROM ephemeral_welcome WHERE user_id = $1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WelcomeMessageRow
	for rows.Next() {
		var r WelcomeMessageRow
		if err := rows.Scan(&r.PeerID, &r.Text); err == nil {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

type WalletNFTRow struct {
	ID                int64
	Address           string
	CollectionAddress string
	Name              string
}

func (s *Store) ListWalletNFTs(ctx context.Context, userID int64) ([]WalletNFTRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, address, collection_address, name FROM wallet_nfts WHERE user_id = $1 ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WalletNFTRow
	for rows.Next() {
		var r WalletNFTRow
		if err := rows.Scan(&r.ID, &r.Address, &r.CollectionAddress, &r.Name); err == nil {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}
