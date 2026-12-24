# V3 阶段文档：Redis 旁路缓存、去重点赞与实时热门排行榜

> **核心目标**：将 Redis 真正融入核心业务链路，落地高频读场景的 **Cache-Aside 旁路缓存**、高频互动场景的 **Set 去重点赞** 与 **ZSet 实时 Top N 排行榜**。

---

## 1. 涉及源码文件一览

| 分层 | 文件路径 | 核心职责 |
| --- | --- | --- |
| 基础设施层 | `internal/provider/redis.go` | 初始化 `go-redis/v9` 连接池并带 3s 超时 `Ping` 探活 |
| 实体层 | `internal/entity/dish.go` | 通过 `gorm:"-"` 声明运行时点赞字段 `LikeCount` / `Liked` |
| 业务层 | `internal/usecase/dish_usecase.go` | 实现 Cache-Aside 读写、随机 TTL、写删缓存、Set 点赞、ZSet 排行 |
| 接口层 | `internal/controller/dish_controller.go` | 暴露 `/dishes`、`/dishes/:id/like`、`/dishes/ranking` 接口 |

---

## 2. Redis 数据结构选型与 Key 规范

| 业务功能 | Redis 数据结构 | Key 命名格式 | 存什么 | 选型理由 |
| --- | --- | --- | --- | --- |
| 菜品列表缓存 | `String` | `kitchen:dishes:list:{userID}:{category}` | 菜品列表 JSON | 按用户与分类维度隔离；`GET/SET` 时间复杂度 `O(1)` |
| 菜品点赞去重 | `Set` | `kitchen:dish:likes:{dishID}` | 点过赞的 `userID` 集合 | 天然元素唯一（一人一赞）；`SADD/SREM/SCARD/SISMEMBER` 均 `O(1)` |
| 热门菜品排行 | `ZSet` | `kitchen:dish:rank` | `member=dishID`, `score=点赞数` | 跳表 + 哈希表结构；`ZINCRBY` `O(logN)`，`ZREVRANGE` 高效取 Top N |

---

## 3. 核心架构与数据流

### 3.1 Cache-Aside（旁路缓存）读写策略

```mermaid
flowchart LR
    subgraph Read["读路径：GET /api/v1/dishes"]
        R1["请求菜品列表"] --> R2{"有搜索 keyword?"}
        R2 -->|"是（离散查询）"| R5["直查 MySQL"]
        R2 -->|"否"| R3{"Redis GET 命中?"}
        R3 -->|"命中"| R7["attachLikeInfo 实时叠点赞"]
        R3 -->|"未命中 Cache Miss"| R4["回源查 MySQL"]
        R4 --> R6["SET 写缓存 (TTL = 10min + 0~120s随机)"]
        R6 --> R7
        R5 --> R7
    end

    subgraph Write["写路径：新增 / 编辑 / 删除菜品"]
        W1["写操作请求"] --> W2["先更新 MySQL 真源"]
        W2 --> W3["再 DEL 删除该用户全部列表缓存"]
    end
```

**三个核心设计细节**：
1. **为什么加随机 TTL（10 分钟 + 0~120 秒）？**
   - 防止大量菜品列表缓存同时过期，在同一毫秒集体回源打垮 MySQL（即 **防缓存雪崩**）。
2. **为什么写操作是“先改数据库，再删缓存”而不是“更新缓存”？**
   - 更新缓存会引入并发写顺序错乱覆盖脏数据，而且很多分类缓存未必会被立刻读到；直接删除缓存让下次读按需重建（懒加载），实现更简单、一致性更高。
3. **为什么点赞数不缓存进列表 JSON，而是每次 `attachLikeInfo` 实时查 Redis？**
   - 菜品基础信息（菜名、价格、图片）属于 **低频写、高频读**；点赞数属于 **高频变动**。若把点赞数塞进列表缓存，每次点赞都要删整个列表缓存导致命中率骤降。二者拆分后，既保住菜品缓存高命中率，又保证点赞数实时准确。

---

### 3.2 点赞与热门排行榜联动（Set + ZSet）

```mermaid
sequenceDiagram
    participant U as 前端用户
    participant S as DishUsecase
    participant R as Redis
    participant M as MySQL

    U->>S: POST /api/v1/dishes/:id/like
    S->>M: FindByID(dishID) 校验菜品存在
    S->>R: SISMEMBER kitchen:dish:likes:{id} userID
    alt 尚未点赞
        S->>R: SADD kitchen:dish:likes:{id} userID
        S->>R: ZINCRBY kitchen:dish:rank +1 {id}
    else 已经点过赞（取消点赞）
        S->>R: SREM kitchen:dish:likes:{id} userID
        S->>R: ZINCRBY kitchen:dish:rank -1 {id}
    end
    S->>R: SCARD kitchen:dish:likes:{id} 获取最新点赞数
    S-->>U: 返回 {dish_id, liked, like_count}
```

---

## 4. 关键代码逐行精讲

### 4.1 随机 TTL 回填缓存（`internal/usecase/dish_usecase.go`）
```go
// 缓存未命中后回源 MySQL，再将结果写入 Redis
if u.rdb != nil {
	if data, err := json.Marshal(dishes); err == nil {
		// 基础 10 分钟 + 0~120 秒随机抖动，错峰过期防止缓存雪崩
		ttl := dishCacheBaseTTL + time.Duration(rand.Intn(dishCacheJitterSec))*time.Second
		_ = u.rdb.Set(ctx, cacheKey, data, ttl).Err()
	}
}
```

### 4.2 删除菜品时的缓存与排行联动清理
```go
// 1. 删除 MySQL 主表数据
if err := u.dishRepo.DeleteByID(dishID); err != nil {
	return err
}
// 2. 删除该用户的菜品列表缓存
u.clearUserDishCache(ctx, userID)
// 3. 同步清除点赞 Set 与排行榜 ZSet 中的残留成员，防止排行榜出现已删菜品的“幽灵条目”
if u.rdb != nil {
	_ = u.rdb.Del(ctx, fmt.Sprintf(dishLikeSetFmt, dishID)).Err()
	_ = u.rdb.ZRem(ctx, dishRankKey, fmt.Sprintf("%d", dishID)).Err()
}
```

### 4.3 ZSet 排行榜回表补全展示字段
```go
// ZREVRANGE key 0 (topN-1) WITHSCORES：按 Score（点赞数）降序取 Top N
zs, err := u.rdb.ZRevRangeWithScores(ctx, dishRankKey, 0, topN-1).Result()
for _, z := range zs {
	if z.Score <= 0 { // 跳过已被取消点赞归零的菜品
		continue
	}
	var dishID uint
	_, _ = fmt.Sscanf(fmt.Sprint(z.Member), "%d", &dishID) // 解析菜品 ID
	dish, err := u.dishRepo.FindByID(dishID)               // 回查 MySQL 获取最新菜名/价格/封面图
	if err != nil {
		continue // 容错：菜品若已被删则跳过
	}
	// 组装展示 DTO 返回
}
```

---

## 5. 面试高频追问与 V6 进阶优化点

1. **问：Redis 里的 `clearUserDishCache` 用了 `KEYS` 命令，线上有什么风险？**
   - 答：Redis 是单线程执行命令，`KEYS pattern` 会全量扫描整个键空间，Key 数量达百万级时会阻塞 Redis 导致服务雪崩。生产级优化应改用非阻塞游标 `SCAN`，或者因为分类是固定集合，直接枚举已知分类 Key 一次 `DEL`。
2. **问：`ToggleLike` 连续执行 `SISMEMBER` + `SADD/SREM` + `ZINCRBY`，高并发双击会怎样？**
   - 答：两次并发请求可能同时读到 `alreadyLiked == false`，导致 `ZINCRBY` 被加两次但 `SADD` 去重只加一次，引起 Set 数量与 ZSet 分数不一致。V6 优化方向是将整个切换逻辑封装进 **Redis Lua 原子脚本**（根据 `SADD`/`SREM` 的真实返回值 `1/0` 决定是否 `ZINCRBY`）。
3. **问：为什么 `attachLikeInfo` 循环调用 `SCARD/SISMEMBER`，菜品多了怎么提速？**
   - 答：当前个人厨房菜单约 10~30 道菜，耗时在毫秒内；如果菜单扩展到数百道，可改为 **Redis Pipeline** 将所有命令合并为一次网络往返（RTT）。
