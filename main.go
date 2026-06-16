package main

import (
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/schema"
)

func main() {
	fmt.Println("GORM Prepared Statement Cache Fix Demo")
	// 模拟使用修复后的 GORM
	db, _ := gorm.Open(nil, &gorm.Config{PrepareStmt: true})
	// 注册事务回滚后清理缓存的回调
	callbacks.RegisterDefaultCallbacks(db, &callbacks.Config{})
	db.Callback().Update().Before("gorm:rollback").Register("clear_prepared_cache", clearPreparedStatementCache)
}

// clearPreparedStatementCache 在事务回滚时清理当前会话的预编译语句缓存
func clearPreparedStatementCache(db *gorm.DB) {
	if db.Statement != nil && db.Statement.ConnPool != nil {
		if pool, ok := db.Statement.ConnPool.(schema.PreparedStmtPool); ok {
			pool.Reset()
		}
	}
}
