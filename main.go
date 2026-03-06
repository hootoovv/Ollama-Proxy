package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 定义命令行参数
	ip := flag.String("listen", "127.0.0.1", "监听 IP 地址")
	port := flag.Int("port", 8080, "监听端口")
	ollamaAddr := flag.String("ollama_url", "http://localhost:11434", "Ollama 服务地址")
	flag.Parse()

	// 2. 初始化数据库
	db := InitDB()

	// 3. 启动日志记录器
	StartRecorder(db)

	// 4. 创建 Gin 路由
	r := gin.Default()

	// 5. Dashboard 路由组
	dashboard := r.Group("/")
	{
		// 主页路由：直接返回硬编码的 HTML 字符串
		dashboard.GET("/ui/", func(c *gin.Context) {
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.String(http.StatusOK, indexHTML)
		})

		// 根路径重定向
		dashboard.GET("/", func(c *gin.Context) {
			c.Redirect(302, "/ui/")
		})

		// API 路由
		dashboard.GET("/api/logs", func(c *gin.Context) {
			var logs []APILog
			query := db.Order("created_at desc").Limit(100)

			if q := c.Query("q"); q != "" {
				query = query.Where("request_body LIKE ? OR response_body LIKE ?", "%"+q+"%", "%"+q+"%")
			}

			query.Find(&logs)
			c.JSON(200, logs)
		})

		dashboard.GET("/api/logs/:id", func(c *gin.Context) {
			var log APILog
			if err := db.First(&log, c.Param("id")).Error; err != nil {
				c.JSON(404, gin.H{"error": "not found"})
				return
			}
			c.JSON(200, log)
		})
	}

	// 6. Ollama 反向代理路由
	ollamaTarget := *ollamaAddr

	r.NoRoute(func(c *gin.Context) {
		// 排除 Dashboard 路径
		if strings.HasPrefix(c.Request.URL.Path, "/ui") ||
			strings.HasPrefix(c.Request.URL.Path, "/api/logs") {
			c.AbortWithStatus(404)
			return
		}

		ProxyHandler(ollamaTarget, db)(c)
	})

	// 7. 启动服务
	bindAddr := fmt.Sprintf("%s:%d", *ip, *port)
	
	log.Printf("Server starting on %s", bindAddr)
	log.Printf("Dashboard: http://%s:%d/ui/", *ip, *port)
	log.Printf("Proxying to: %s", ollamaTarget)
	
	if err := r.Run(bindAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
