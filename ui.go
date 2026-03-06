package main

// indexHTML 包含了前端页面的 HTML 结构和 CSS 样式
const indexHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Ollama Proxy Dashboard</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
            margin: 0;
            padding: 0;
            background: #f4f4f9;
            color: #333;
        }
        header {
            background: #fff;
            padding: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        h1 {
            margin: 0;
            font-size: 1.5rem;
            color: #2c3e50;
        }
        .search-box input {
            padding: 8px;
            border: 1px solid #ddd;
            border-radius: 4px;
            width: 300px;
        }
        button {
            padding: 8px 16px;
            background: #3498db;
            color: white;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            margin-left: 10px;
        }
        .log-list {
            padding: 20px;
        }
        table {
            width: 100%;
            border-collapse: collapse;
            background: white;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
        }
        th, td {
            padding: 12px;
            text-align: left;
            border-bottom: 1px solid #eee;
            font-size: 0.9rem;
        }
        th {
            background: #f8f9fa;
            font-weight: 600;
        }
        tr:hover {
            background: #f1f7ff;
            cursor: pointer;
        }
        .badge {
            background: #eee;
            padding: 2px 6px;
            border-radius: 4px;
            font-size: 0.8rem;
            font-family: monospace;
        }
        .is-stream {
            border-left: 3px solid #3498db;
        }
        .status-200 { color: #27ae60; font-weight: bold; }
        .status-500 { color: #e74c3c; font-weight: bold; }

        /* Modal Styles */
        .modal {
            position: fixed;
            z-index: 1000;
            left: 0;
            top: 0;
            width: 100%;
            height: 100%;
            background-color: rgba(0,0,0,0.5);
            display: flex;
            justify-content: center;
            align-items: center;
        }
        .modal-content {
            background-color: #fff;
            padding: 0; 
            border-radius: 8px;
            width: 80%;
            max-height: 80vh;
            display: flex;
            flex-direction: column;
            box-shadow: 0 4px 20px rgba(0,0,0,0.2);
        }
        .modal-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            border-bottom: 1px solid #eee;
            padding: 12px 20px; 
            flex-shrink: 0;
        }
        .modal-header h2 {
            margin: 0;
            font-size: 1.1rem;
            font-weight: 600;
        }
        .close {
            font-size: 24px;
            font-weight: bold;
            cursor: pointer;
            color: #aaa;
        }
        .close:hover { color: #000; }
        .modal-body {
            padding: 20px;
            flex: 1;
            overflow-y: auto; 
            min-height: 0;
        }
        .code-block {
            background: #2d2d2d;
            color: #f8f8f2;
            padding: 15px;
            border-radius: 5px;
            overflow-x: auto;
            font-family: 'Consolas', 'Monaco', monospace;
            font-size: 0.9rem;
            white-space: pre-wrap;
        }
        .section-title {
            font-weight: bold;
            margin: 20px 0 10px 0;
            color: #555;
        }
        .detail-row {
            margin-bottom: 10px;
        }
    </style>
</head>
<body>
    <div id="app">
        <header>
            <h1>Ollama Proxy Dashboard</h1>
            <div class="search-box">
                <input type="text" v-model="searchQuery" @keyup.enter="fetchLogs" placeholder="搜索 Prompt 或 Response...">
                <button @click="fetchLogs">搜索</button>
            </div>
        </header>
        
        <main>
            <div class="log-list">
                <table>
                    <thead>
                        <tr>
                            <th>时间</th>
                            <th>模型</th>
                            <th>方法</th>
                            <th>路径</th>
                            <th>输入</th> <!-- 新增 -->
                            <th>输出</th> <!-- 新增 -->
                            <th>耗时</th>
                            <th>状态</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr v-for="log in logs" :key="log.id" @click="showDetail(log)" :class="{ 'is-stream': log.is_stream }">
                            <td>{{ formatDate(log.created_at) }}</td>
                            <td>{{ log.model || 'N/A' }}</td>
                            <td><span class="badge">{{ log.method }}</span></td>
                            <td>{{ log.path }}</td>
                            <td>{{ formatBytes(log.req_size) }}</td> <!-- 新增 -->
                            <td>{{ formatBytes(log.res_size) }}</td> <!-- 新增 -->
                            <td>{{ log.duration_ms }} ms</td>
                            <td><span :class="'status-' + log.status_code">{{ log.status_code }}</span></td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <!-- 详情模态框 -->
            <div class="modal" v-if="selectedLog">
                <div class="modal-content">
                    <div class="modal-header">
                        <h2>调用详情 #{{ selectedLog.id }}</h2>
                        <span class="close" @click="selectedLog = null">&times;</span>
                    </div>
                    <div class="modal-body">
                        <div class="detail-row">
                            <strong>请求时间:</strong> {{ formatDate(selectedLog.created_at) }}
                        </div>
                        <div class="detail-row">
                            <strong>客户端 IP:</strong> {{ selectedLog.client_ip }}
                        </div>
                        <div class="detail-row">
                            <strong>流量统计:</strong> 
                            输入 {{ formatBytes(selectedLog.req_size) }} / 
                            输出 {{ formatBytes(selectedLog.res_size) }}
                        </div>

                        <div class="section-title">Request Body</div>
                        <div class="code-block">
                            <pre><code>{{ formatJSON(selectedLog.request_body) }}</code></pre>
                        </div>

                        <div class="section-title">Response Body</div>
                        <div class="code-block" v-if="selectedLog.is_stream">
                            <div v-html="renderMarkdown(extractContent(selectedLog.response_body))"></div>
                            <details>
                                <summary>查看原始 JSON 流</summary>
                                <pre><code>{{ selectedLog.response_body }}</code></pre>
                            </details>
                        </div>
                        <div class="code-block" v-else>
                            <pre><code>{{ formatJSON(selectedLog.response_body) }}</code></pre>
                        </div>
                    </div>
                </div>
            </div>
        </main>
    </div>

    <script src="https://unpkg.com/vue@3/dist/vue.global.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/marked/marked.min.js"></script>
    <script>
        const { createApp, ref, onMounted } = Vue;

        createApp({
            setup() {
                const logs = ref([]);
                const selectedLog = ref(null);
                const searchQuery = ref('');

                const fetchLogs = async () => {
                    let url = '/api/logs?';
                    if (searchQuery.value) {
                        url += 'q=' + encodeURIComponent(searchQuery.value);
                    }
                    const res = await fetch(url);
                    logs.value = await res.json();
                };

                const showDetail = async (log) => {
                    selectedLog.value = log;
                };

                const formatDate = (dateStr) => {
                    return new Date(dateStr).toLocaleString();
                };

                const formatJSON = (str) => {
                    try {
                        return JSON.stringify(JSON.parse(str), null, 2);
                    } catch {
                        return str;
                    }
                };
                
                // 新增：格式化字节数
                const formatBytes = (bytes, decimals = 2) => {
                    if (bytes === 0) return '0 B';
                    const k = 1024;
                    const dm = decimals < 0 ? 0 : decimals;
                    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
                    const i = Math.floor(Math.log(bytes) / Math.log(k));
                    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
                }

                const extractContent = (str) => {
                    if (!str) return '';
                    const lines = str.split('\n').filter(line => line.trim());
                    let content = '';
                    try {
                        lines.forEach(line => {
                            const obj = JSON.parse(line);
                            if (obj.message && obj.message.content) {
                                content += obj.message.content;
                            } else if (obj.response) {
                                content += obj.response;
                            }
                        });
                    } catch (e) {
                        console.error("Parse stream error", e);
                        return str;
                    }
                    return content;
                };

                const renderMarkdown = (text) => {
                    return marked.parse(text || '');
                };

                onMounted(() => {
                    fetchLogs();
                    setInterval(fetchLogs, 5000);
                });

                return { 
                    logs, selectedLog, searchQuery, 
                    fetchLogs, showDetail, formatDate, formatJSON, 
                    formatBytes, // 导出
                    extractContent, renderMarkdown 
                };
            }
        }).mount('#app');
    </script>
</body>
</html>
`
