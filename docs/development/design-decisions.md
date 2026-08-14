# 设计决策

## DD-001：直接使用 CDP

选择 `gorilla/websocket` 和原始 JSON 消息，不引入 WebDriver。原因是项目需要 target、flattened session、OOPIF 和 network body 等 CDP 原生能力。

代价是库不会自动获得完整 schema 类型，新增 domain 需要手工封装或通过底层 `Call` 使用。

## DD-002：分层 package，而不是单一总入口

browser、tab、page、network 等包按职责拆分。调用方只依赖使用到的包；底层包不引用上层和业务包。

## DD-003：Functional Options

公开函数保持短参数列表，默认配置可直接运行。会引发 panic 或明显错误的配置在执行入口校验并返回 error。

## DD-004：flattened session

多个 target 共享 browser WebSocket，通过 sessionId 区分 child session。这是 popup 首请求捕获和 OOPIF 的基础。

## DD-005：生命周期必须可观察

browser、session 和 listener 提供 `Done`；异常退出提供 `Err`。调用方不应依靠无限阻塞或固定 sleep 推断对象是否仍存活。

## DD-006：不掩盖传输不确定性

命令写入后发生 timeout，库返回 indeterminate，而不是声称命令未执行。业务通过 loader/frame/URL 或自身幂等键确认结果。

## DD-007：通用能力与站点策略分离

库可以提供搜索引擎通用实现，但不接受业务项目专属账号、域名、选择器、风控判断和数据模型。站点规则变更必须可独立测试和替换。

## DD-008：Go module 与 GitHub 仓库一致

module path 固定为 `github.com/rongchenglong21-lang/cdpgo`。`v1` 直接使用该路径，未来破坏性 `v2` 使用 `/v2`。

## DD-009：兼容分步监听，同时提供原子首请求捕获

`tab.Open + network.Listen` 保持原有含义，不偷偷改变导航行为。新增 `network.OpenAndListen` 和 `OpenWindowAndListen`，通过 about:blank 把 listener 安装放到目标导航之前。

两种模式使用同一个 `CdpListener`，后续读取方式一致；区别只在是否承诺捕获初始导航请求。

## DD-010：popup 时序由库拥有

popup 的 auto-attach、冻结、异步 trigger、停止后续冻结、resume、Runtime 和清理顺序容易出错，因此由 `CapturePopup` 固化。它返回 `PageCapture`，要求调用方通过 `Close` 一次性清理。

auto-attach 是 browser 级可变状态，同一 browser 只允许一个高层 popup capture，避免两个调用互相 detach child session。
