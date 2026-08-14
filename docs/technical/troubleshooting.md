# 故障排查

## 无法连接 `/json/version`

确认 Chrome 使用了 `--remote-debugging-port`，检查端口、绑定地址、防火墙和 `browser.WithHTTPTimeout`。先用浏览器或 curl 访问 `http://127.0.0.1:9222/json/version`。

## `Session not found` 或 listener 提前关闭

target 可能已 detach、关闭或被页面替换。检查 `listener.Err()`、`browser.Done()` 和 `browser.Session().Err()`。只重建失效 tab；若 WebSocket 已断开，则重建 browser。

## iframe 中查询不到元素

先使用 `GetFrameTree` 确认 frame。普通 iframe 创建 isolated world 并设置 executionContextId；OOPIF 需要 Target discovery 和单独 attach。frame 导航后旧 contextId 必须丢弃。

## `WaitLoad` 过早或超时

SPA 可能不会产生传统 load event。先 `WaitLoadContext`，再用 `page.WaitFor` 等待业务 selector。不要只依赖固定 sleep。

## `NavigateIndeterminate`

命令可能已经到达 Chrome。使用 `MainFrameIdentityContext` 比较 loaderId、frameId 和 URL，再决定是否重试。

## 网络事件有响应但 body 为空

确认请求成功完成且 matcher 命中 URL path。重定向、缓存、Service Worker、下载或 streaming response 可能不提供普通 body。检查 status、MIME type 和 Chrome 返回的 CDP error。

## 页面首批接口没有捕获

`tab.Open` 后再调用 `network.Listen` 只监听注册完成后的请求，不保证覆盖首次导航请求。新页面使用 `network.OpenAndListenContext`；独立窗口使用 `network.OpenWindowAndListenContext`；由点击等动作创建的 popup 使用 `network.CapturePopup`。不要通过固定 sleep 或轮询 target 列表解决监听时序问题。

## `popup capture is already active`

同一个 browser 已有尚未关闭的 `PageCapture` 持有 auto-attach。先调用原捕获对象的 `Close()`，或在另一个 browser 连接上执行独立捕获。不要在捕获期间手动调用 `SetAutoAttach(false, false)` 绕过保护，否则 popup 首请求保证会失效。

## popup trigger 超时

为 `CapturePopup` 的 context 设置合理 deadline，并确认 trigger 确实创建了新的 page target。`CapturePopup` 已在内部 goroutine 执行 trigger；调用方不要再包一层 goroutine。trigger 返回成功但未创建 popup 时，函数会继续等待，直到 context 到期。

## Chrome 后台页面行为停滞

使用库默认启动参数，避免自行覆盖 background throttling 相关 flag。headed 模式可以最大化窗口。操作系统、电源策略和 Chrome 版本仍可能影响后台渲染。

## 离线 Cookie 显示 `<encrypted>`

这是预期行为。Chrome 使用系统密钥加密 Cookie，本库不会绕过系统保护。需要明文时，在合法授权的运行中浏览器上下文使用 CDP Cookie API。
