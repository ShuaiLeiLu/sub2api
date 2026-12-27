package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const gmHistoryPageSize int64 = 25

type groupMonitorRepository struct {
	db *sql.DB
}

// NewGroupMonitorRepository creates a PostgreSQL-backed GroupMonitorRepository.
func NewGroupMonitorRepository(db *sql.DB) service.GroupMonitorRepository {
	return &groupMonitorRepository{db: db}
}

func (r *groupMonitorRepository) LoadSettingsJSON(ctx context.Context) ([]byte, error) {
	if r.db == nil {
		return nil, nil
	}
	var raw []byte
	err := r.db.QueryRowContext(ctx, `SELECT config FROM group_monitor_settings WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return raw, err
}

func (r *groupMonitorRepository) SaveSettingsJSON(ctx context.Context, raw []byte) error {
	if r.db == nil {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO group_monitor_settings (id, config, updated_at)
		VALUES (1, $1::jsonb, NOW())
		ON CONFLICT (id) DO UPDATE SET config = EXCLUDED.config, updated_at = NOW()
	`, string(raw))
	return err
}

func (r *groupMonitorRepository) RecoverInterrupted(ctx context.Context) error {
	if r.db == nil {
		return nil
	}
	if _, err := r.db.ExecContext(ctx, `UPDATE group_monitor_batches SET delivery = '服务重启，投递结果未知' WHERE delivery = '推送中'`); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, `UPDATE group_monitor_batches SET delivery = '检测中断' WHERE finished_at IS NULL`); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE group_monitor_checks SET push = '服务重启，投递结果未知' WHERE push = '推送中'`)
	return err
}

func (r *groupMonitorRepository) BeginBatch(ctx context.Context, scheduled bool, started int64, count int, immediate bool) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO group_monitor_batches (started_at, scheduled, expected, requested)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, started, scheduled, count, immediate).Scan(&id)
	return id, err
}

func (r *groupMonitorRepository) AddCheck(ctx context.Context, rec service.GroupMonitorRecord, batchID *int64, retentionCutoff int64) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO group_monitor_checks (group_id, group_name, checked_at, model, api, effort, scheduled, status, answer, reasoning, full_reply, ms, push, batch_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
	`, rec.Group, rec.Name, rec.Time, rec.Model, rec.API, rec.Effort, rec.Scheduled, rec.Status, rec.Answer, rec.Reasoning, rec.FullReply, rec.MS, rec.Push, batchID)
	if err != nil {
		return false, err
	}

	completed := false
	if batchID != nil {
		res, err := tx.ExecContext(ctx, `
			UPDATE group_monitor_batches
			SET finished_at = $1
			WHERE id = $2 AND finished_at IS NULL
			  AND expected = (SELECT COUNT(*) FROM group_monitor_checks WHERE batch_id = $2)
		`, time.Now().Unix(), *batchID)
		if err != nil {
			return false, err
		}
		n, _ := res.RowsAffected()
		completed = n == 1
	}

	_, _ = tx.ExecContext(ctx, `DELETE FROM group_monitor_checks WHERE checked_at < $1`, retentionCutoff)
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return completed, nil
}

func (r *groupMonitorRepository) RequestLatestBatch(ctx context.Context, slot int64) (*int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		UPDATE group_monitor_batches
		SET requested = TRUE
		WHERE id = (
			SELECT id FROM group_monitor_batches
			WHERE scheduled = TRUE AND started_at <= $1
			ORDER BY id DESC LIMIT 1
		) AND delivery IS NULL
		RETURNING id
	`, slot).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *groupMonitorRepository) ClaimBatch(ctx context.Context, id int64) (int64, []service.GroupMonitorRecord, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil, false, err
	}
	defer func() { _ = tx.Rollback() }()

	var started int64
	err = tx.QueryRowContext(ctx, `
		UPDATE group_monitor_batches
		SET delivery = '推送中'
		WHERE id = $1 AND requested = TRUE AND finished_at IS NOT NULL AND delivery IS NULL
		  AND expected = (SELECT COUNT(*) FROM group_monitor_checks WHERE batch_id = $1)
		RETURNING started_at
	`, id).Scan(&started)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, false, nil
	}
	if err != nil {
		return 0, nil, false, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, group_id, group_name, checked_at, model, api, effort, scheduled, status, answer, COALESCE(reasoning, ''), COALESCE(full_reply, ''), ms, push
		FROM group_monitor_checks
		WHERE batch_id = $1
		ORDER BY group_id ASC
	`, id)
	if err != nil {
		return 0, nil, false, err
	}
	defer func() { _ = rows.Close() }()

	var recs []service.GroupMonitorRecord
	for rows.Next() {
		var rec service.GroupMonitorRecord
		if err := rows.Scan(
			&rec.ID, &rec.Group, &rec.Name, &rec.Time, &rec.Model, &rec.API,
			&rec.Effort, &rec.Scheduled, &rec.Status, &rec.Answer, &rec.Reasoning, &rec.FullReply, &rec.MS, &rec.Push,
		); err != nil {
			return 0, nil, false, err
		}
		recs = append(recs, rec)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, false, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE group_monitor_checks SET push = '推送中' WHERE batch_id = $1`, id); err != nil {
		return 0, nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return 0, nil, false, err
	}
	return started, recs, true, nil
}

func (r *groupMonitorRepository) UpdateBatchPush(ctx context.Context, id int64, push string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `UPDATE group_monitor_batches SET delivery = $1 WHERE id = $2`, push, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE group_monitor_checks SET push = $1 WHERE batch_id = $2`, push, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *groupMonitorRepository) LatestScheduledBatch(ctx context.Context) (*service.GroupMonitorLatestBatch, error) {
	if r.db == nil {
		return nil, nil
	}
	var started int64
	var expected int
	var finished sql.NullInt64
	var requested bool
	var delivery sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT started_at, expected, finished_at, requested, delivery
		FROM group_monitor_batches
		WHERE scheduled = TRUE
		ORDER BY id DESC LIMIT 1
	`).Scan(&started, &expected, &finished, &requested, &delivery)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	status := "已完成"
	if !finished.Valid {
		if requested {
			status = "等待整批完成"
		} else {
			status = "检测中"
		}
	}
	if delivery.Valid && delivery.String != "" {
		status = delivery.String
	}
	return &service.GroupMonitorLatestBatch{Started: started, Count: expected, Status: status}, nil
}

func (r *groupMonitorRepository) ReadHistory(
	ctx context.Context,
	f service.GroupMonitorFilter,
	allowedIDs []int64,
	since int64,
) ([]service.GroupMonitorRecord, int64, int64, service.GroupMonitorStats, error) {
	stats := service.GroupMonitorStats{
		Days:   f.Days,
		Groups: map[int64]service.GroupMonitorGroupStats{},
	}
	if r.db == nil || len(allowedIDs) == 0 {
		return []service.GroupMonitorRecord{}, 0, 0, stats, nil
	}

	inList, args := gmInClause(allowedIDs, 2)
	statsArgs := append([]any{since}, args...)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT group_id,
		       COUNT(*) FILTER (WHERE status = 'ok'),
		       COUNT(*) FILTER (WHERE status = 'degraded'),
		       COUNT(*) FILTER (WHERE status = 'error')
		FROM group_monitor_checks
		WHERE checked_at >= $1 AND group_id IN (%s)
		GROUP BY group_id
	`, inList), statsArgs...)
	if err != nil {
		return nil, 0, 0, stats, err
	}
	defer func() { _ = rows.Close() }()

	var gids []int64
	for rows.Next() {
		var gid, okC, degC, errC int64
		if err := rows.Scan(&gid, &okC, &degC, &errC); err != nil {
			return nil, 0, 0, stats, err
		}
		counts := service.GroupMonitorCounts{OK: okC, Degraded: degC, Error: errC}
		counts.Finalize()
		stats.Total.OK += okC
		stats.Total.Degraded += degC
		stats.Total.Error += errC
		stats.Groups[gid] = service.GroupMonitorGroupStats{Counts: counts}
		gids = append(gids, gid)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, stats, err
	}
	stats.Total.Finalize()

	sort.Slice(gids, func(i, j int) bool { return gids[i] < gids[j] })
	for _, gid := range gids {
		var rec service.GroupMonitorRecord
		err := r.db.QueryRowContext(ctx, `
			SELECT id, group_id, group_name, checked_at, model, api, effort, scheduled, status, answer, COALESCE(reasoning, ''), COALESCE(full_reply, ''), ms, push
			FROM group_monitor_checks
			WHERE group_id = $1
			ORDER BY checked_at DESC, id DESC LIMIT 1
		`, gid).Scan(
			&rec.ID, &rec.Group, &rec.Name, &rec.Time, &rec.Model, &rec.API,
			&rec.Effort, &rec.Scheduled, &rec.Status, &rec.Answer, &rec.Reasoning, &rec.FullReply, &rec.MS, &rec.Push,
		)
		if err == nil {
			gs := stats.Groups[gid]
			gs.Latest = rec
			stats.Groups[gid] = gs
		}
	}

	var total int64
	if f.Group != nil {
		if gs, ok := stats.Groups[*f.Group]; ok {
			total = gs.Counts.ForStatus(f.Status)
		}
	} else {
		total = stats.Total.ForStatus(f.Status)
	}
	maxPage := int64(0)
	if total > 0 {
		maxPage = (total - 1) / gmHistoryPageSize
	}
	page := int64(f.Page)
	if page > maxPage {
		page = maxPage
	}

	var conds []string
	var qArgs []any
	qArgs = append(qArgs, since)
	conds = append(conds, "checked_at >= $1")
	inClause, inArgs := gmInClause(allowedIDs, len(qArgs)+1)
	conds = append(conds, fmt.Sprintf("group_id IN (%s)", inClause))
	qArgs = append(qArgs, inArgs...)
	if f.Group != nil {
		qArgs = append(qArgs, *f.Group)
		conds = append(conds, fmt.Sprintf("group_id = $%d", len(qArgs)))
	}
	if f.Status != "" {
		qArgs = append(qArgs, f.Status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(qArgs)))
	}
	limitIdx := len(qArgs) + 1
	offsetIdx := len(qArgs) + 2
	qArgs = append(qArgs, gmHistoryPageSize, page*gmHistoryPageSize)

	listRows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, group_id, group_name, checked_at, model, api, effort, scheduled, status, answer, COALESCE(reasoning, ''), COALESCE(full_reply, ''), ms, push
		FROM group_monitor_checks
		WHERE %s
		ORDER BY checked_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, strings.Join(conds, " AND "), limitIdx, offsetIdx), qArgs...)
	if err != nil {
		return nil, 0, 0, stats, err
	}
	defer func() { _ = listRows.Close() }()

	records := []service.GroupMonitorRecord{}
	for listRows.Next() {
		var rec service.GroupMonitorRecord
		if err := listRows.Scan(
			&rec.ID, &rec.Group, &rec.Name, &rec.Time, &rec.Model, &rec.API,
			&rec.Effort, &rec.Scheduled, &rec.Status, &rec.Answer, &rec.Reasoning, &rec.FullReply, &rec.MS, &rec.Push,
		); err != nil {
			return nil, 0, 0, stats, err
		}
		records = append(records, rec)
	}
	if err := listRows.Err(); err != nil {
		return nil, 0, 0, stats, err
	}
	return records, page, total, stats, nil
}

func (r *groupMonitorRepository) ReadRecentByGroups(ctx context.Context, groupIDs []int64, since int64) (map[int64][]service.GroupMonitorRecord, error) {
	out := make(map[int64][]service.GroupMonitorRecord, len(groupIDs))
	if r.db == nil || len(groupIDs) == 0 {
		return out, nil
	}
	inClause, inArgs := gmInClause(groupIDs, 2)
	args := append([]any{since}, inArgs...)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, group_id, group_name, checked_at, model, api, effort, scheduled, status, answer, COALESCE(reasoning, ''), COALESCE(full_reply, ''), ms, push
		FROM group_monitor_checks
		WHERE checked_at >= $1 AND group_id IN (%s)
		ORDER BY checked_at DESC, id DESC
	`, inClause), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var rec service.GroupMonitorRecord
		if err := rows.Scan(
			&rec.ID, &rec.Group, &rec.Name, &rec.Time, &rec.Model, &rec.API,
			&rec.Effort, &rec.Scheduled, &rec.Status, &rec.Answer, &rec.Reasoning, &rec.FullReply, &rec.MS, &rec.Push,
		); err != nil {
			return nil, err
		}
		out[rec.Group] = append(out[rec.Group], rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *groupMonitorRepository) PruneOld(ctx context.Context, cutoff int64) error {
	if r.db == nil {
		return nil
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM group_monitor_checks WHERE checked_at < $1`, cutoff); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM group_monitor_batches
		WHERE started_at < $1
		  AND NOT EXISTS (SELECT 1 FROM group_monitor_checks WHERE batch_id = group_monitor_batches.id)
	`, cutoff)
	return err
}

func gmInClause(ids []int64, startIdx int) (string, []any) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", startIdx+i)
		args[i] = id
	}
	return strings.Join(placeholders, ","), args
}
