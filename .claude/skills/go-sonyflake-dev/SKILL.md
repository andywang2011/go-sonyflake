---
name: go-sonyflake-dev
description: >-
  Modify, extend, or fix the go-sonyflake library (ID generator with injected
  MachineID, clock-rollback handling). Use when the user asks to change
  go-sonyflake itself or a defect is found. Not for app-side ID usage.
---

# go-sonyflake 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- ID 位布局 / 纪元 = 破坏性变更（历史 ID 解析失效）→ CHANGELOG + major。
- 禁读主机元数据（hostname/IP/MAC）；MachineID 由调用方注入。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go)。
2. 实现 + 测试（唯一性、并发 `-race`、时钟回拨、MachineID 越界）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 位布局未变或已标 major
- [ ] 回拨/并发有测试且 race 通过
- [ ] CHANGELOG / example 已同步；已提醒打 tag
