package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

// RemoteStickerFileRow tracks an externally bridged Telegram sticker/emoji document
// and its lazily populated local BlobStore cache key.
type RemoteStickerFileRow struct {
	DocID         int64
	SetID         int64
	RemoteFileID  string
	ThumbFileID   string
	ThumbWidth    int32
	ThumbHeight   int32
	ThumbFileSize int64
	MimeType      string
	Width         int32
	Height        int32
	Emoticon      string
	IsAnimated    bool
	IsVideo       bool
	IsEmoji       bool
	CachedBlobKey string
	FileSize      int64
}

// UpsertBridgedStickerSet stores or refreshes a bridged sticker set, its items,
// and its remote file mappings without clobbering already-cached blob keys.
func (s *Store) UpsertBridgedStickerSet(
	ctx context.Context,
	set StickerSetRow,
	items []StickerItemRow,
	files []RemoteStickerFileRow,
) (*StickerSetRow, []StickerItemRow, error) {
	short := strings.TrimSpace(set.ShortName)
	if short == "" {
		return nil, nil, ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	effID := set.ID
	var existingID int64
	err = tx.QueryRow(ctx, `
		SELECT id FROM sticker_sets
		WHERE id = $1 OR LOWER(short_name) = LOWER($2)
		LIMIT 1
	`, set.ID, short).Scan(&existingID)
	if err == nil && existingID != 0 {
		effID = existingID
		_, err = tx.Exec(ctx, `
			UPDATE sticker_sets
			SET title = $2, is_emoji = $3, is_mask = $4, count = $5
			WHERE id = $1
		`, effID, set.Title, set.IsEmoji, set.IsMask, len(items))
	} else {
		_, err = tx.Exec(ctx, `
			INSERT INTO sticker_sets (id, access_hash, short_name, title, owner_id, is_emoji, is_mask, archived, count)
			VALUES ($1, $2, $3, $4, 0, $5, $6, FALSE, $7)
			ON CONFLICT (id) DO UPDATE SET
				short_name = EXCLUDED.short_name,
				title = EXCLUDED.title,
				is_emoji = EXCLUDED.is_emoji,
				is_mask = EXCLUDED.is_mask,
				count = EXCLUDED.count
		`, effID, set.AccessHash, short, set.Title, set.IsEmoji, set.IsMask, len(items))
	}
	if err != nil {
		return nil, nil, err
	}

	for idx, it := range items {
		emo := strings.TrimSpace(it.Emoticon)
		if emo == "" {
			emo = "😀"
		}
		order := it.SortOrder
		if order == 0 && idx > 0 {
			order = int32(idx)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO sticker_items (set_id, document_id, emoticon, sort_order)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (set_id, document_id) DO UPDATE SET
				emoticon = EXCLUDED.emoticon,
				sort_order = EXCLUDED.sort_order
		`, effID, it.DocumentID, emo, order); err != nil {
			return nil, nil, err
		}
	}

	for _, f := range files {
		mime := strings.TrimSpace(f.MimeType)
		if mime == "" {
			mime = "image/webp"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO remote_sticker_files (
				doc_id, set_id, remote_file_id, thumb_file_id, thumb_width, thumb_height, thumb_file_size,
				mime_type, width, height, emoticon, is_animated, is_video, is_emoji,
				cached_blob_key, file_size
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
			ON CONFLICT (doc_id) DO UPDATE SET
				set_id = EXCLUDED.set_id,
				remote_file_id = EXCLUDED.remote_file_id,
				thumb_file_id = CASE WHEN EXCLUDED.thumb_file_id <> '' THEN EXCLUDED.thumb_file_id ELSE remote_sticker_files.thumb_file_id END,
				thumb_width = CASE WHEN EXCLUDED.thumb_width > 0 THEN EXCLUDED.thumb_width ELSE remote_sticker_files.thumb_width END,
				thumb_height = CASE WHEN EXCLUDED.thumb_height > 0 THEN EXCLUDED.thumb_height ELSE remote_sticker_files.thumb_height END,
				thumb_file_size = CASE WHEN EXCLUDED.thumb_file_size > 0 THEN EXCLUDED.thumb_file_size ELSE remote_sticker_files.thumb_file_size END,
				mime_type = EXCLUDED.mime_type,
				width = EXCLUDED.width,
				height = EXCLUDED.height,
				emoticon = EXCLUDED.emoticon,
				is_animated = EXCLUDED.is_animated,
				is_video = EXCLUDED.is_video,
				is_emoji = EXCLUDED.is_emoji,
				file_size = CASE WHEN EXCLUDED.file_size > 0 THEN EXCLUDED.file_size ELSE remote_sticker_files.file_size END
		`, f.DocID, effID, f.RemoteFileID, f.ThumbFileID, f.ThumbWidth, f.ThumbHeight, f.ThumbFileSize, mime, f.Width, f.Height, f.Emoticon, f.IsAnimated, f.IsVideo, f.IsEmoji, f.CachedBlobKey, f.FileSize); err != nil {
			return nil, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return s.GetStickerSetWithItems(ctx, effID, "")
}

// GetRemoteStickerFile resolves bridged metadata by document ID.
func (s *Store) GetRemoteStickerFile(ctx context.Context, docID int64) (*RemoteStickerFileRow, error) {
	if docID == 0 {
		return nil, nil
	}
	var r RemoteStickerFileRow
	err := s.pool.QueryRow(ctx, `
		SELECT doc_id, set_id, remote_file_id, thumb_file_id, thumb_width, thumb_height, thumb_file_size,
		       mime_type, width, height, emoticon, is_animated, is_video, is_emoji,
		       cached_blob_key, file_size
		FROM remote_sticker_files WHERE doc_id = $1
	`, docID).Scan(
		&r.DocID, &r.SetID, &r.RemoteFileID, &r.ThumbFileID, &r.ThumbWidth, &r.ThumbHeight, &r.ThumbFileSize,
		&r.MimeType, &r.Width, &r.Height, &r.Emoticon, &r.IsAnimated, &r.IsVideo, &r.IsEmoji,
		&r.CachedBlobKey, &r.FileSize,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ListRemoteStickerFilesByIDs batch-loads bridged file rows for a list of document IDs.
func (s *Store) ListRemoteStickerFilesByIDs(ctx context.Context, docIDs []int64) (map[int64]*RemoteStickerFileRow, error) {
	out := make(map[int64]*RemoteStickerFileRow)
	if len(docIDs) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT doc_id, set_id, remote_file_id, thumb_file_id, thumb_width, thumb_height, thumb_file_size,
		       mime_type, width, height, emoticon, is_animated, is_video, is_emoji,
		       cached_blob_key, file_size
		FROM remote_sticker_files WHERE doc_id = ANY($1)
	`, docIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r RemoteStickerFileRow
		if err := rows.Scan(
			&r.DocID, &r.SetID, &r.RemoteFileID, &r.ThumbFileID, &r.ThumbWidth, &r.ThumbHeight, &r.ThumbFileSize,
			&r.MimeType, &r.Width, &r.Height, &r.Emoticon, &r.IsAnimated, &r.IsVideo, &r.IsEmoji,
			&r.CachedBlobKey, &r.FileSize,
		); err != nil {
			return nil, err
		}
		cp := r
		out[r.DocID] = &cp
	}
	return out, rows.Err()
}

// ListRemoteStickerFilesBySet loads all bridged file rows belonging to a set.
func (s *Store) ListRemoteStickerFilesBySet(ctx context.Context, setID int64) (map[int64]*RemoteStickerFileRow, error) {
	out := make(map[int64]*RemoteStickerFileRow)
	if setID == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT doc_id, set_id, remote_file_id, thumb_file_id, thumb_width, thumb_height, thumb_file_size,
		       mime_type, width, height, emoticon, is_animated, is_video, is_emoji,
		       cached_blob_key, file_size
		FROM remote_sticker_files WHERE set_id = $1
	`, setID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r RemoteStickerFileRow
		if err := rows.Scan(
			&r.DocID, &r.SetID, &r.RemoteFileID, &r.ThumbFileID, &r.ThumbWidth, &r.ThumbHeight, &r.ThumbFileSize,
			&r.MimeType, &r.Width, &r.Height, &r.Emoticon, &r.IsAnimated, &r.IsVideo, &r.IsEmoji,
			&r.CachedBlobKey, &r.FileSize,
		); err != nil {
			return nil, err
		}
		cp := r
		out[r.DocID] = &cp
	}
	return out, rows.Err()
}

// MarkRemoteStickerCached records the local BlobStore key and exact byte size after download.
func (s *Store) MarkRemoteStickerCached(ctx context.Context, docID int64, blobKey string, fileSize int64) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE remote_sticker_files
		SET cached_blob_key = $2, file_size = $3
		WHERE doc_id = $1
	`, docID, blobKey, fileSize)
	return err
}

// IsStickerSetInstalled reports whether userID has installed setID.
func (s *Store) IsStickerSetInstalled(ctx context.Context, userID, setID int64) (bool, error) {
	if userID <= 0 || setID == 0 {
		return false, nil
	}
	var dummy int
	err := s.pool.QueryRow(ctx, `
		SELECT 1 FROM user_sticker_sets WHERE user_id = $1 AND set_id = $2 LIMIT 1
	`, userID, setID).Scan(&dummy)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ListInstalledEmojiStickerSets returns installed custom-emoji sticker sets for userID.
func (s *Store) ListInstalledEmojiStickerSets(ctx context.Context, userID int64) ([]StickerSetRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ss.id, ss.access_hash, ss.short_name, ss.title, ss.owner_id, ss.is_emoji, ss.is_mask, uss.archived, ss.count
		FROM user_sticker_sets uss
		JOIN sticker_sets ss ON ss.id = uss.set_id
		WHERE uss.user_id = $1 AND ss.is_emoji = TRUE
		ORDER BY ss.id ASC
	`, userID)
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

// SearchStickerSetsFiltered searches local sticker or custom-emoji sets by title or short name.
func (s *Store) SearchStickerSetsFiltered(ctx context.Context, query string, isEmoji bool, limit int) ([]StickerSetRow, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	q := strings.TrimSpace(query)
	rows, err := s.pool.Query(ctx, `
		SELECT id, access_hash, short_name, title, owner_id, is_emoji, is_mask, archived, count
		FROM sticker_sets
		WHERE is_emoji = $2
		  AND ($1 = '' OR title ILIKE '%' || $1 || '%' OR short_name ILIKE '%' || $1 || '%')
		ORDER BY id DESC
		LIMIT $3
	`, q, isEmoji, limit)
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

// SearchCustomEmojiItems searches locally known custom-emoji documents matching emoticon.
func (s *Store) SearchCustomEmojiItems(ctx context.Context, emoticon string, limit int) ([]RemoteStickerFileRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 40
	}
	q := strings.TrimSpace(emoticon)
	rows, err := s.pool.Query(ctx, `
		SELECT doc_id, set_id, remote_file_id, thumb_file_id, mime_type,
		       width, height, emoticon, is_animated, is_video, is_emoji,
		       cached_blob_key, file_size
		FROM remote_sticker_files
		WHERE is_emoji = TRUE AND ($1 = '' OR emoticon = $1)
		ORDER BY created_at DESC, doc_id ASC
		LIMIT $2
	`, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RemoteStickerFileRow
	for rows.Next() {
		var r RemoteStickerFileRow
		if err := rows.Scan(
			&r.DocID, &r.SetID, &r.RemoteFileID, &r.ThumbFileID, &r.MimeType,
			&r.Width, &r.Height, &r.Emoticon, &r.IsAnimated, &r.IsVideo, &r.IsEmoji,
			&r.CachedBlobKey, &r.FileSize,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
