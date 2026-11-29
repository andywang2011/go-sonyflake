# go-sonyflake AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-sonyflake`：Sonyflake 分布式 ID 发号器。
- 零 go-* 依赖；消费方：demo API 订单/流水号。已发布 v0.2.0。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `New(cfg Config) (*Generator, error)` | **`MachineID` / 纪元由调用方注入**，无读主机元数据（与上游 sonyflake 的关键差异） |
| `generator.go` | `NextID()` 发号；时钟回拨处理 |

## 设计约束（doc.go 为事实源）

- 不读主机名/IP/MAC 生成 machine id（部署方从配置注入，避免容器环境不稳定）。
- 无 viper/env/Fatal/单例；错误返回 `error`。

## 改库规则

- ID 位布局 / 纪元变更 = 破坏性（历史 ID 解析失效）→ CHANGELOG + major。
- 行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：唯一性、并发（`-race`）、时钟回拨、MachineID 越界构造失败。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [examples/](examples/) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
