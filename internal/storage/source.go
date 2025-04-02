package storage

import (
	"context"
	"database/sql"
	"fmt"
	"kolsnipe/internal/logger"
)

type SourceRepository struct {
	db        *sql.DB
	stmtCache struct {
		addSource    *sql.Stmt
		getSources   *sql.Stmt
		deleteSource *sql.Stmt
		getByID      *sql.Stmt
	}
}

func NewSourceRepository(db *sql.DB) *SourceRepository {
	repo := &SourceRepository{db: db}
	repo.stmtCache.addSource = PrepareStmt(db, "INSERT INTO sources (source_id, username, user_chat_id) VALUES (?, ?, ?)")
	repo.stmtCache.getSources = PrepareStmt(db, "SELECT id, source_id, username, created_at FROM sources")
	repo.stmtCache.deleteSource = PrepareStmt(db, "DELETE FROM sources WHERE source_id = ?")
	repo.stmtCache.getByID = PrepareStmt(db, "SELECT id, source_id, username, user_chat_id, created_at FROM sources WHERE source_id = ?")
	return repo
}

func (r *SourceRepository) AddSource(ctx context.Context, sourceID, username, userChatID string) error {
	logger.Infof("adding source: %s (%s) for user %s", sourceID, username, userChatID)
	_, err := r.stmtCache.addSource.ExecContext(ctx, sourceID, username, userChatID)
	if err != nil {
		logger.Errorf("failed to add source: %s, error: %v", sourceID, err)
		return fmt.Errorf("add source error: %w", err)
	}
	logger.Debugf("source added: %s", sourceID)
	return nil
}

func (r *SourceRepository) GetSources(ctx context.Context) ([]Source, error) {
	logger.Debugf("fetching all sources")
	rows, err := r.stmtCache.getSources.QueryContext(ctx)
	if err != nil {
		logger.Errorf("failed to get sources: %v", err)
		return nil, err
	}
	defer rows.Close()

	var sources []Source
	for rows.Next() {
		var s Source
		if err := rows.Scan(&s.ID, &s.SourceID, &s.Username, &s.CreatedAt); err != nil {
			return nil, err
		}
		sources = append(sources, s)
	}
	return sources, nil
}

func (r *SourceRepository) DeleteSource(ctx context.Context, sourceID int64) error {
	logger.Debugf("deleting source ID: %d", sourceID)
	_, err := r.stmtCache.deleteSource.ExecContext(ctx, sourceID)
	if err != nil {
		logger.Errorf("failed to delete source %d: %v", sourceID, err)
		return fmt.Errorf("delete source error: %w", err)
	}
	logger.Debugf("source deleted: %d", sourceID)
	return nil
}

func (r *SourceRepository) GetByID(ctx context.Context, sourceID string) (*Source, error) {
	logger.Debugf("looking up source by ID: %s", sourceID)
	var s Source
	err := r.stmtCache.getByID.QueryRowContext(ctx, sourceID).Scan(
		&s.ID,
		&s.SourceID,
		&s.Username,
		&s.UserChatID,
		&s.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get source by ID error: %w", err)
	}
	return &s, nil
}
