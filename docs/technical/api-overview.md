# API 包选择指南

## browser

使用场景：启动 Chrome、连接调试端口、最大化 target 所在窗口、观察浏览器断线。

常用入口：`Launch`、`Attach`、`CdpBrowser.Done`、`MaximizeWindowForTarget`。

## tab

使用场景：创建普通标签页或独立 Chrome 窗口、附加 target、导航、等待加载、auto-attach popup、发现 frame/OOPIF。

常用入口：`Open`、`OpenInNewWindow`、`AttachTo`、`NavigateWithResultContext`、`WaitLoadContext`、`GetFrameTree`、`CreateIsolatedWorld`。

- `Open`：在现有 Chrome 窗口中创建普通标签页；
- `OpenInNewWindow`：在同一 Chrome 进程和 browser context 中创建独立顶层窗口；
- `Close`：按 targetId 关闭普通标签页或独立窗口中的页面。

## page

使用场景：读取页面、查询元素、等待元素、点击/填写、截图。

常用入口：`Title`、`HTML`、`Text`、`Query`、`QueryAll`、`WaitFor`、`Screenshot`。

## js

使用场景：直接执行页面 JavaScript 或异步 Promise。

常用入口：`Eval`、`EvalAs[T]`、`EvalAsync`。

## input

使用场景：键盘输入、组合键、点击、双击、滚动和拖拽。

常用入口：`Type`、`Press`、`Click`、`Move`、`MouseDown`、`MouseUp`、`Scroll`。

## network 和 match

使用场景：在页面加载期间捕获匹配的请求、响应头和响应体；保证新页面或 popup 的首批请求不早于监听器。

常用入口：`network.Listen`、`OpenAndListen`、`OpenWindowAndListen`、`CapturePopup`、`PageCapture`、`match.Exact`、`Prefix`、`Wildcard`、`Regex`。

- `Listen`：监听一个已经存在的 tab，只保证捕获调用成功后的请求；
- `OpenAndListen`：创建普通 tab，先启用网络监听，再导航目标 URL；
- `OpenWindowAndListen`：在独立顶层窗口执行同样的原子时序；
- `CapturePopup`：在触发动作前冻结新 page target，监听完成后再放行；
- `PageCapture.Close`：按 listener → target → auto-attach 顺序清理资源。

`ListenFrozen`、`SetAutoAttach`、`NewFromAttached` 等低层 API 保留给需要自行编排 target 的高级调用方。普通项目优先使用三个高层组合 API。

## protocol 和 conn

使用场景：高级调用、库暂未封装的 CDP domain、自定义连接和命令 timeout。

一般业务优先使用上层 API。使用 `Call` 时应以 Chrome DevTools Protocol 文档中的 method 和 params 为准。

## ax

使用场景：获取可访问性树、生成紧凑文本快照、按 backend node 执行动作。

适合语义化页面理解和辅助 AI agent，不等同于完整 DOM。

## assistant

使用场景：网页转 Markdown、读取 Chrome Cookie/localStorage/IndexedDB/sessionStorage。

离线 Cookie 不解密系统加密值；IndexedDB 返回原始条目。需要完整业务对象时，优先在运行中的页面执行 JavaScript。

## cdp_search

使用场景：对 Google、Bing、Baidu 执行多页搜索并统一返回标题、URL、摘要。

它采用网络 HTML 优先、DOM fallback 的路线。选择器不是稳定协议，调用方应保留失败降级策略。
