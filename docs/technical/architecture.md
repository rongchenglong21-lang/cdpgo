# 架构、技术路线与优缺点

## 1. 项目定位

cdpgo 是 CDP 的轻量 Go 客户端和常用浏览器能力封装。它位于业务代码与 Chrome DevTools Protocol 之间：向下直接连接 Chrome WebSocket，向上提供 browser、tab、page、network 等稳定对象。

项目不负责具体网站的账号、选择器、数据字段、验证码识别模型、任务调度和数据持久化。这些内容由引用项目实现。

## 2. 技术路线

### 2.1 直接连接 Chrome DevTools Protocol

连接流程：

```text
Chrome /json/version
        ↓ 获取 webSocketDebuggerUrl
gorilla/websocket
        ↓ JSON CDP request/event
protocol.CdpSession
        ↓ browser session / flattened child session
browser.CdpBrowser → tab.CdpTab → page/network/input/js
```

每个请求使用原子递增 ID。`protocol.CdpSession` 将响应路由到对应 pending channel，并按 method 和 sessionId 分发事件。tab 使用 `Target.attachToTarget` 的 flattened session，多个 tab 可以共享同一个浏览器 WebSocket。

### 2.2 Functional Options

各包使用 `WithXxx` 形式配置，零配置可采用默认值。配置按层传递，例如 browser attach option 可以组合 conn 和 protocol option：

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

### 2.3 明确的生命周期传播

浏览器断线会关闭 `CdpSession.Done()`；`CdpBrowser.Done()` 向业务暴露同一生命周期。network listener 同时观察 session disconnect、tab detach 和 target destroy，退出后关闭 `Done()` 与数据通道，并通过 `Err()` 保存异常原因。

这一设计用于避免调用方永远阻塞在网络数据通道上。

### 2.4 context 与不确定结果

`CallContext` 允许调用方设置 deadline。但请求写入 WebSocket 后发生超时，只能证明调用方没有等到响应，不能证明 Chrome 没执行。

导航 API 因此区分：

- `NavigateNotInvoked`：发送前已确认失败；
- `NavigateObserved`：Chrome 返回明确结果；
- `NavigateIndeterminate`：超时、取消或断线，结果未知。

业务可以结合 `MainFrameIdentityContext` 返回的 frameId、loaderId 和 URL 判断页面是否已换代。

### 2.5 frame 与执行上下文

同一 target 内的 iframe 使用 `Page.getFrameTree` 和 `Page.createIsolatedWorld`，然后把 executionContextId 绑定到 `CdpTab`。`js.Eval` 会自动带上该 contextId。

跨进程 iframe 使用 Target discovery 查找 OOPIF target，再单独 attach。frame 导航后旧 execution context 会失效，需要重新创建。

### 2.6 网络响应关联

network 包按 requestId 关联：

```text
requestWillBeSent
        ↓ 保存请求
responseReceived
        ↓ 保存响应元数据
loadingFinished
        ↓ Network.getResponseBody
Intercepted{Request, Response}
```

响应体在 `loadingFinished` 后读取，支持 base64 解码。matcher 只匹配 URL path，减少 host/query 变化对规则的影响。

### 2.7 两种兼容的监听时序

已经存在的分步模式保持不变：

```text
tab.Open(targetURL) → network.Listen(tab)
```

它适合页面打开后的刷新、点击和轮询，只保证捕获 `Listen` 成功之后的请求。因为 `Target.createTarget` 已携带目标 URL，初始导航可能早于监听器。

需要捕获首批请求时使用原子模式：

```text
OpenAndListen
    ↓
创建 about:blank target
    ↓
注册 Network handlers + 等待 Network.enable 成功
    ↓
Page.navigate(targetURL)
```

普通 tab 使用 `OpenAndListen`，独立窗口使用 `OpenWindowAndListen`。二者返回 `PageCapture`，统一拥有 tab 和 listener 生命周期。

页面动作产生 popup 时使用 `CapturePopup`：

```text
订阅 attachedToTarget
→ autoAttach=true + waitForDebuggerOnStart=true
→ 异步执行 trigger
→ 接管第一个 frozen page target
→ 注册 Network handlers + 发送 Network.enable
→ autoAttach=true + waitForDebuggerOnStart=false
→ Runtime.runIfWaitingForDebugger
→ Runtime.enable
```

`CapturePopup` 在同一 browser 上实行独占，直到 `PageCapture.Close`。这是因为 auto-attach 是 browser 级状态，并发编排会互相改变冻结和 detach 语义。

## 3. 分层与依赖方向

```text
assistant / cdp_search
          ↓
ax / page / input / js / network / match
          ↓
tab / browser
          ↓
protocol
          ↓
conn
```

上层只能依赖下层，底层不引用业务包。这样可以单独测试 transport/session，也可以让调用方只使用所需的高层包。

## 4. 优点

- 没有 WebDriver 中间进程，调用链短，CDP 新能力可直接通过 `Call` 使用；
- Go API 较小，支持泛型 JavaScript 返回值和原始 CDP 扩展；
- browser/tab/listener 生命周期和断线原因可观测；
- 支持 popup 首请求捕获、iframe、OOPIF、局部截图和分步拖拽等复杂场景；
- 提供首请求捕获的高层原子 API，调用方无需手工维护易错时序；
- Chrome 启动、页面操作、网络捕获、搜索和存储能力集中在同一 module；
- MIT 许可证便于业务项目直接引用和二次开发；
- 不携带任何具体业务项目的域名、选择器或抓取模型。

## 5. 缺点与限制

- 不是完整 CDP schema 的自动生成绑定；未封装的 domain 需要使用底层 `Call`；
- API 主要围绕 Chromium，不能替代跨浏览器 WebDriver 测试框架；
- 搜索引擎 DOM 和 HTML 规则会随页面结构变化，需要持续维护；
- Chrome Cookies 的系统加密值不会解密，离线读取时以 `<encrypted>` 表示；
- IndexedDB 离线读取提供原始 LevelDB 条目，不保证还原所有 Blink 序列化对象；
- `CallContext` 超时后的命令结果可能不确定，非幂等操作必须由业务二次确认；
- remote-debugging endpoint 本身权限很高，错误暴露端口会产生安全风险；
- live Chrome 行为受 Chrome 版本、页面 CSP、OOPIF 和操作系统窗口管理影响。
- 同一 browser 同时只能运行一个高层 `CapturePopup`；并发 popup 应使用不同 browser connection 或由业务串行化。

## 6. 适用场景

- Go 服务或命令行工具中的 Chromium 自动化；
- 网络接口发现、响应捕获和页面数据采集；
- iframe、popup、Accessibility Tree 或复杂键鼠交互；
- 需要直接使用 CDP、又不希望引入大型自动化框架的项目。

不建议把它作为跨浏览器 UI 回归测试的唯一工具，也不建议直接把公网请求转发到未隔离的个人 Chrome profile。
