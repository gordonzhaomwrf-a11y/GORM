package main

import "database/sql"

// Session represents a database transaction.
type Session struct {
	db      *DB
	tx      *sql.Tx
	txCache map[string]*sql.Stmt // prepared statements cached within this transaction
}

// Begin starts a new transaction.
func (db *DB) Begin() (*Session, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	return &Session{
		db:      db,
		tx:      tx,
		txCache: make(map[string]*sql.Stmt),
	}, nil
}

// Prepare prepares a statement within the transaction and caches it locally.
// This ensures that statements are bound to the transaction's connection.
func (s *Session) Prepare(query string) (*sql.Stmt, error) {
	if stmt, ok := s.txCache[query]; ok {
		return stmt, nil
	}
	stmt, err := s.tx.Prepare(query)
	if err != nil {
		return nil, err
	}
	s.txCache[query] = stmt
	return stmt, nil
}

// Rollback rolls back the transaction and closes all cached statements.
func (s *Session) Rollback() error {
	// Close all prepared statements bound to this transaction
	for _, stmt := range s.txCache {
		stmt.Close()
	}
	s.txCache = nil
	return s.tx.Rollback()
}

// Commit commits the transaction. The cached statements are discarded.
func (s *Session) Commit() error {
	s.txCache = nil
	return s.tx.Commit()
}
