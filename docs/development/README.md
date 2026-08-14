# 研发文档

本目录只存放 cdpgo 自身研发所需内容，不放业务接入说明。

- [设计决策](design-decisions.md)：模块边界和关键技术选择；
- [测试策略](testing.md)：单元、协议集成和 Chrome 实机测试；
- [发布流程](release.md)：GitHub、版本和发布门禁。

用户和引用项目应阅读 `docs/technical/`。

## 本地研发

```bash
go mod download
go test ./...
go test -race ./...
go vet ./...
```

新增功能应放入职责匹配的 package。网站域名、选择器、抓取字段和任务策略不得进入库。
