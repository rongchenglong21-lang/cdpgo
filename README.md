# cdpgo

`cdpgo` 是一个面向 Go 的 Chrome DevTools Protocol 工具库，提供浏览器启动与连接、页面操作、网络响应捕获、iframe、键鼠输入、可访问性树、搜索引擎和浏览器存储读取能力。

模块地址：`github.com/rongchenglong21-lang/cdpgo`

## 特点

- 直接使用 CDP WebSocket，不依赖 Selenium 或 WebDriver；
- 支持 macOS、Linux 和 Windows 启动 Chrome；
- 支持 browser、target、tab 和 network listener 生命周期传播；
- 同时支持“先开页面再监听”和“监听就绪后才导航”的原子捕获模式；
- 内置 popup 冻结接管，保证网络监听早于 target 放行；
- 支持 context deadline 和导航结果确定性分类；
- 支持 iframe isolated world、OOPIF target、局部截图和拖拽；
- 提供 Functional Options，默认值可直接使用；
- 核心能力与具体网站业务解耦。

## 安装

```bash
go get github.com/rongchenglong21-lang/cdpgo@latest
```

要求 Go 1.25 或更高版本，并需要 Chromium/Google Chrome 或一个可访问的 Chrome remote-debugging endpoint。

## 最小示例

```go
package main

import (
    "fmt"
    "log"

    "github.com/rongchenglong21-lang/cdpgo/browser"
    "github.com/rongchenglong21-lang/cdpgo/page"
    "github.com/rongchenglong21-lang/cdpgo/tab"
)

func main() {
    handle, err := browser.Launch(browser.WithHeadless(true))
    if err != nil {
        log.Fatal(err)
    }
    defer handle.Close()

    b, err := handle.Attach()
    if err != nil {
        log.Fatal(err)
    }
    defer b.Close()

    t, err := tab.Open(b, "https://example.com")
    if err != nil {
        log.Fatal(err)
    }
    defer tab.Close(b, t.TargetID())

    if err := tab.WaitLoad(t); err != nil {
        log.Fatal(err)
    }
    title, err := page.Title(t)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(title)
}
```

也可以连接已经启动的 Chrome：

```go
b, err := browser.Attach("http://127.0.0.1:9222")
```

## 包结构

- `browser`：启动或连接 Chrome，管理浏览器生命周期与窗口；
- `tab`：普通标签页、独立窗口、target 附加、导航、auto-attach 和 frame；
- `page`、`js`、`input`：页面、JavaScript、DOM 和键鼠操作；
- `network`、`match`：请求/响应捕获、原子开页监听、popup 首请求与 URL 匹配；
- `protocol`、`conn`：CDP session 和 WebSocket 传输；
- `ax`：Accessibility Tree 快照与操作；
- `assistant`：网页转 Markdown 和 Chrome storage 读取；
- `cdp_search`：Google、Bing、Baidu 搜索封装。

## 文档

技术文档：

- [架构、技术路线与优缺点](docs/technical/architecture.md)
- [完整配置与默认值](docs/technical/configuration.md)
- [快速接入与常用场景](docs/technical/quickstart.md)
- [API 包选择指南](docs/technical/api-overview.md)
- [故障排查](docs/technical/troubleshooting.md)

研发文档：

- [研发入口](docs/development/README.md)
- [设计决策](docs/development/design-decisions.md)
- [测试策略](docs/development/testing.md)
- [发布流程](docs/development/release.md)

## 安全提示

Chrome remote debugging 拥有读取页面、执行 JavaScript 和访问浏览器数据的能力。只在可信网络开放调试端口，生产环境使用隔离 profile，禁止提交 Cookie、浏览器用户目录或抓取到的凭据。

## License

[MIT](LICENSE)
