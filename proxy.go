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
// 修改说明：移除了手动写入 buffer 的代码，因为 io.TeeReader 已经在后台自动写入了
func (ri *responseInterceptor) Read(p []byte) (n int, err error) {
	// 直接从底层 Reader 读取
	n, err = ri.Reader.Read(p)
	
	// 注意：这里删除了 ri.buffer.Write(p[:n])，防止重复写入
	
	// 如果是流式请求，在读取结束时（EOF）记录完整响应
	if ri.isStream && err == io.EOF && !ri.hasRecorded {
		ri.recordFunc(ri.buffer.String())
		ri.hasRecorded = true
	}
	return n, err
}

// Close 重写 Close 方法，处理非流式请求的记录
func (ri *responseInterceptor) Close() error {
	if !ri.hasRecorded {
		ri.recordFunc(ri.buffer.String())
		ri.hasRecorded = true
	}
	return ri.Closer.Close()
}

// ProxyHandler 创建反向代理处理器
func ProxyHandler(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		remote, err := url.Parse(target)
		if err != nil {
			c.AbortWithStatus(http.StatusBadGateway)
			return
		}

		// 读取请求体
		var reqBodyBytes []byte
		if c.Request.Body != nil {
			reqBodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(reqBodyBytes))
		}

		reqSize := int64(len(reqBodyBytes))

		model := extractModel(reqBodyBytes)
		isStream := checkIsStream(reqBodyBytes)

		proxy := httputil.NewSingleHostReverseProxy(remote)

		proxy.Transport = &interceptorTransport{
			transport: http.DefaultTransport,
			recordCallback: func(respBody string) {
				duration := time.Since(startTime).Milliseconds()
				resSize := int64(len(respBody))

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
					ReqSize:      reqSize,
					ResSize:      resSize,
				})
			},
			isStream: isStream,
		}

		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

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
	// 使用 TeeReader：它会自动将从 resp.Body 读取的数据同步写入 buffer
	resp.Body = &responseInterceptor{
		Reader:     io.TeeReader(resp.Body, buffer),
		Closer:     resp.Body,
		buffer:     buffer,
		isStream:   t.isStream,
		recordFunc: t.recordCallback,
	}

	return resp, nil
}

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
