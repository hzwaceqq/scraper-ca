package storage

import (
	"context"
	"database/sql"
	"kolsnipe/internal/logger"
)

type TokenRepository struct {
	db        *sql.DB
	stmtCache struct {
		addToken    *sql.Stmt
		isExists    *sql.Stmt
		batchInsert *sql.Stmt
	}
}

func NewTokenRepository(db *sql.DB) *TokenRepository {
	repo := &TokenRepository{db: db}
	repo.stmtCache.addToken = PrepareStmt(db,
		"INSERT INTO detected_tokens (token, blockchain, source_id, message_ts) VALUES (?, ?, ?, ?)")
	repo.stmtCache.isExists = PrepareStmt(db,
		"SELECT EXISTS(SELECT 1 FROM detected_tokens WHERE token = ? AND source_id = ? AND blockchain = ?)")
	repo.stmtCache.batchInsert = PrepareStmt(db,
		"INSERT OR IGNORE INTO detected_tokens (token, blockchain, source_id, message_ts) VALUES (?, ?, ?, ?)")
	return repo
}

func (r *TokenRepository) AddToken(
	ctx context.Context,
	token string,
	blockchain string,
	sourceID string,
	messageTS int64,
) (bool, error) {
	logger.Debugf("adding token: %s", token)
	_, err := r.stmtCache.addToken.ExecContext(ctx,
		token, blockchain, sourceID, messageTS)
	if IsDuplicateError(err) {
		return false, nil
	}
	if err != nil {
		logger.Errorf("token storage failed: %s | Error: %v", token, err)
	}
	return true, nil
}

func (r *TokenRepository) IsTokenExists(
	ctx context.Context,
	token string,
	sourceID string,
	blockchain string,
) (bool, error) {
	var exists bool
	err := r.stmtCache.isExists.QueryRowContext(ctx,
		token, sourceID, blockchain).Scan(&exists)
	return exists, err
}

func (r *TokenRepository) GetTokensBySource(ctx context.Context, sourceID string) ([]DetectedToken, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT token, blockchain, message_ts FROM detected_tokens WHERE source_id = ?",
		sourceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []DetectedToken
	for rows.Next() {
		var token DetectedToken
		if err := rows.Scan(&token.Token, &token.Blockchain, &token.MessageTS); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, nil
}

func (r *TokenRepository) BatchInsert(ctx context.Context, tokens []DetectedToken) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx,
		"INSERT OR IGNORE INTO detected_tokens(token, blockchain, source_id, message_ts) VALUES (?, ?, ?, ?)",
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, token := range tokens {
		_, err = stmt.ExecContext(ctx, token.Token, token.SourceID, token.MessageTS)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *TokenRepository) DeleteBySource(ctx context.Context, sourceID string) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM detected_tokens WHERE source_id = ?",
		sourceID,
	)
	return err
}
