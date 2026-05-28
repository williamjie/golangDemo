# golangDemo

一个最小可运行的 Go HTTP API 示例项目。

## 运行

```bash
go run ./cmd/server
```

默认监听 `:8080`，也可以通过环境变量指定端口：

```bash
PORT=9000 go run ./cmd/server
```

## 接口

`GET /health`

返回：

```json
{"status":"ok"}
```

## 测试

```bash
go test ./...
```
