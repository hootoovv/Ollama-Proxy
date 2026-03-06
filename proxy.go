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

// responseInterceptor 用于拦截流式响应
type responseInterceptor struct {
	io.Reader
	io.Closer
	buffer      *bytes.Buffer
	isStream    bool
	recordFunc  func(fullResponse string)
	hasRecorded bool
}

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

		// 计算请求大小
		reqSize := int64(len(reqBodyBytes))

		model := extractModel(reqBodyBytes)
		isStream := checkIsStream(reqBodyBytes)

		proxy := httputil.NewSingleHostReverseProxy(remote)

		proxy.Transport = &interceptorTransport{
			transport: http.DefaultTransport,
			recordCallback: func(respBody string) {
				duration := time.Since(startTime).Milliseconds()
				
				// 计算响应大小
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
					
					// 传递大小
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
