# cehui

一个使用 Go 开发的网站测绘 CLI。输入 IP 网段和端口范围，扫描并识别 Ollama 服务，输出结构化资产信息（JSONL）。

## 功能

- 支持 CIDR 输入（IPv4）
- 支持端口列表和端口范围输入（如 `80,443,11434` 或 `1-1024`）
- 并发扫描 `(ip, port)` 目标
- 同时探测 `http` 和 `https`
- 主动探测协议 `HTTP/1.0` 与 `HTTP/2.0`
- 基于响应头和响应体进行 Ollama 指纹识别
- 输出 JSONL 资产结果

## 输出字段

每条命中 Ollama 的记录至少包含：

- `ip`
- `port`
- `host`
- `domain`
- `body`
- `header`

并额外输出：

- `protocol`
- `scheme`
- `status_code`
- `server`
- `fingerprint`
- `matched_at`

说明：

- `host` 当前实现为目标 IP
- `domain` 当前实现为空字符串（首版不做反向 DNS）

## 参数

- `--cidr` 必填，示例：`192.168.1.0/24`
- `--ports` 必填，示例：`80,443,11434` 或 `1-1024`
- `--timeout` 可选，默认 `3s`
- `--concurrency` 可选，默认 `200`
- `--output` 可选，默认输出到 stdout
- `--body-limit` 可选，默认 `4096`

## 使用方式

```bash
go run . \
  --cidr 192.168.1.0/24 \
  --ports 80,443,11434 \
  --timeout 3s \
  --concurrency 200 \
  --output result.jsonl
```

## 示例输出（JSONL）

以下示例展示验证数据包含 `HTTP/1.0` 与 `HTTP/2.0`：

```json
{"ip":"127.0.0.1","port":18080,"host":"127.0.0.1","domain":"","body":"{\"models\":[{\"name\":\"llama3\"}],\"service\":\"ollama\"}","header":{"Content-Length":["49"],"Content-Type":["application/json"],"Server":["ollama"]},"protocol":"HTTP/1.0","scheme":"http","status_code":200,"server":"ollama","fingerprint":["server_header_contains_ollama","body_contains_ollama","api_tags_contains_models"],"matched_at":"2026-03-31T00:00:00Z"}
{"ip":"127.0.0.1","port":18443,"host":"127.0.0.1","domain":"","body":"{\"models\":[{\"name\":\"llama3\"}],\"service\":\"ollama\"}","header":{"Content-Length":["49"],"Content-Type":["application/json"],"Date":["Tue, 31 Mar 2026 00:00:00 GMT"],"Server":["ollama"]},"protocol":"HTTP/2.0","scheme":"https","status_code":200,"server":"ollama","fingerprint":["server_header_contains_ollama","body_contains_ollama","api_tags_contains_models"],"matched_at":"2026-03-31T00:00:01Z"}
```

## 架构

- `main.go`
  - CLI 参数解析、信号处理、调用应用入口
- `internal/app`
  - 总控流程：目标生成、并发调度、JSONL 输出
- `internal/target`
  - CIDR 展开、端口范围解析
- `internal/probe`
  - `HTTP/1.0` 原始探测与 `HTTP/2.0` 探测
- `internal/fingerprint`
  - Ollama 指纹识别规则
- `internal/scanner`
  - 组合协议/路径探测并生成资产结果

## 测试与验证

运行：

```bash
go test ./...
```

测试包含：

- 端口表达式解析与 CIDR 展开单元测试
- 集成测试：启动 `HTTP/1.0` 与 `HTTP/2.0` 的 Ollama mock 服务，运行 CLI 流程并断言输出中同时存在两类协议结果

## 当前限制

- 仅支持 IPv4 CIDR
- `domain` 字段未做反向 DNS 或证书 SAN 提取
- `HTTP/2.0` 主要依赖 TLS 场景（`https`）
