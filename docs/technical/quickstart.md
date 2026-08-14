# 快速接入与常用场景

## 1. 引用模块

```bash
go get github.com/rongchenglong21-lang/cdpgo@latest
```

调用方只引入使用到的子包，不需要一个总入口包。

## 2. 启动 Chrome

```go
handle, err := browser.Launch(
    browser.WithHeadless(false),
    browser.WithPort(9222),
    browser.WithStartMaximized(true),
)
if err != nil {
    return err
}
defer handle.Close()

b, err := handle.Attach()
if err != nil {
    return err
}
defer b.Close()
```

复用已有 Chrome：

```go
b, err := browser.Attach("http://127.0.0.1:9222")
```

## 3. 普通标签页与独立窗口

在当前 Chrome 窗口中新建普通标签页：

```go
t, err := tab.Open(b, "https://example.com")
if err != nil {
    return err
}
defer tab.Close(b, t.TargetID())
```

创建独立顶层窗口：

```go
windowTab, err := tab.OpenInNewWindow(b, "https://example.com", false)
if err != nil {
    return err
}
defer tab.Close(b, windowTab.TargetID())

if err := browser.MaximizeWindowForTarget(b, windowTab.TargetID()); err != nil {
    return err
}
```

第三个参数为 `true` 时，Chrome 尽量在后台创建窗口以避免抢焦点。两种方式都使用同一 Chrome 进程、browser session 和 user-data-dir；独立窗口不是新的浏览器实例，也不是隔离 browser context。

## 4. 页面和元素

以下示例中的 `t` 可以来自 `Open` 或 `OpenInNewWindow`：

```go
ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
defer cancel()

if err := tab.WaitLoadContext(ctx, t); err != nil {
    return err
}

inputEl, err := page.WaitFor(t, "input[name=q]",
    page.WithWaitTimeout(10*time.Second),
)
if err != nil {
    return err
}
if err := inputEl.Fill("cdpgo"); err != nil {
    return err
}
if err := input.Press(t, "Enter"); err != nil {
    return err
}
```

读取页面：

```go
title, err := page.Title(t)
html, err := page.HTML(t)
text, err := page.Text(t)
count, err := js.EvalAs[int](t, "document.querySelectorAll('a').length")
```

生产代码应逐次检查错误；上面的连续赋值只展示 API。

## 5. 网络响应

### 5.1 已打开页面：监听后续请求

```go
ln, err := network.Listen(t, match.Prefix("/api/items"),
    network.WithBufferSize(32),
)
if err != nil {
    return err
}
defer ln.Stop()

for {
    select {
    case item, ok := <-ln.C():
        if !ok {
            if err := ln.Err(); err != nil {
                return fmt.Errorf("listener stopped: %w", err)
            }
            return nil
        }
        fmt.Println(item.Response.Status, len(item.Response.Body))
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

可选 matcher：`Exact`、`Prefix`、`Wildcard`、`Regex`。

这种兼容模式适合监听页面打开后的后续请求。`Listen` 只保证捕获注册完成以后发生的请求；如果 `tab.Open` 导航时就触发目标接口，监听可能来不及安装。

### 5.2 新开页面：从首次导航开始监听

```go
capture, err := network.OpenAndListenContext(
    ctx,
    b,
    "https://example.com",
    match.Prefix("/api/"),
    network.WithBufferSize(32),
)
if err != nil {
    return err
}
defer capture.Close()

for item := range capture.C() {
    fmt.Println(item.Response.Status, len(item.Response.Body))
}
if err := capture.Err(); err != nil {
    return err
}
```

需要独立顶层 Chrome 窗口时：

```go
capture, err := network.OpenWindowAndListenContext(
    ctx, b, "https://example.com", false, match.Prefix("/api/"),
)
```

这两个组合 API 都先创建 `about:blank` target，再启用 Network，最后导航到真实 URL，因此可以覆盖首次导航请求。返回的 `PageCapture` 同时拥有 tab 和 listener；调用一次 `capture.Close()` 即可，不要再单独关闭同一个 tab。

## 6. popup 首请求

```go
popupCapture, err := network.CapturePopup(
    ctx,
    b,
    match.Prefix("/api/"),
    func() error {
        // CapturePopup 已在 goroutine 中执行 trigger，无需再启动 goroutine。
        return input.Click(sourceTab, clickX, clickY)
    },
    network.WithBufferSize(32),
)
if err != nil {
    return err
}
defer popupCapture.Close()

popupTab := popupCapture.Tab
_ = popupTab // 可继续进行页面操作

for item := range popupCapture.C() {
    fmt.Println(item.Response.URL)
}
```

`CapturePopup` 在内部完成：注册 attached handler → 开启 auto-attach 并冻结新 target → 执行 trigger → 安装 Network 监听 → 解除新 target 冻结 → resume popup → 启用 Runtime。这样 popup 的首批请求不会早于监听器。

`ctx` 应设置合理的超时。每个 browser 同时只允许一个高层 popup 捕获；未关闭前再次调用会返回 `network.ErrPopupCaptureActive`。必须调用 `popupCapture.Close()` 释放 popup、listener 和 browser 级 auto-attach 所有权；捕获期间不要手动关闭 auto-attach。

## 7. iframe

```go
frame, ok, err := tab.FindFrame(t, "embedded-app")
if err != nil {
    return err
}
if !ok {
    return fmt.Errorf("frame not found")
}

contextID, err := tab.CreateIsolatedWorld(t, frame.ID, "cdpgo")
if err != nil {
    return err
}
t.SetExecutionContextID(contextID)
defer t.SetExecutionContextID(0)

value, err := js.EvalAs[string](t, "document.body.innerText")
```

frame 重载后重新创建 context。OOPIF 使用 `SetDiscoverTargets`、`GetTargets` 和 `AttachTo`。

## 8. 局部截图与拖拽

```go
image, err := page.Screenshot(t, page.WithClip(page.Clip{
    X: x, Y: y, Width: width, Height: height, Scale: 1,
}))

if err := input.MouseDown(t, startX, startY); err != nil {
    return err
}
for _, point := range trajectory {
    if err := input.Move(t, point.X, point.Y); err != nil {
        return err
    }
}
if err := input.MouseUp(t, endX, endY); err != nil {
    return err
}
```

识别算法、轨迹生成和重试策略由调用方实现。

## 9. 可靠导航

```go
before, err := tab.MainFrameIdentityContext(ctx, t)
if err != nil {
    return err
}

result, err := tab.NavigateWithResultContext(ctx, t, targetURL)
if err != nil {
    var navErr *tab.NavigateError
    if errors.As(err, &navErr) && navErr.Certainty == tab.NavigateIndeterminate {
        // 重新采样 frame/loader/URL，再判断是否需要重试。
    }
    return err
}

_ = before
_ = result.LoaderID
```

不要看到 timeout 就直接重复非幂等操作。

## 10. 搜索与 Markdown

```go
results, err := google.Search(debugURL, "golang cdp",
    cdp_search.WithMaxResults(20),
    cdp_search.WithMaxPages(2),
    cdp_search.WithTimeout(20*time.Second),
)

markdown, err := assistant.FetchMarkdownQuick(
    debugURL,
    "https://example.com",
    assistant.WithFetchTimeout(20*time.Second),
)
```

搜索引擎页面结构可能变化，应用应处理 `ErrNoResults` 并监控解析成功率。
