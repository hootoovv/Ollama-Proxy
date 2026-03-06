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
}

// logChannel 全局日志通道，实现异步写入
var logChannel = make(chan LogEntry, 100)

// StartRecorder 启动后台消费者，将日志写入数据库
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
			}
			db.Create(&log)
		}
	}()
}

// RecordLog 发送日志到通道（非阻塞）
func RecordLog(entry LogEntry) {
	select {
	case logChannel <- entry:
		// 成功发送
	default:
		// 通道满了，丢弃或处理背压
		println("Warning: Log channel full, dropping log entry")
	}
}
