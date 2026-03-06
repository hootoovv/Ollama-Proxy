package main

import (
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// APILog 记录每一次 API 调用的详细信息
type APILog struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	Method       string    `gorm:"size:10" json:"method"`
	Path         string    `gorm:"size:255" json:"path"`
	ClientIP     string    `gorm:"size:50" json:"client_ip"`
	Model        string    `gorm:"size:50" json:"model"`
	RequestBody  string    `gorm:"type:text" json:"request_body"`
	ResponseBody string    `gorm:"type:text" json:"response_body"`
	DurationMs   int64     `json:"duration_ms"`
	StatusCode   int       `json:"status_code"`
	IsStream     bool      `json:"is_stream"`
	
	// 新增字段：输入输出字节数
	ReqSize      int64     `json:"req_size"` // 请求体大小
	ResSize      int64     `json:"res_size"` // 响应体大小
}

// TableName 指定表名
func (APILog) TableName() string {
	return "api_logs"
}

// InitDB 初始化数据库连接和表结构
func InitDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("ollama_logs.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// 自动迁移表结构 (会自动添加新字段)
	db.AutoMigrate(&APILog{})
	return db
}
