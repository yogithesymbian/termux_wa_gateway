package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var gatewayTimezone = time.FixedZone("Asia/Makassar", 8*60*60)

type stateStore struct {
	db *sql.DB
}

func openStateStore(ctx context.Context, path string) (*stateStore, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS daily_replies (
			sender TEXT NOT NULL,
			local_day TEXT NOT NULL,
			replied_at TEXT NOT NULL,
			PRIMARY KEY (sender, local_day)
		);
		CREATE TABLE IF NOT EXISTS posted_status_messages (
			message_id TEXT PRIMARY KEY,
			group_jid TEXT NOT NULL,
			posted_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS skipped_status_images (
			message_id TEXT PRIMARY KEY,
			group_jid TEXT NOT NULL,
			image_message BLOB NOT NULL,
			media_type TEXT NOT NULL DEFAULT 'image',
			reason TEXT NOT NULL,
			skipped_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS observed_status_videos (
			message_id TEXT PRIMARY KEY,
			group_jid TEXT NOT NULL,
			video_message BLOB NOT NULL,
			local_day TEXT NOT NULL,
			observed_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS ai_daily_requests (
			local_day TEXT PRIMARY KEY,
			request_count INTEGER NOT NULL
		);
		CREATE TABLE IF NOT EXISTS quick_reply_messages (
			message_id TEXT PRIMARY KEY,
			chat_jid TEXT NOT NULL,
			created_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS button_followups (
			sender TEXT NOT NULL,
			local_day TEXT NOT NULL,
			replied_at TEXT NOT NULL,
			PRIMARY KEY (sender, local_day)
		);
	`)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create daily reply state: %w", err)
	}
	if err := ensureColumn(ctx, db, "skipped_status_images", "media_type", "TEXT NOT NULL DEFAULT 'image'"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate status media state: %w", err)
	}
	return &stateStore{db: db}, nil
}

func ensureColumn(ctx context.Context, db *sql.DB, table, column, definition string) error {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info("+table+")")
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		if name == column {
			return rows.Close()
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+column+" "+definition)
	return err
}

type skippedStatusMedia struct {
	messageID string
	groupJID  string
	message   []byte
	mediaType string
	reason    string
}

func (s *stateStore) saveSkippedStatus(ctx context.Context, item skippedStatusMedia, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO skipped_status_images
		(message_id, group_jid, image_message, media_type, reason, skipped_at) VALUES (?, ?, ?, ?, ?, ?)`,
		item.messageID, item.groupJID, item.message, item.mediaType, item.reason, at.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *stateStore) statusSkipped(ctx context.Context, messageID string) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM skipped_status_images WHERE message_id = ?`, messageID).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *stateStore) latestSkippedStatus(ctx context.Context, groupJID string) (skippedStatusMedia, bool, error) {
	var item skippedStatusMedia
	err := s.db.QueryRowContext(ctx, `SELECT s.message_id, s.group_jid, s.image_message, s.media_type, s.reason
		FROM skipped_status_images s LEFT JOIN posted_status_messages p ON p.message_id = s.message_id
		WHERE s.group_jid = ? AND p.message_id IS NULL ORDER BY s.skipped_at DESC, s.rowid DESC LIMIT 1`, groupJID).
		Scan(&item.messageID, &item.groupJID, &item.message, &item.mediaType, &item.reason)
	if err == sql.ErrNoRows {
		return item, false, nil
	}
	return item, err == nil, err
}

type observedStatusVideo struct {
	messageID string
	groupJID  string
	message   []byte
}

func (s *stateStore) saveObservedStatusVideo(ctx context.Context, item observedStatusVideo, at time.Time) error {
	day := localDay(at)
	if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO observed_status_videos
		(message_id, group_jid, video_message, local_day, observed_at) VALUES (?, ?, ?, ?, ?)`,
		item.messageID, item.groupJID, item.message, day, at.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	cutoff := localDay(at.In(gatewayTimezone).AddDate(0, 0, -7))
	_, err := s.db.ExecContext(ctx, `DELETE FROM observed_status_videos WHERE local_day < ?`, cutoff)
	return err
}

func (s *stateStore) earliestObservedStatusVideo(ctx context.Context, groupJID string, at time.Time) (observedStatusVideo, bool, error) {
	var item observedStatusVideo
	err := s.db.QueryRowContext(ctx, `SELECT v.message_id, v.group_jid, v.video_message
		FROM observed_status_videos v LEFT JOIN posted_status_messages p ON p.message_id = v.message_id
		WHERE v.group_jid = ? AND v.local_day = ? AND p.message_id IS NULL
		ORDER BY v.observed_at ASC, v.rowid ASC LIMIT 1`, groupJID, localDay(at)).
		Scan(&item.messageID, &item.groupJID, &item.message)
	if err == sql.ErrNoRows {
		return item, false, nil
	}
	return item, err == nil, err
}

func (s *stateStore) deleteObservedStatusVideo(ctx context.Context, messageID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM observed_status_videos WHERE message_id = ?`, messageID)
	return err
}

func (s *stateStore) deleteSkippedStatus(ctx context.Context, messageID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM skipped_status_images WHERE message_id = ?`, messageID)
	return err
}

// claimAIRequest counts an attempt before contacting OpenAI, so a process
// restart cannot reset the daily cap. A failed API call still uses one slot.
func (s *stateStore) claimAIRequest(ctx context.Context, at time.Time, limit int) (bool, error) {
	if s == nil || s.db == nil || limit < 1 {
		return false, nil
	}
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO ai_daily_requests (local_day, request_count) VALUES (?, 1)
		ON CONFLICT(local_day) DO UPDATE SET request_count = request_count + 1
		WHERE request_count < ?
	`, localDay(at), limit)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}

func (s *stateStore) statusPosted(ctx context.Context, messageID string) (bool, error) {
	if s == nil || s.db == nil {
		return false, nil
	}
	var found int
	err := s.db.QueryRowContext(ctx,
		"SELECT 1 FROM posted_status_messages WHERE message_id = ?", messageID,
	).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *stateStore) markStatusPosted(ctx context.Context, messageID, groupJID string, at time.Time) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO posted_status_messages (message_id, group_jid, posted_at)
		VALUES (?, ?, ?)
	`, messageID, groupJID, at.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *stateStore) repliedOn(ctx context.Context, sender string, at time.Time) (bool, error) {
	if s == nil || s.db == nil {
		return false, nil
	}
	var found int
	err := s.db.QueryRowContext(ctx,
		"SELECT 1 FROM daily_replies WHERE sender = ? AND local_day = ?",
		sender, localDay(at),
	).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *stateStore) markReplied(ctx context.Context, sender string, at time.Time) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO daily_replies (sender, local_day, replied_at)
		VALUES (?, ?, ?)
	`, sender, localDay(at), at.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *stateStore) recordQuickReply(ctx context.Context, id, chat string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO quick_reply_messages (message_id, chat_jid, created_at) VALUES (?, ?, ?)`, id, chat, at.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *stateStore) sentQuickReplyTo(ctx context.Context, id, chat string) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM quick_reply_messages WHERE message_id = ? AND chat_jid = ?`, id, chat).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *stateStore) buttonFollowedUp(ctx context.Context, sender string, at time.Time) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM button_followups WHERE sender = ? AND local_day = ?`, sender, localDay(at)).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *stateStore) markButtonFollowup(ctx context.Context, sender string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO button_followups (sender, local_day, replied_at) VALUES (?, ?, ?)`, sender, localDay(at), at.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *stateStore) resetReplyState(ctx context.Context) (map[string]int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	counts := make(map[string]int64, 4)
	for _, table := range []string{"daily_replies", "button_followups", "quick_reply_messages", "ai_daily_requests"} {
		result, err := tx.ExecContext(ctx, "DELETE FROM "+table)
		if err != nil {
			return nil, err
		}
		counts[table], err = result.RowsAffected()
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return counts, nil
}

func (s *stateStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func localDay(at time.Time) string {
	return at.In(gatewayTimezone).Format("2006-01-02")
}
