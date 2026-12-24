# V8 阶段文档：Apple HIG 极简美学前端重构与 AI 微交互

> **核心目标**：彻底重塑前端审美与交互品质，将原有“高饱和草绿/亮橙 + 固定 430px 手机壳 + 杂乱 Emoji”的外卖模板风格，升级为**克制、耐看、响应式、零外部依赖、100% 兼容严格 CSP** 的 Apple 极简现代 Web 应用。

---

## 1. 涉及源码文件一览

| 文件路径 | 核心改造内容 |
| --- | --- |
| `web/index.html` | 顶部粘性毛玻璃导航、分段控制器、3 列画廊网格、冰箱食材反查卡片、AI 拍照添菜与结构化配料编辑器、菜品详情毛玻璃 Sheet |
| `web/css/style.css` | 完整 Apple HIG Design Tokens、毛玻璃材质、大圆角弥散阴影、等宽数字、Apple Intelligence AI 扫描光晕动效、全端响应式断点 |
| `web/js/app.js` | 全站事件委托（零内联 `onclick`/`onerror`）、`safeImageUrl` + `escapeHtml` 纵深防 XSS、AI 上传即识图自动填表、配料 Chips 编辑器 |

---

## 2. 新旧视觉与工程架构对比

| 维度 | 旧版（V1–V5 外卖模板风） | 新版（V8 Apple 极简美学） |
| --- | --- | --- |
| **色彩体系** | 高饱和草绿 `#5bc155` + 亮橙 `#e86c3a` + 渐变色块 | `#F5F5F7` 云灰底 + `#FFFFFF` 纯白浮层 + `#1D1D1F` 炭黑主操作 + `#0071E3` 焦点蓝 |
| **材质与层级** | 实心白底 + 较多 `1px` 分割线 | `backdrop-filter: saturate(180%) blur(20px)` 半透明毛玻璃 + 连续大圆角 (`22px`) + 弥散轻阴影 |
| **图标与排版** | 杂乱 Emoji（👨‍🍳/🦝/🔥/📷）+ 普通数字 | 统一 `stroke-width="1.75"` 极细线性 SVG 图标 + `SF Pro / PingFang SC` + `tabular-nums` 等宽数字 |
| **布局适配** | 桌面端强行锁死 `430px` 居中手机壳 | 桌面端舒展为 `1120px` 居中 3 列杂志画廊，平板 2 列，手机平滑切换 1 列 + 底部毛玻璃 Tab Bar |
| **AI 智能体验** | 无 | 拖拽/选图触发 Apple Intelligence 渐变光晕扫描 -> 自动回填菜名/配料/热量 -> 卡片详情完整展示配料清单 |
| **前端安全性** | 存在内联 `onclick`/`onerror` 与 `image_url` 属性注入隐患 | **零内联脚本**（完美匹配 V6 `script-src 'self'` CSP）+ 全量 `safeImageUrl` / `escapeHtml` |

---

## 3. 核心设计细节与代码解析

### 3.1 Apple HIG Design Tokens（`web/css/style.css`）
通过 CSS 变量集中管理整站色阶、阴影、圆角与缓动曲线，保证全站视觉高度一致且易于维护：
```css
:root {
  --bg-page: #f5f5f7;                         /* Apple 经典浅云灰背景 */
  --bg-glass: rgba(255, 255, 255, 0.78);      /* 粘性毛玻璃导航基底 */
  --text-primary: #1d1d1f;                    /* 主文字炭黑，避免纯黑 #000 过硬 */
  --text-secondary: #6e6e73;                  /* 次级说明灰 */
  --ai-gradient: linear-gradient(135deg, #5e5ce6 0%, #bf5af2 50%, #ff375f 100%);
  --ease-apple: cubic-bezier(0.22, 1, 0.36, 1); /* 苹果风格阻尼减速曲线 */
}
```

### 3.2 零内联脚本事件委托（完美适配 V6 严格 CSP，`web/js/app.js`）
由于 V6 后端启用了 `Content-Security-Policy: script-src 'self'`，浏览器会拦截任何写在 HTML 字符串里的 `onclick="updateCart(...)"` 或 `onerror="this.src=..."`。

V8 采用标准现代前端模式彻底替代内联事件：
1. **全局图片加载兜底**：在 `document` 捕获阶段统一监听 `error` 事件，读取 `data-fallback` 自动替换兜底封面；
2. **统一 `data-action` 动作委托**：所有动态渲染卡片上的点赞、详情、加减购物车、编辑、删菜、改单状态、移除配料 Chip 均通过 `e.target.closest("[data-action]")` 集中分发，既消除内存泄漏风险，又满足最严苛的 CSP 安全头。

### 3.3 AI 识菜光晕与人机协同表单回填流程
1. 用户点击或将菜品图片拖入上传区 -> 前端立刻用 `URL.createObjectURL(file)` 呈现零延迟本地预览；
2. 上传区叠加 `.scanning` 极光外发光 + 半透明毛玻璃扫描遮罩（`@keyframes aiGlowPulse`）；
3. `POST /api/v1/ai/recognize-dish` 返回后，自动回填菜名、分类、参考价、热量、风味简介、标签以及结构化 `state.draftIngredients` 配料 Chips；
4. 下方展示元信息条（引擎名、是否命中 SHA-256 缓存、今日剩余配额），用户可随时点击 `×` 删除或新增配料，确认无误后一键保存入库。
