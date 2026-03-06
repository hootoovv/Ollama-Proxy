package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webFS embed.FS

func main() {
	// 1. 定义命令行参数
	// 监听 IP，默认 127.0.0.1
	ip := flag.String("listen", "127.0.0.1", "监听 IP 地址")
	// 监听端口，默认 8080
	port := flag.Int("port", 8080, "监听端口")
	// Ollama 服务地址，默认 http://localhost:11434
	ollamaAddr := flag.String("ollama_url", "http://localhost:11434", "Ollama 服务地址")

	// 解析命令行参数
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
		subFS, _ := fs.Sub(webFS, "web")
		dashboard.StaticFS("/ui", http.FS(subFS))

		dashboard.GET("/", func(c *gin.Context) {
			c.Redirect(302, "/ui/")
		})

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
	// 使用命令行传入的 ollama 地址
	ollamaTarget := *ollamaAddr

	// 使用 NoRoute 捕获所有未匹配的路由
	r.NoRoute(func(c *gin.Context) {
		// 排除 Dashboard 路径
		if strings.HasPrefix(c.Request.URL.Path, "/ui") ||
			strings.HasPrefix(c.Request.URL.Path, "/api/logs") {
			c.AbortWithStatus(404)
			return
		}

		// 调用代理处理器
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

// ./ollama-proxy --listen=0.0.0.0 --port=8000 --ollama_url=http://10.90.15.1:11434