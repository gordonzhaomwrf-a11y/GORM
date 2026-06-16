package main

import (
	"database/sql"
	"sync"
)

// DB wraps sql.DB and provides a global prepared statement cache for non-transactional operations.
type DB struct {
	*sql.DB
	cache sync.Map // map[string]*sql.Stmt
}

// NewDB creates a new DB instance.
func NewDB(driverName, dataSourceName string) (*DB, error) {
	db, err := sql.Open(driverName, dataSourceName)
	if err != nil {
		return nil, err
	}
	return &DB{DB: db}, nil
}

// PrepareCached prepares a statement and caches it globally.
func (db *DB) PrepareCached(query string) (*sql.Stmt, error) {
	if stmt, ok := db.cache.Load(query); ok {
		return stmt.(*sql.Stmt), nil
	}
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return nil, err
	}
	db.cache.Store(query, stmt)
	return stmt, nil
}

// ClearCache closes all cached statements and clears the cache.
func (db *DB) ClearCache() {
	db.cache.Range(func(key, value interface{}) bool {
		stmt := value.(*sql.Stmt)
		stmt.Close()
		db.cache.Delete(key)
		return true
	})
}
