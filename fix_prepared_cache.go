// Package fix provides a callback to clear prepared statement cache after transaction rollback.
package fix

import (
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// ClearPreparedCacheCallback clears the prepared statement pool associated with the current connection.
// This should be registered as a callback before "gorm:rollback" to prevent stale plan errors.
func ClearPreparedCacheCallback(db *gorm.DB) {
	if db.Statement != nil && db.Statement.ConnPool != nil {
		if pool, ok := db.Statement.ConnPool.(schema.PreparedStmtPool); ok {
			pool.Reset()
		}
	}
}
