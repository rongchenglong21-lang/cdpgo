# GitHub 发布流程

## 1. 目标

- GitHub：<https://github.com/rongchenglong21-lang>
- 仓库：<https://github.com/rongchenglong21-lang/cdpgo>
- Module：`github.com/rongchenglong21-lang/cdpgo`
- License：MIT

## 2. 首次创建仓库

在 GitHub 创建名为 `cdpgo` 的空仓库，不自动生成 README、License 或 `.gitignore`，避免与本地文件冲突。

在项目目录执行：

```bash
git init
git branch -M main
git add .
git commit -m "feat: initialize cdpgo module"
git remote add origin git@github.com:rongchenglong21-lang/cdpgo.git
git push -u origin main
```

推送前使用 `git status` 和 `git remote -v` 核对范围。仓库中只能包含 cdpgo 项目文件。

## 3. 版本策略

- 首个确认版本：`v0.1.0`；
- 向后兼容修复：patch；
- 向后兼容功能：minor；
- `v1.0.0` 后的破坏性变更：新 major module path。

发布 tag：

```bash
git tag -a v0.1.0 -m "cdpgo v0.1.0"
git push origin v0.1.0
go list -m github.com/rongchenglong21-lang/cdpgo@v0.1.0
```

## 4. 发布门禁

- 工作区无临时文件和凭据；
- `CHANGELOG.md` 已更新；
- CI、race、vet 全部通过；
- 技术文档与实际默认值一致；
- Chrome 实机冒烟通过；
- tag 指向待发布 commit；
- `go list -m` 可以解析版本。

## 5. 私有与公开

本项目目标是公开仓库，调用方可直接 `go get`。若发布前暂时设为 private，调用方需要 GitHub 凭据，并设置：

```bash
go env -w GOPRIVATE=github.com/rongchenglong21-lang/*
```

公开后调用方不需要该设置。
