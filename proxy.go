package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// responseInterceptor 用于拦截流式响应的 Reader
type responseInterceptor struct {
	io.Reader
	io.Closer
	buffer      *bytes.Buffer
	isStream    bool
	recordFunc  func(fullResponse string)
	hasRecorded bool
}

// Read 重写 Read 方法
func (ri *responseInterceptor) Read(p []byte) (n int, err error) {
	n, err = ri.Reader.Read(p)
	if n > 0 {
		ri.buffer.Write(p[:n])
	}

	if ri.isStream && err == io.EOF && !ri.hasRecorded {
		ri.recordFunc(ri.buffer.String())
		ri.hasRecorded = true
	}
	return n, err
}

// Close 重写 Close 方法
func (ri *responseInterceptor) Close() error {
	if !ri.hasRecorded {
		ri.recordFunc(ri.buffer.String())
		ri.hasRecorded = true
	}
	return ri.Closer.Close()
}

// ProxyHandler 创建反向代理处理器 (修改为返回 gin.HandlerFunc)
func ProxyHandler(target string, db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// 1. 解析目标地址
		remote, err := url.Parse(target)
		if err != nil {
			c.AbortWithStatus(http.StatusBadGateway)
			return
		}

		// 2. 读取并记录请求体
		var reqBodyBytes []byte
		if c.Request.Body != nil {
			reqBodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBodyBytes))
		}

		// 3. 提取关键信息
		model := extractModel(reqBodyBytes)
		isStream := checkIsStream(reqBodyBytes)

		// 4. 创建反向代理
		proxy := httputil.NewSingleHostReverseProxy(remote)
		
		// 5. 自定义 Transport 拦截响应
		proxy.Transport = &interceptorTransport{
			transport: http.DefaultTransport,
			recordCallback: func(respBody string) {
				duration := time.Since(startTime).Milliseconds()

				RecordLog(LogEntry{
					Method:       c.Request.Method,
					Path:         c.Request.URL.Path,
					ClientIP:     c.ClientIP(),
					Model:        model,
					RequestBody:  string(reqBodyBytes),
					ResponseBody: respBody,
					DurationMs:   duration,
					StatusCode:   200, 
					IsStream:     isStream,
				})
			},
			isStream: isStream,
		}

		// 6. 执行代理
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

// interceptorTransport 自定义 Transport
type interceptorTransport struct {
	transport      http.RoundTripper
	recordCallback func(string)
	isStream       bool
}

func (t *interceptorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.transport.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	buffer := &bytes.Buffer{}
	resp.Body = &responseInterceptor{
		Reader:     io.TeeReader(resp.Body, buffer),
		Closer:     resp.Body,
		buffer:     buffer,
		isStream:   t.isStream,
		recordFunc: t.recordCallback,
	}

	return resp, nil
}

// 辅助函数
func extractModel(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(body, &obj); err != nil {
		return ""
	}
	if m, ok := obj["model"].(string); ok {
		return m
	}
	return ""
}

func checkIsStream(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(body, &obj); err != nil {
		return false
	}
	if s, ok := obj["stream"].(bool); ok {
		return s
	}
	return false
}
