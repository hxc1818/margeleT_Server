package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Stories
type StoryRow struct {
	PeerType   int16
	PeerID     int64
	StoryID    int32
	FromID     int64
	Caption    string
	MediaJSON  json.RawMessage
	Pinned     bool
	ViewsCount int32
	Date       time.Time
	ExpireDate time.Time
	Deleted    bool
}

func (s *Store) CreateStory(ctx context.Context, peerType int16, peerID, fromID int64, caption string, mediaJSON []byte, pinned bool, periodSec int32) (*StoryRow, error) {
	if len(mediaJSON) == 0 {
		mediaJSON = []byte("{}")
	}
	if periodSec <= 0 {
		periodSec = 86400
	}
	var maxID int32
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(story_id), 0) FROM stories WHERE peer_type = $1 AND peer_id = $2`, peerType, peerID).Scan(&maxID)
	storyID := maxID + 1
	now := time.Now().UTC()
	exp := now.Add(time.Duration(periodSec) * time.Second)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO stories (peer_type, peer_id, story_id, from_id, caption, media_json, pinned, date, expire_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, peerType, peerID, storyID, fromID, caption, mediaJSON, pinned, now, exp)
	if err != nil {
		return nil, err
	}
	return &StoryRow{
		PeerType: peerType, PeerID: peerID, StoryID: storyID, FromID: fromID,
		Caption: caption, MediaJSON: mediaJSON, Pinned: pinned, Date: now, ExpireDate: exp,
	}, nil
}

func (s *Store) ListStories(ctx context.Context, peerType int16, peerID int64, includeExpired bool) ([]StoryRow, error) {
	cond := "NOT deleted AND expire_date > NOW()"
	if includeExpired {
		cond = "NOT deleted"
	}
	rows, err := s.pool.Query(ctx, `
		SELECT peer_type, peer_id, story_id, from_id, caption, media_json, pinned, views_count, date, expire_date, deleted
		FROM stories WHERE peer_type = $1 AND peer_id = $2 AND `+cond+` ORDER BY story_id DESC
	`, peerType, peerID)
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

func (s *Store) DeleteStories(ctx context.Context, peerType int16, peerID int64, ids []int32) error {
	_, err := s.pool.Exec(ctx, `UPDATE stories SET deleted = TRUE WHERE peer_type = $1 AND peer_id = $2 AND story_id = ANY($3)`, peerType, peerID, ids)
	return err
}

func (s *Store) IncrementStoryViews(ctx context.Context, peerType int16, peerID int64, ids []int32) error {
	_, err := s.pool.Exec(ctx, `UPDATE stories SET views_count = views_count + 1 WHERE peer_type = $1 AND peer_id = $2 AND story_id = ANY($3)`, peerType, peerID, ids)
	return err
}

// Stickers
type StickerSetRow struct {
	ID         int64
	AccessHash int64
	ShortName  string
	Title      string
	OwnerID    int64
	IsEmoji    bool
	IsMask     bool
	Archived   bool
	Count      int32
}

func (s *Store) CreateStickerSet(ctx context.Context, ownerID int64, title, shortName string, isEmoji, isMask bool, docIDs []int64, emoticons []string) (*StickerSetRow, error) {
	id, err := s.NextID(ctx, "stickerset_id")
	if err != nil {
		return nil, err
	}
	for id <= 2000000100 {
		id, err = s.NextID(ctx, "stickerset_id")
		if err != nil {
			return nil, err
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	ah := id ^ 0x51a7c3
	_, err = tx.Exec(ctx, `
		INSERT INTO sticker_sets (id, access_hash, short_name, title, owner_id, is_emoji, is_mask, count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, id, ah, shortName, title, ownerID, isEmoji, isMask, len(docIDs))
	if err != nil {
		return nil, err
	}
	for i, docID := range docIDs {
		emo := ""
		if i < len(emoticons) {
			emo = emoticons[i]
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO sticker_items (set_id, document_id, emoticon, sort_order) VALUES ($1, $2, $3, $4)
		`, id, docID, emo, i)
		if err != nil {
			return nil, err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO user_sticker_sets (user_id, set_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, ownerID, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &StickerSetRow{ID: id, AccessHash: ah, ShortName: shortName, Title: title, OwnerID: ownerID, IsEmoji: isEmoji, IsMask: isMask, Count: int32(len(docIDs))}, nil
}

func (s *Store) GetStickerSetByShortName(ctx context.Context, shortName string) (*StickerSetRow, error) {
	var r StickerSetRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, access_hash, short_name, title, owner_id, is_emoji, is_mask, archived, count
		FROM sticker_sets WHERE LOWER(short_name) = LOWER($1)
	`, shortName).Scan(&r.ID, &r.AccessHash, &r.ShortName, &r.Title, &r.OwnerID, &r.IsEmoji, &r.IsMask, &r.Archived, &r.Count)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &r, err
}

// Communities & Chatlists
type CommunityRow struct {
	ID         int64
	AccessHash int64
	Title      string
	About      string
	CreatorID  int64
	CreatedAt  time.Time
}

func (s *Store) CreateCommunity(ctx context.Context, creatorID int64, title, about string) (*CommunityRow, error) {
	id, err := s.NextID(ctx, "community_id")
	if err != nil {
		return nil, err
	}
	ah := id ^ 0x229911
	var c CommunityRow
	err = s.pool.QueryRow(ctx, `
		INSERT INTO communities (id, access_hash, title, about, creator_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, access_hash, title, about, creator_id, created_at
	`, id, ah, title, about, creatorID).Scan(&c.ID, &c.AccessHash, &c.Title, &c.About, &c.CreatorID, &c.CreatedAt)
	return &c, err
}

func (s *Store) ListCommunities(ctx context.Context, userID int64) ([]CommunityRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, access_hash, title, about, creator_id, created_at FROM communities WHERE creator_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CommunityRow
	for rows.Next() {
		var c CommunityRow
		if err := rows.Scan(&c.ID, &c.AccessHash, &c.Title, &c.About, &c.CreatorID, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
