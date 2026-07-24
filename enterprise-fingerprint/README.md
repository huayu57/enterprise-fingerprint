Banner 指纹识别系统 - 生产级部署

快速开始: docker-compose up -d && docker-compose run client

API接口: GET /health, POST /fingerprint

支持协议: SSH, HTTP, MySQL, Redis, FTP

生产级特性: 多阶段构建、健康检查、依赖管理、规则解耦

容错设计: 识别失败返回unknown，服务永不崩溃

MIT License
