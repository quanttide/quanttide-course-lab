# 方案组装 provider

## 这是什么

《AI编程（vibe-coding）》课程的**方案组装服务端**（Go，风格对齐 qtcloud-course 的 provider）。把课程文档的「三、方案」按两层写进服务端：

- **框架层**（`/framework`）：16 个课时的结构、场景骨架与验收文案，不含例子名物，带「随例子」槽位标注；
- **例子层**（`/examples`）：游戏版 / 门店版的名物填空与课时标题，换例子只改这一层；
- **方案**（`/compose`、`/plan`）：**大模型做计算**——把例子层的填空套进框架层的槽位，组装出该课时的正式文本（标题 / 场景 / 验收标准），条数与框架严格一致。

对应课程文档的组合规则：正式文本由两层组合生成，课时框架给出结构与验收文案，贯穿例子填入名物。

## 怎么访问

```bash
export LLM_API_KEY=sk-...        # 或直接用已导出的 DEEPSEEK_API_KEY
export LISTEN_ADDR=:8080         # 可选，沿用历史 provider 的约定
go run ./cmd/server
```

浏览器打开 `http://localhost:8080/`：左侧选课点「组装」，看框架与结果的左右对照；或一键「组装第一章 / 组装全课程」。组装结果可存到 `data/`（已 gitignore，方便放数据）。

接口一览：

| 端点 | 说明 |
|------|------|
| `GET /healthz` | 健康检查 |
| `GET /framework` | 框架层全量 JSON |
| `GET /examples` | 例子层全量 JSON（两版） |
| `GET /prompt/{game\|store}/{课时}` | 看发给大模型的完整提示词，不调用、不花钱 |
| `GET /compose/{game\|store}/{课时}` | 组装单课时，内存缓存，重复调用免费 |
| `GET /plan/{game\|store}?scope=ch1\|all` | 组装一章 / 全课程方案 |

大模型走 OpenAI 兼容 `/chat/completions`，`LLM_BASE_URL` / `LLM_MODEL` 可换任意兼容供应商，默认 DeepSeek。未配密钥时 `/compose` 与 `/plan` 返回 502，`/prompt` 与页面浏览不受影响。

## 包结构

| 包 | 说明 |
|----|------|
| `cmd/server` | 入口：配置、路由、CORS |
| `internal/config` | 环境变量配置（LISTEN_ADDR / LLM_*） |
| `internal/domain` | 两层数据模型与内置数据（框架层 16 课时 + 例子层两版） |
| `internal/llm` | OpenAI 兼容大模型客户端 |
| `internal/compose` | 提示词组装、大模型调用、内存缓存 |
| `internal/handler` | HTTP 处理器与可视化页面 |

## 当前状态

[进行中] — 单课时组装与整章组装已跑通（DeepSeek），条数核对随响应返回；缓存为内存级，重启即失（与历史 provider 的内存存储口径一致）。

token 消耗：单课时组装约 600–800 tokens；组装一章（4 课）约 3k；组装全课程（16 课）约 12k，注意实验室月预算。
