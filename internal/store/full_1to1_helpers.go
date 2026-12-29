package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *Store) IsStoryPeerHidden(ctx context.Context, userID, peerID int64) (bool, error) {
	var hidden bool
	err := s.pool.QueryRow(ctx, `SELECT hidden FROM story_peer_state WHERE user_id = $1 AND peer_id = $2`, userID, peerID).Scan(&hidden)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return hidden, err
}

func (s *Store) SyncDialogMuteUntil(ctx context.Context, userID int64, peerType int16, peerID int64, muteUntil int32) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE dialogs SET mute_until = $1
		WHERE user_id = $2 AND peer_type = $3 AND peer_id = $4`,
		muteUntil, userID, peerType, peerID,
	)
	return err
}

func (s *Store) GetPeerMaxStoryID(ctx context.Context, peerType int16, peerID int64) (int32, error) {
	var maxID int32
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(story_id), 0)
		FROM stories
		WHERE peer_type = $1 AND peer_id = $2 AND deleted = FALSE AND expire_date > NOW()`,
		peerType, peerID,
	).Scan(&maxID)
	return maxID, err
}

func (s *Store) ListDialogUserPeerIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT peer_id FROM dialogs
		WHERE user_id = $1 AND peer_type = $2
		UNION
		SELECT DISTINCT peer_id FROM story_peer_state
		WHERE user_id = $1`, userID, PeerTypeUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil && id != 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

type StoryAlbumRow struct {
	PeerType  int16
	PeerID    int64
	AlbumID   int32
	Title     string
	StoryIDs  []int32
	SortOrder int32
}

func (s *Store) CreateStoryAlbum(ctx context.Context, pt int16, pid int64, title string, storyIDs []int32) (*StoryAlbumRow, error) {
	if storyIDs == nil {
		storyIDs = []int32{}
	}
	var nextID, nextOrder int32
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(album_id), 0) + 1, COALESCE(MAX(sort_order), 0) + 1
		FROM story_albums WHERE peer_type = $1 AND peer_id = $2`, pt, pid).Scan(&nextID, &nextOrder)
	if err != nil {
		return nil, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO story_albums (peer_type, peer_id, album_id, title, story_ids, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		pt, pid, nextID, title, storyIDs, nextOrder,
	)
	if err != nil {
		return nil, err
	}
	return &StoryAlbumRow{
		PeerType:  pt,
		PeerID:    pid,
		AlbumID:   nextID,
		Title:     title,
		StoryIDs:  storyIDs,
		SortOrder: nextOrder,
	}, nil
}

func (s *Store) UpdateStoryAlbum(ctx context.Context, pt int16, pid int64, albumID int32, title *string, delIDs, addIDs, orderIDs *[]int32) (*StoryAlbumRow, error) {
	var row StoryAlbumRow
	row.PeerType = pt
	row.PeerID = pid
	row.AlbumID = albumID
	err := s.pool.QueryRow(ctx, `
		SELECT title, story_ids, sort_order
		FROM story_albums WHERE peer_type = $1 AND peer_id = $2 AND album_id = $3`,
		pt, pid, albumID,
	).Scan(&row.Title, &row.StoryIDs, &row.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if title != nil {
		row.Title = *title
	}
	if delIDs != nil && len(*delIDs) > 0 {
		delSet := make(map[int32]bool, len(*delIDs))
		for _, id := range *delIDs {
			delSet[id] = true
		}
		kept := make([]int32, 0, len(row.StoryIDs))
		for _, id := range row.StoryIDs {
			if !delSet[id] {
				kept = append(kept, id)
			}
		}
		row.StoryIDs = kept
	}
	if addIDs != nil && len(*addIDs) > 0 {
		have := make(map[int32]bool, len(row.StoryIDs))
		for _, id := range row.StoryIDs {
			have[id] = true
		}
		for _, id := range *addIDs {
			if !have[id] {
				have[id] = true
				row.StoryIDs = append(row.StoryIDs, id)
			}
		}
	}
	if orderIDs != nil {
		row.StoryIDs = *orderIDs
	}
	if row.StoryIDs == nil {
		row.StoryIDs = []int32{}
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE story_albums SET title = $1, story_ids = $2
		WHERE peer_type = $3 AND peer_id = $4 AND album_id = $5`,
		row.Title, row.StoryIDs, pt, pid, albumID,
	)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) ReorderStoryAlbums(ctx context.Context, pt int16, pid int64, order []int32) error {
	for idx, aid := range order {
		if _, err := s.pool.Exec(ctx, `
			UPDATE story_albums SET sort_order = $1
			WHERE peer_type = $2 AND peer_id = $3 AND album_id = $4`,
			int32(idx+1), pt, pid, aid,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteStoryAlbum(ctx context.Context, pt int16, pid int64, albumID int32) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM story_albums WHERE peer_type = $1 AND peer_id = $2 AND album_id = $3`,
		pt, pid, albumID,
	)
	return err
}

func (s *Store) ListStoryAlbums(ctx context.Context, pt int16, pid int64) ([]StoryAlbumRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT album_id, title, story_ids, sort_order
		FROM story_albums WHERE peer_type = $1 AND peer_id = $2
		ORDER BY sort_order ASC, album_id ASC`,
		pt, pid,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoryAlbumRow
	for rows.Next() {
		var r StoryAlbumRow
		r.PeerType = pt
		r.PeerID = pid
		if err := rows.Scan(&r.AlbumID, &r.Title, &r.StoryIDs, &r.SortOrder); err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Store) ListStoryAlbumStories(ctx context.Context, pt int16, pid int64, albumID int32, offset, limit int32) ([]StoryRow, int32, error) {
	var storyIDs []int32
	err := s.pool.QueryRow(ctx, `
		SELECT story_ids FROM story_albums
		WHERE peer_type = $1 AND peer_id = $2 AND album_id = $3`,
		pt, pid, albumID,
	).Scan(&storyIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	if len(storyIDs) == 0 {
		return nil, 0, nil
	}
	allRows, err := s.ListStories(ctx, pt, pid, true)
	if err != nil {
		return nil, 0, err
	}
	byID := make(map[int32]StoryRow, len(allRows))
	for _, r := range allRows {
		byID[r.StoryID] = r
	}
	ordered := make([]StoryRow, 0, len(storyIDs))
	for _, id := range storyIDs {
		if r, ok := byID[id]; ok {
			ordered = append(ordered, r)
		}
	}
	total := int32(len(ordered))
	start := int(offset)
	if start < 0 {
		start = 0
	}
	if start > len(ordered) {
		start = len(ordered)
	}
	lim := int(limit)
	if lim <= 0 {
		lim = 50
	}
	end := start + lim
	if end > len(ordered) {
		end = len(ordered)
	}
	return ordered[start:end], total, nil
}
