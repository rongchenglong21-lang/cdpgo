# 完整配置与默认值

## 1. Chrome 启动配置

`browser.Launch` 默认配置：

- `Port`：`9222`，合法范围 `1..65535`；
- `Headless`：`true`；
- `NoFocus`：`true`；
- `StartMaximized`：`false`；
- `DefaultArgs`：`true`；
- `StartTimeout`：`30s`；
- `ChromePath`：空，自动发现 Chrome；
- `Proxy`：空；
- `UserDataDir`：空，库创建并在关闭时清理临时 profile；
- `ExtraArgs`：空。

对应设置项：

- `browser.WithChromePath(path)`：指定 Chrome 可执行文件或 macOS app；
- `browser.WithPort(port)`：设置 remote-debugging port；
- `browser.WithProxy(proxy)`：添加 `--proxy-server`；
- `browser.WithUserDataDir(dir)`：复用指定 profile，库不会删除它；
- `browser.WithHeadless(bool)`：使用新版 headless；
- `browser.WithNoFocus(bool)`：headed 模式尽量不抢占焦点；
- `browser.WithStartMaximized(bool)`：headed 模式最大化；
- `browser.WithDefaultArgs(bool)`：启用或关闭库推荐的稳定性/自动化参数；
- `browser.WithExtraArgs(args...)`：附加 Chrome 参数；
- `browser.WithStartTimeout(duration)`：等待 `/json/version` 的最长时间。

`StartMaximized` 与 `NoFocus` 目标冲突时最大化优先；headless 模式忽略窗口最大化。

库默认增加后台计时器、renderer、occluded window 和 Memory Saver 相关禁用参数，以降低自动化页面被降频或丢弃的概率。这会提高后台页面稳定性，也可能增加 CPU 和内存使用，并默认禁用扩展。需要扩展或原生 Chrome 行为时使用 `WithDefaultArgs(false)`，再通过 `WithExtraArgs` 精确配置。

## 2. 连接和 Session

`browser.Attach`：

- `browser.WithHTTPTimeout` 默认 `10s`，必须大于零；
- `browser.WithConnOptions` 传递 WebSocket 配置；
- `browser.WithSessionOptions` 传递 CDP session 配置。

`conn` 默认配置：

- `WithDialTimeout`：默认 `10s`；
- `WithWriteTimeout`：默认 `10s`；
- `WithReadTimeout`：默认 `0`，表示不设置读 deadline。生命周期由连接关闭和上层 context 管理。

`protocol` 默认配置：

- `WithCallTimeout`：每个同步 CDP command 默认 `30s`。

连接远端 Chrome 时应缩短 HTTP/dial timeout；长耗时 Runtime 操作可适度增加 call timeout。

## 3. Tab

- `tab.WithWaitLoadTimeout`：`WaitLoad` 默认 `30s`；
- `tab.WithHTTPTimeout`：`List` 请求 `/json/list` 默认 `10s`。

`WaitLoadContext` 同时受到 context deadline 和 `WithWaitLoadTimeout` 限制，任意一个先到即返回。

## 4. Page

元素等待：

- `page.WithWaitTimeout`：默认 `30s`，必须大于零；
- `page.WithPollInterval`：默认 `100ms`，必须大于零。

截图：

- `page.WithFormat`：默认 `png`，支持 `png`、`jpeg`；
- `page.WithQuality`：JPEG 默认 `80`，范围 `0..100`；
- `page.WithClip`：CSS pixel 区域，width/height 必须大于零，scale 小于等于零时使用 `1`。

## 5. Input

- `input.WithButton`：默认 `left`，可用 `left`、`middle`、`right`；
- `input.WithModifiers`：位掩码，`1=Alt`、`2=Ctrl`、`4=Meta`、`8=Shift`；
- `input.WithTypeDelay`：默认 `0`，控制逐字符输入间隔。

拖拽由 `MouseDown`、多次 `Move` 和 `MouseUp` 组成。轨迹和节奏由调用方决定。

## 6. Network

- `network.WithBufferSize`：默认 `64`；
- `0` 表示无缓冲 channel；
- 负数会返回配置错误。

buffer 太小会使响应体读取协程等待消费；太大会增加内存占用。消费者必须持续读取 `C()`，并在通道关闭后检查 `Err()`。

同一组 `network.Option` 也适用于组合 API：

- `OpenAndListen` / `OpenAndListenContext`：普通新 tab，先监听再进行首次导航；
- `OpenWindowAndListen` / `OpenWindowAndListenContext`：独立顶层窗口，先监听再导航；
- `CapturePopup`：冻结新 popup，安装监听后再恢复执行。

`CapturePopup` 要求非空 context、browser、matcher 和 trigger。同一 browser 同时只能有一个高层 popup 捕获，调用方必须执行 `PageCapture.Close()`，以关闭所属 target 并释放 auto-attach 状态。

## 7. Accessibility

树读取：

- `ax.WithFilter`：默认 `true`，过滤 ignored/无意义节点；
- `ax.WithMaxDepth`：默认 `0`，不限制深度。

文本格式化：

- `ax.WithIndent`：默认两个空格；
- `ax.WithMaxLength`：默认 `0`，不截断；
- `ax.WithNodeIDs`：默认 `false`，启用后输出 backend node ref。

## 8. Assistant

- `assistant.WithFetchTimeout`：默认 `30s`；
- `assistant.WithWaitReady`：可选 CSS selector；
离线 storage API 的 `userDataDir` 应指向 Chrome User Data 根目录，而不是 `Default` 子目录。

## 9. Search

默认 `SearchOptions`：

- `MaxResults`：`30`；
- `MaxPages`：`3`；
- `Timeout`：`30s`；
- `Logger`：无输出 logger；
- 页面间和搜索后 delay：`0`；
- `Done`：`nil`。

可用设置：`WithMaxResults`、`WithMaxPages`、`WithTimeout`、`WithLogger`、`WithDelay`、`WithPageDelay`、`WithDone`。

结果数、页数和 timeout 必须为正数；delay 不得为负数，且 min 不能大于 max。`Validate` 可以在执行前显式检查配置。

## 10. 推荐生产配置

```go
b, err := browser.Attach(debugURL,
    browser.WithHTTPTimeout(5*time.Second),
    browser.WithConnOptions(
        conn.WithDialTimeout(5*time.Second),
        conn.WithWriteTimeout(10*time.Second),
    ),
    browser.WithSessionOptions(
        protocol.WithCallTimeout(20*time.Second),
    ),
)
```

具体数值应结合网络距离、页面复杂度和任务 deadline 调整。业务总 deadline 应高于单次 CDP call timeout，同时保留清理和重建时间。
