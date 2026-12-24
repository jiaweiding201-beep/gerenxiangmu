# 业务不变量清单（Business Invariants）

> **什么是不变量？** 不管需求怎么变、AI 怎么重构，**只要违反以下任意一条，就是严重 Bug 或业务事故**。  
> 所有开发、AI CR 子 Agent 分片审查、主 Agent 裁决与人工 Owner 评审，都必须逐条对照本文件。

| 编号 | 不变量名称 | 规则内容（必须始终成立） | 守护位置 | 违背后果 |
| --- | --- | --- | --- | --- |
| **BI-01** | **服务端权威定价** | 下单入参严禁接受前端价格；菜名与单价必须从 MySQL 现查并写入 `order_items` 快照，总价由后端累加计算。 | `dto/order_dto.go`, `usecase/order_usecase.go` | 0.01 元薅羊毛、历史账单随调价漂移 |
| **BI-02** | **下单主从原子性** | `orders` 与 `order_items` 必须处于同一 MySQL 事务内写入（先写主表拿 ID，再回填外键批量写明细），任一失败全量回滚。 | `repository/order_repo.go` | 出现“有订单无菜品”或“孤儿明细”脏数据 |
| **BI-03** | **订单状态单向终态 + 乐观锁** | 订单初始为 `pending`，仅允许订单本人单向流转至 `completed` 或 `cancelled`；必须通过 SQL `WHERE id=? AND user_id=? AND status='pending'` 检查 `RowsAffected==1`。 | `repository/order_repo.go`, `usecase/order_usecase.go` | TOCTOU 并发重改、已完成订单被恶意取消 |
| **BI-04** | **默认招牌菜全局只读** | `is_default = true` 且 `user_id = 0` 的系统招牌菜对所有人可见，但**任何用户均不得修改或删除**。 | `usecase/dish_usecase.go` | 公共菜单被篡改或误删 |
| **BI-05** | **私房菜强归属隔离（防 IDOR）** | 非默认私房菜仅归属者 `user_id` 本人可查看、修改、删除、点赞、下单；热门排行榜 `ranking` 与食材匹配 `match` **绝不能曝光他人私房菜**。 | `usecase/dish_usecase.go`, `usecase/order_usecase.go` | 隐私泄露、横向越权删改 |
| **BI-06** | **高频互动与基础缓存解耦** | 菜品列表缓存 JSON 不作为点赞真源；点赞数与个人点赞态由 Redis Set/ZSet 实时叠加；删菜必须同步清理列表缓存、点赞 Set 与排行 ZSet。 | `usecase/dish_usecase.go` | 点赞数冻结陈旧、排行榜出现已删菜“幽灵条目” |
| **BI-07** | **点赞计数强一致** | 翻转点赞状态与增减排行榜分数必须在同一个 Redis Lua 脚本中原子完成，归零时 `ZREM` 移出榜单。 | `usecase/dish_usecase.go` (`toggleLikeLua`) | 并发双击导致 Set 与 ZSet 分数漂移 |
| **BI-08** | **AI 成本护栏与内容去重** | 真实视觉大模型调用前必须经过用户日配额 Lua 原子检查；相同图片内容 SHA-256 优先命中 7 天缓存且不扣额度；**且不应在额度耗尽后仍无限制落盘占用磁盘**（见已知债 DEBT-05）。 | `usecase/ai_usecase.go` | 恶意刷接口爆账单或打满磁盘 |
| **BI-09** | **AI 输出不可信（Schema 收敛 + HITL）** | 模型输出必须剥离代码块、收敛到合法 5 大分类与合理数值范围；识别结果先回填表单展示，**必须由用户人工确认/微调后才保存入库**。 | `internal/ai/vision.go`, `web/js/app.js` | Prompt 注入、幻觉分类、脏数据静默入库 |
| **BI-10** | **菜品名称与字段边界一致** | DTO 校验上限、前端输入限制、AI 清洗上限必须 ≤ MySQL 列宽（当前存在 `name` 冲突，见 `DEBT-01`）。 | `dto/dish_dto.go`, `entity/dish.go`, `internal/ai/vision.go` | 线上触发 MySQL Data too long 运行时报错 |

## AI 变更前的 3 秒自检

修改核心链路前，先用这三句话拷问自己：
1. “我动的数据，谁是真源（MySQL 还是 Redis）？缓存/排行会不会出现幽灵或脏值？”
2. “如果两个请求在同一毫秒打进来，这段逻辑会不会竞争破坏不变量？”
3. “如果调用方是恶意的登录用户 B，能不能通过改 ID、改价格、改文件名、改图片里文字，碰到用户 A 的东西？”
