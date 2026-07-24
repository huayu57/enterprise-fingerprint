# Enterprise Fingerprint - 企业级 Banner 指纹识别系统

基于 Go 语言构建的生产级 Banner 指纹识别系统，支持多种协议的服务识别与版本探测。

## 特性

- **多协议支持**: SSH、HTTP、MySQL、Redis、FTP
- **高性能**: 基于正则表达式的快速匹配引擎，支持批量识别
- **规则解耦**: 指纹规则通过 JSON 文件配置，无需修改代码即可扩展
- **容错设计**: 识别失败返回 `unknown`，服务永不崩溃
- **生产级部署**: 提供完整的 Docker 镜像和健康检查机制

## 架构

```
┌─────────────────────────────────────────────────────────────┐
│                       Client                                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  读取扫描数据 JSON → HTTP POST → 接收并展示结果    │   │
│  └─────────────────────────────────────────────────────┘   │
└──────────────────────────────┬──────────────────────────────┘
                               │ HTTP/JSON
                               ▼
┌─────────────────────────────────────────────────────────────┐
│                       Server                                │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  /health → 健康检查                                   │   │
│  │  /fingerprint → 指纹识别接口                          │   │
│  └─────────────────────────────────────────────────────┘   │
│                           │                                 │
│                           ▼                                 │
│  ┌─────────────────────────────────────────────────────┐   │
│  │          Fingerprint Engine (指纹匹配引擎)           │   │
│  │  ┌─────────────────────────────────────────────┐    │   │
│  │  │  加载 rules/fingerprints.json              │    │   │
│  │  │  批量正则匹配                              │    │   │
│  │  │  返回识别结果                              │    │   │
│  │  └─────────────────────────────────────────────┘    │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

## 快速开始

### 使用 Docker Compose

```bash
# 启动服务
docker-compose up -d

# 运行客户端测试
docker-compose run client
```

### 本地开发

```bash
# 进入项目目录
cd enterprise-fingerprint

# 构建服务端
go build -o server ./cmd/server/main.go

# 构建客户端
go build -o client ./cmd/client/main.go

# 启动服务端
./server

# 在另一个终端运行客户端
./client test_data.json http://localhost:8080
```

## API 接口

### 健康检查

```bash
GET /health
```

**响应示例**:

```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "version": "1.0.0"
}
```

### 指纹识别

```bash
POST /fingerprint
Content-Type: application/json
```

**请求示例**:

```json
[
  {"ip":"1.2.3.4","port":22,"banner":"SSH-2.0-OpenSSH_8.9p1 Ubuntu-3ubuntu0.4"},
  {"ip":"1.2.3.5","port":80,"banner":"HTTP/1.1 200 OK\r\nServer: nginx/1.24.0\r\n"},
  {"ip":"1.2.3.6","port":443,"banner":"HTTP/1.1 200 OK\r\nServer: Apache/2.4.57\r\n"},
  {"ip":"1.2.3.7","port":3306,"banner":"5.7.44-0ubuntu0.18.04.1"},
  {"ip":"1.2.3.8","port":6379,"banner":"redis version 6.0.16"},
  {"ip":"1.2.3.9","port":21,"banner":"220 ProFTPD 1.3.7 Server (Debian)"},
  {"ip":"1.2.3.10","port":8080,"banner":"HTTP/1.1 200 OK\r\nServer: Jetty/9.4.51\r\n"},
  {"ip":"1.2.3.11","port":9999,"banner":"unknown service"}
]
```

**响应示例**:

```json
[
  {"ip":"1.2.3.4","port":22,"protocol":"SSH","product":"OpenSSH","version":"8.9p1","os_hint":"Ubuntu","confidence":0.95},
  {"ip":"1.2.3.5","port":80,"protocol":"HTTP","product":"nginx","version":"1.24.0","os_hint":"","confidence":0.95},
  {"ip":"1.2.3.6","port":443,"protocol":"HTTP","product":"Apache","version":"2.4.57","os_hint":"","confidence":0.90},
  {"ip":"1.2.3.7","port":3306,"protocol":"MySQL","product":"MySQL","version":"5.7.44-0ubuntu0.18.04.1","os_hint":"","confidence":0.90},
  {"ip":"1.2.3.8","port":6379,"protocol":"Redis","product":"Redis","version":"","os_hint":"","confidence":0.70},
  {"ip":"1.2.3.9","port":21,"protocol":"FTP","product":"ProFTPD","version":"1.3.7","os_hint":"","confidence":0.90},
  {"ip":"1.2.3.10","port":8080,"protocol":"HTTP","product":"Jetty","version":"9.4.51","os_hint":"","confidence":0.85},
  {"ip":"1.2.3.11","port":9999,"protocol":"unknown","product":"","version":"","os_hint":"","confidence":0}
]
```

## 支持的协议

| 协议 | 产品 | 匹配方式 | 置信度 |
|------|------|----------|--------|
| SSH | OpenSSH | 版本号提取 | 0.95 |
| SSH | Dropbear | 版本号提取 | 0.90 |
| HTTP | nginx | Server 头 | 0.95 |
| HTTP | Apache | Server 头 | 0.90 |
| HTTP | Jetty | Server 头 | 0.85 |
| MySQL | MySQL | 版本号提取 | 0.90 |
| Redis | Redis | 关键词匹配 | 0.70 |
| FTP | ProFTPD | 版本号提取 | 0.90 |
| FTP | vsftpd | 版本号提取 | 0.90 |

## 规则配置

指纹规则存储在 `rules/fingerprints.json`，格式如下：

```json
{
  "protocol": "SSH",
  "product": "OpenSSH",
  "regex": "SSH-2\\.0-(OpenSSH[_\\-])([\\d.]+)",
  "version_group": 2,
  "confidence": 0.95,
  "os_patterns": [
    {"regex": "Ubuntu", "os_hint": "Ubuntu"},
    {"regex": "Debian", "os_hint": "Debian"}
  ]
}
```

**字段说明**:

- `protocol`: 协议类型
- `product`: 产品名称
- `regex`: 匹配正则表达式
- `version_group`: 版本号所在的捕获组（0 表示不提取版本）
- `confidence`: 置信度 (0-1)
- `os_patterns`: 操作系统识别模式

## 项目结构

```
enterprise-fingerprint/
├── cmd/
│   ├── client/          # 客户端程序
│   │   └── main.go
│   └── server/          # 服务端程序
│       └── main.go
├── internal/
│   ├── application/     # 应用层（业务用例）
│   │   └── usecases/
│   │       └── identification_usecase.go
│   ├── domain/          # 领域层（核心逻辑）
│   │   ├── models/
│   │   │   └── identification.go
│   │   ├── services/
│   │   │   └── identification_service.go
│   │   └── types.go     # 数据类型定义
│   └── engine/          # 引擎层（指纹匹配）
│       └── fingerprint.go
├── rules/               # 指纹规则文件
│   └── fingerprints.json
├── Dockerfile.client    # 客户端 Dockerfile
├── Dockerfile.server    # 服务端 Dockerfile
├── docker-compose.yml   # Docker Compose 配置
├── go.mod               # Go 模块依赖
├── test_data.json       # 测试数据
└── README.md            # 项目说明
```

## 环境变量

服务端支持以下环境变量：

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| PORT | 8080 | 服务端口 |

## License

MIT License