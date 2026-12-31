# Workflow Rules (Go)
- 验证命令：`go vet ./...` 和 `go test -race -v ./...`
- 开始修改前必须先输出修改计划与影响面，等待确认后再动手。
- 严禁直接修改或推送到 `main`，必须使用 `fix/issue-<编号>` 或 `feat/issue-<编号>` 分支。
- Go 约定：优先使用表驱动测试（table-driven tests），显式返回 `error`，禁止无故忽略错误或引入非必要的第三方依赖。
- 同一测试失败最多自动修补 3 轮，超限立即停下汇报原因。
- 提交 Commit 和创建 PR 时必须关联对应 Issue（例如 `Closes #<编号>`），并在 PR 描述中贴出 `go vet` 和 `go test` 的通过输出。