# 测试策略

## 单元测试

覆盖 matcher、options、格式化、参数校验和 session 状态。单元测试不得要求真实 Chrome 或互联网。

## 本地协议集成测试

使用 `httptest` 和本地 WebSocket server 模拟 `/json/version`、CDP response、tab detach 和连接断开。此类测试验证并发、通道关闭和错误传播。

首请求捕获测试还必须验证：

- `OpenAndListen` 的 `Network.enable` 早于 `Page.navigate`；
- 目标导航立即发出的 request/response/body 可以被消费；
- popup 的顺序为 Network enable → 停止冻结后续 target → resume；
- trigger 在 goroutine 中被 resume 解锁；
- `PageCapture.Close` 在关闭 target 后才禁用 auto-attach。

## Chrome 实机测试

AX、真实 frame、窗口状态和 Chrome 版本相关行为需要实机测试。实机测试应在未配置调试地址时跳过，避免影响普通 CI。

## 发布检查

```bash
gofmt -w .
go mod tidy
go test ./...
go test -race ./...
go vet ./...
```

发布前还应使用受支持的 macOS、Linux、Windows 各验证一次 Chrome 启动；至少运行页面加载、网络捕获、iframe 和关闭清理冒烟场景。

## 测试约束

- 不访问真实账号；
- 不提交浏览器 profile、Cookie、截图或响应数据；
- 时间相关断言保留合理余量；
- 并发修复必须增加 race 测试或可复现协议测试。
