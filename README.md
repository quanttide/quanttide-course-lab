# 🧪 课程研发实验室

> 产品实验沙盒，自由折腾，零工程规范

画原型、写小网站、试实际效果。零工程规范，自由折腾。GitHub Pages 已开启，推上去就能看。

## 实验

一个实验一个目录，一张表看全部：

| # | 实验 | 目录 | 状态 | 线上 | 备注 |
|---|------|------|------|------|------|
| 1 | 创新系统原型 | [innovation-prototype/](innovation-prototype/) | [进行中] | [prototype.html](https://quanttide.github.io/quanttide-laboratory-of-course-development/innovation-prototype/prototype.html) | 量潮课堂 LMS 原型 v0.12，3 屏 + 30 组件 |
| 2 | 方案组装 provider（壳） | [src/provider/](src/provider/) | [已完成] | 本地服务，`go run ./cmd/server` → `/healthz` | 上一轮实现已吸收进平台 provider（v0.2.3-alpha.1），本目录只留壳待下一次实验 |

状态图例：`[进行中]` 还在迭代 · `[已完成]` 搞完了，稳定 · `[废弃]` 不搞了，留着参考

## 目录

```
innovation-prototype/     ← 创新系统原型（进行中）
src/provider/             ← 方案组装 provider（壳，已吸收进平台）
assets/                   ← 旧截图
docs/                     ← provider/studio 文档（历史档案）
```

## 规矩

1. 一个实验一个目录，自包含
2. 原型 HTML 直接放目录里，Pages 即部署
3. 实验登记到上面的表里
4. AI Agent 看 [AGENTS.md](AGENTS.md)

## 线上访问

`https://quanttide.github.io/quanttide-course-lab/<目录>/<文件>.html`
