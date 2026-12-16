# 计划组装 provider（壳）

## 这是什么

方案组装实验的空壳，留给下一次实验。上一轮实验（需求 / 意图 / 蓝图 / 计划两层组装 + 大模型计算）已全部吸收进平台 provider：

- 实现：`apps/qtcloud-course/src/provider`
- 接口契约：`apps/qtcloud-course/docs/api-references/provider/`
- 领域规格：`docs/specification/`

保留的最小壳：`cmd/server` 只有 `/healthz`，`go.mod` 无外部依赖；下一次实验在这里直接加。

## 怎么访问

```bash
go run ./cmd/server          # 默认 :8080，可用 LISTEN_ADDR 覆盖
curl localhost:8080/healthz  # {"status":"ok"}
```

## 当前状态

[已完成] — 上一轮实现已吸收进平台 provider（provider/v0.2.3-alpha.1），本目录只留壳。
