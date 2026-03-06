package main

import (
	"time"

	"gorm.io/gorm"
)

// LogEntry 用于传递日志数据的结构体
type LogEntry struct {
	Method       string
	Path         string
	ClientIP     string
	Model        string
	RequestBody  string
	ResponseBody string
	DurationMs   int64
	StatusCode   int
	IsStream     bool
	
	// 新增
	ReqSize      int64
	ResSize      int64
}

// logChannel 全局日志通道
var logChannel = make(chan LogEntry, 100)

// StartRecorder 启动后台消费者
func StartRecorder(db *gorm.DB) {
	go func() {
		for entry := range logChannel {
			log := APILog{
				CreatedAt:    time.Now(),
				Method:       entry.Method,
				Path:         entry.Path,
				ClientIP:     entry.ClientIP,
				Model:        entry.Model,
				RequestBody:  entry.RequestBody,
				ResponseBody: entry.ResponseBody,
				DurationMs:   entry.DurationMs,
				StatusCode:   entry.StatusCode,
				IsStream:     entry.IsStream,
				
				// 写入新字段
				ReqSize:      entry.ReqSize,
				ResSize:      entry.ResSize,
			}
			db.Create(&log)
		}
	}()
}

// RecordLog 发送日志到通道
func RecordLog(entry LogEntry) {
	select {
	case logChannel <- entry:
		// 成功发送
	default:
		println("Warning: Log channel full, dropping log entry")
	}
}
