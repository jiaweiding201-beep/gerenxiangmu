/**
 * ============================================================================
 * 香香小厨房 V1–V8 前端交互脚本
 * V6 安全实践：全站零内联 onclick/onerror（100% 兼容严格 CSP），所有图片 URL 均经
 *              safeImageUrl 白名单过滤，所有文本与属性均经 escapeHtml 转义防 XSS。
 * V7 智能体验：上传图片自动触发 AI 视觉识菜（回填菜名/分类/定价/热量/结构化配料/标签）、
 *              支持结构化配料 Chips 可视化增删、以及「冰箱里有什么」食材反查菜谱。
 * V8 极简美学：响应式画廊卡片、菜品详情毛玻璃 Sheet、Apple Intelligence 扫描光晕动效。
 * ============================================================================
 */

// 系统合法分类枚举（首位 "全部" 用于前端全览切换）
const CATEGORIES = [
  { key: "全部", label: "全部" },
  { key: "主食套餐饭", label: "主食套餐饭" },
  { key: "鲜蔬", label: "鲜蔬" },
  { key: "小食", label: "小食" },
  { key: "水果 & 酸奶", label: "水果 & 酸奶" },
  { key: "主食 & 粗粮", label: "主食 & 粗粮" },
];

// 默认兜底菜品封面图路径
const FALLBACK_IMG = "/assets/dish_beef_rice.jpg";

// 全局前端响应式状态仓库
const state = {
  token: localStorage.getItem("kitchen_token") || "",               // JWT 登录凭证
  user: JSON.parse(localStorage.getItem("kitchen_user") || "null"), // 当前登录用户信息
  dishes: [],                                                       // 当前可见菜品列表（含 V7 配料/热量与 V3 点赞）
  ranking: [],                                                      // V3/V6 热门排行榜列表
  activeCategory: "全部",                                           // 当前选中的分类胶囊
  keyword: "",                                                      // 当前搜索关键词
  cart: {},                                                         // 购物车映射：{ dishId: quantity }
  orders: [],                                                       // V2 历史订单列表
  authMode: "login",                                                // 登录弹窗模式："login" | "register"
  randomPick: null,                                                 // 当前随机挑中的菜品对象
  draftIngredients: [],                                             // V7 表单中正在编辑的结构化配料数组 [{name, amount}]
};

// ============================================================================
// 一、V6 前端安全与网络请求基础工具
// ============================================================================

/**
 * escapeHtml 对任意动态字符串执行 HTML 实体转义，防止插入 innerHTML 时触发存储型 XSS。
 */
function escapeHtml(str) {
  return String(str ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

/**
 * safeImageUrl 对菜品图片地址执行前端协议白名单校验（与后端 V6 IsSafeImageURL 形成纵深防御）。
 * 仅允许本站 /assets/、/uploads/ 或公网 https:// 链接，非法地址自动降级为默认封面图。
 */
function safeImageUrl(raw) {
  const url = String(raw || "").trim();
  if (!url) return FALLBACK_IMG;
  if (/["'<>\\\r\n]/.test(url)) return FALLBACK_IMG; // 拒绝含引号/尖括号的潜在属性注入
  if (url.startsWith("/uploads/") || url.startsWith("/assets/")) {
    return url.includes("..") ? FALLBACK_IMG : url;
  }
  if (url.startsWith("https://")) {
    return url;
  }
  return FALLBACK_IMG;
}

/**
 * apiRequest 统一封装后端 fetch 请求：自动挂载 Bearer Token、统一解包 code/msg/data 与处理 401 失效跳转。
 */
async function apiRequest(path, options = {}) {
  const headers = { ...(options.headers || {}) };
  if (state.token) {
    headers["Authorization"] = `Bearer ${state.token}`; // 挂载 JWT 供后端 V4 双校验
  }
  // 非 FormData 请求体默认声明 UTF-8 JSON 类型
  if (!(options.body instanceof FormData) && options.body && !headers["Content-Type"]) {
    headers["Content-Type"] = "application/json";
  }

  const res = await fetch(path, { ...options, headers });
  const json = await res.json();

  if (json.code === 401) { // Token 过期、主动退出或被新设备顶号时清理本地状态并拉起登录弹窗
    clearLocalAuth();
    showToast(json.msg || "登录状态已失效，请重新登录");
    openModal("modal-auth");
    throw new Error(json.msg || "请先登录");
  }
  if (json.code !== 0) { // 非 0 业务码统一抛出友好错误文案
    throw new Error(json.msg || "请求失败");
  }
  return json.data;
}

/** showToast 在顶部弹出极简毛玻璃提示条，2.6 秒后自动收起。 */
function showToast(msg) {
  const el = document.getElementById("toast");
  el.textContent = msg;
  el.classList.remove("hidden");
  clearTimeout(showToast._timer);
  showToast._timer = setTimeout(() => el.classList.add("hidden"), 2600);
}

/** 弹窗显隐控制辅助函数。 */
function openModal(id) { document.getElementById(id).classList.remove("hidden"); }
function closeModal(id) { document.getElementById(id).classList.add("hidden"); }

/** requireLoginThen 统一前置登录守卫：未登录时弹出登录框，已登录则直接执行业务回调。 */
function requireLoginThen(callback) {
  if (!state.token) {
    showToast("请先登录账号后再操作");
    openModal("modal-auth");
    return;
  }
  callback();
}

// ============================================================================
// 二、初始化与页面切换
// ============================================================================

async function init() {
  bindEvents();           // 统一注册全站事件监听器（零内联脚本）
  renderUserUI();         // 同步导航与个人页用户态
  await checkHealth();    // 探测 MySQL / Redis / AI 引擎实时状态
  await loadDishes();     // 拉取菜品菜单（享受 V3 缓存与 V7 配料数据）
  await loadOrders();     // 拉取历史订单
  await loadRanking();    // 拉取热门排行榜
}

/** switchPage 同步桌面端分段导航与移动端底部 Tab Bar 的激活状态并切换主视图。 */
function switchPage(pageKey) {
  document.querySelectorAll(".seg-btn, .tab-item").forEach((b) => {
    b.classList.toggle("active", b.dataset.page === pageKey);
  });
  document.querySelectorAll(".page").forEach((p) => {
    p.classList.toggle("active", p.id === `page-${pageKey}`);
  });
  if (pageKey === "me") checkHealth();
  if (pageKey === "orders") loadOrders();
  if (pageKey === "discover") loadRanking();
  window.scrollTo({ top: 0, behavior: "smooth" });
}

/** checkHealth 调用 /api/v1/health 检测 MySQL、Redis 及 V7 AI 引擎工作模式。 */
async function checkHealth() {
  const pill = document.getElementById("health-status");
  const aiEl = document.getElementById("ai-engine-status");
  try {
    const data = await apiRequest("/api/v1/health");
    pill.textContent = `MySQL:${data.mysql} · Redis:${data.redis}`;
    pill.className = "status-pill ok";
    aiEl.textContent = data.ai === "mock" ? "演示模式 (填 AI_API_KEY 切大模型)" : `大模型在线 · ${data.ai}`;
  } catch (e) {
    pill.textContent = "未连接后端";
    pill.className = "status-pill err";
    aiEl.textContent = "离线";
  }
}

// ============================================================================
// 三、厨房菜单渲染、分类过滤与 V8 菜品详情 Sheet
// ============================================================================

async function loadDishes() {
  try {
    const query = state.keyword ? `?keyword=${encodeURIComponent(state.keyword)}` : "";
    const list = await apiRequest(`/api/v1/dishes${query}`);
    state.dishes = list || [];
    document.getElementById("me-dish-count").textContent = `${state.dishes.length} 道`;
    renderCategoryBar();
    renderDishes();
    renderCartBar();
  } catch (err) {
    document.getElementById("dish-list-container").innerHTML = `
      <div class="empty-state">
        <p style="font-weight:600;margin-bottom:6px;">暂时无法连接后端服务</p>
        <p>请确认 Go 服务已启动并监听当前端口</p>
      </div>`;
  }
}

/** renderCategoryBar 渲染横向 Apple 风格分类胶囊（含每类数量统计）。 */
function renderCategoryBar() {
  const bar = document.getElementById("category-bar");
  bar.innerHTML = CATEGORIES.map((c) => {
    const active = c.key === state.activeCategory ? "active" : "";
    const count = c.key === "全部"
      ? state.dishes.length
      : state.dishes.filter((d) => d.category === c.key).length;
    return `<button type="button" class="cat-pill ${active}" data-cat="${escapeHtml(c.key)}">${escapeHtml(c.label)} (${count})</button>`;
  }).join("");
}

/** renderDishes 按当前激活分类渲染 3 列 Apple 极简菜品画廊卡片。 */
function renderDishes() {
  const container = document.getElementById("dish-list-container");
  const filtered = state.activeCategory === "全部"
    ? state.dishes
    : state.dishes.filter((d) => d.category === state.activeCategory);

  if (!filtered.length) {
    container.innerHTML = `<div class="empty-state">该分类下暂无菜品，点击右上角「AI 添菜」拍张照自动录入吧</div>`;
    return;
  }

  container.innerHTML = filtered.map(renderDishCard).join("");
}

/** renderDishCard 生成单张 V8 菜品画廊卡片 HTML（展示封面、AI 标识、热量、简介、配料 Chips、等宽价格与步进器）。 */
function renderDishCard(dish) {
  const count = state.cart[dish.id] || 0;
  const imgSrc = escapeHtml(safeImageUrl(dish.image_url));
  const safeName = escapeHtml(dish.name);
  const desc = escapeHtml(dish.description || "私房现做美味，点击卡片查看详细配料");
  const ings = Array.isArray(dish.ingredients) ? dish.ingredients.slice(0, 4) : [];
  const likeClass = dish.liked ? "like-float-btn liked" : "like-float-btn";

  // SVG 线性心形图标（点赞时实心填充）
  const heartSvg = `<svg class="icon" viewBox="0 0 24 24" fill="${dish.liked ? "currentColor" : "none"}" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"></path></svg>`;

  const ownerActions = dish.is_default
    ? ""
    : `<span class="dish-owner-actions">
         <button type="button" class="mini-link-btn" data-action="edit-dish" data-id="${dish.id}">编辑</button>
         <button type="button" class="mini-link-btn danger" data-action="delete-dish" data-id="${dish.id}">删除</button>
       </span>`;

  return `
    <article class="dish-card">
      <div class="dish-media" data-action="open-detail" data-id="${dish.id}">
        <img src="${imgSrc}" alt="${safeName}" data-fallback="${FALLBACK_IMG}" />
        <div class="media-badges">
          <span class="glass-badge">${dish.is_default ? "招牌" : "私房菜"}</span>
          ${dish.ai_recognized ? `<span class="glass-badge ai">AI 识菜</span>` : ""}
        </div>
        <button type="button" class="${likeClass}" data-action="toggle-like" data-id="${dish.id}" aria-label="点赞">
          ${heartSvg}
          <span>${Number(dish.like_count || 0)}</span>
        </button>
      </div>

      <div class="dish-body">
        <div class="dish-head-row">
          <h3 class="dish-name" data-action="open-detail" data-id="${dish.id}">${safeName}</h3>
          ${dish.calories > 0 ? `<span class="dish-kcal">${Number(dish.calories)} kcal</span>` : ""}
        </div>

        <p class="dish-desc">${desc}</p>

        ${ings.length ? `<div class="dish-ing-preview">${ings.map((i) => `<span class="ing-chip">${escapeHtml(i.name)}</span>`).join("")}</div>` : ""}

        <div class="dish-footer">
          <div class="dish-price-group">
            <span class="dish-price">${Number(dish.price).toFixed(2)}</span>
            ${ownerActions}
          </div>
          <div class="stepper">
            ${count > 0 ? `<button type="button" class="step-btn minus" data-action="cart-delta" data-id="${dish.id}" data-delta="-1">−</button><span class="step-count">${count}</span>` : ""}
            <button type="button" class="step-btn plus" data-action="cart-delta" data-id="${dish.id}" data-delta="1">＋</button>
          </div>
        </div>
      </div>
    </article>`;
}

/** openDishDetailModal 打开 V8 菜品详情毛玻璃弹窗，完整展示配料清单、热量与口味标签。 */
function openDishDetailModal(dishId) {
  const dish = state.dishes.find((d) => d.id === dishId);
  if (!dish) return;
  const imgSrc = escapeHtml(safeImageUrl(dish.image_url));
  const ings = Array.isArray(dish.ingredients) ? dish.ingredients : [];
  const tags = Array.isArray(dish.tags) ? dish.tags : [];

  document.getElementById("dish-detail-body").innerHTML = `
    <img class="detail-cover" src="${imgSrc}" alt="${escapeHtml(dish.name)}" data-fallback="${FALLBACK_IMG}" />
    <div class="detail-title-row">
      <h3 class="detail-title">${escapeHtml(dish.name)}</h3>
      ${dish.calories > 0 ? `<span class="dish-kcal">${Number(dish.calories)} kcal</span>` : ""}
    </div>
    <p class="card-sub" style="margin-top:8px;">${escapeHtml(dish.description || "暂无菜品描述")}</p>
    ${tags.length ? `<div class="detail-tags">${tags.map((t) => `<span class="detail-tag">${escapeHtml(t)}</span>`).join("")}</div>` : ""}
    <div style="margin-top:16px;">
      <p class="eyebrow">INGREDIENTS · 配料清单</p>
      ${ings.length
        ? `<div class="detail-ing-grid">${ings.map((i) => `<div class="detail-ing-item"><span>${escapeHtml(i.name)}</span><span>${escapeHtml(i.amount || "适量")}</span></div>`).join("")}</div>`
        : `<p class="card-sub" style="margin:8px 0 18px;">暂无配料记录，可通过编辑或 AI 识菜补全</p>`}
    </div>
    <div class="detail-footer">
      <span class="dish-price">${Number(dish.price).toFixed(2)}</span>
      <div style="display:flex;gap:10px;">
        <button type="button" class="secondary-pill-btn" data-action="toggle-like" data-id="${dish.id}">${dish.liked ? "已赞" : "点赞"} (${Number(dish.like_count || 0)})</button>
        <button type="button" class="primary-pill-btn" data-action="detail-add-cart" data-id="${dish.id}">加入购物车</button>
      </div>
    </div>`;
  openModal("modal-dish-detail");
}

// ============================================================================
// 四、购物车、下单与 V2/V6 历史订单
// ============================================================================

function updateCart(dishId, delta) {
  const next = (state.cart[dishId] || 0) + delta;
  if (next <= 0) delete state.cart[dishId];
  else state.cart[dishId] = next;
  renderDishes();
  renderCartBar();
  renderCartDrawer();
}

function renderCartBar() {
  const badge = document.getElementById("cart-badge");
  const totalEl = document.getElementById("cart-total");
  const checkoutBtn = document.getElementById("btn-checkout");
  let totalCount = 0;
  let totalPrice = 0;

  for (const [idStr, qty] of Object.entries(state.cart)) {
    const dish = state.dishes.find((d) => d.id === Number(idStr));
    if (dish) {
      totalCount += qty;
      totalPrice += dish.price * qty;
    }
  }

  if (totalCount > 0) {
    badge.textContent = String(totalCount);
    badge.classList.remove("hidden");
    totalEl.textContent = `合计 ¥${totalPrice.toFixed(2)}`;
    totalEl.classList.add("has-items");
    checkoutBtn.classList.remove("disabled");
  } else {
    badge.classList.add("hidden");
    totalEl.textContent = "未选购菜品";
    totalEl.classList.remove("has-items");
    checkoutBtn.classList.add("disabled");
  }
}

function renderCartDrawer() {
  const listEl = document.getElementById("cart-items-list");
  const entries = Object.entries(state.cart)
    .map(([id, qty]) => ({ dish: state.dishes.find((d) => d.id === Number(id)), qty }))
    .filter((item) => item.dish);

  if (!entries.length) {
    listEl.innerHTML = `<div class="empty-state">购物车空空如也</div>`;
    return;
  }

  listEl.innerHTML = entries.map(({ dish, qty }) => `
    <div class="cart-row">
      <div>
        <div class="cart-row-name">${escapeHtml(dish.name)}</div>
        <div class="cart-row-price">¥${(dish.price * qty).toFixed(2)}</div>
      </div>
      <div class="stepper">
        <button type="button" class="step-btn minus" data-action="cart-delta" data-id="${dish.id}" data-delta="-1">−</button>
        <span class="step-count">${qty}</span>
        <button type="button" class="step-btn plus" data-action="cart-delta" data-id="${dish.id}" data-delta="1">＋</button>
      </div>
    </div>`).join("");
}

async function loadOrders() {
  if (!state.token) {
    state.orders = [];
    renderOrders();
    return;
  }
  try {
    const list = await apiRequest("/api/v1/orders");
    state.orders = list || [];
  } catch (err) {
    state.orders = [];
  }
  renderOrders();
}

async function updateOrderStatus(orderId, status) {
  const actionText = status === "completed" ? "标记为已完成" : "取消这笔订单";
  if (!confirm(`确定要${actionText}吗？`)) return;
  try {
    await apiRequest(`/api/v1/orders/${orderId}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    });
    showToast(status === "completed" ? "订单已完成出餐" : "已取消该订单");
    await loadOrders();
  } catch (err) {
    showToast(err.message);
  }
}

function formatOrderTime(isoStr) {
  if (!isoStr) return "";
  const d = new Date(isoStr);
  return Number.isNaN(d.getTime()) ? isoStr : d.toLocaleString("zh-CN", { hour12: false });
}

function renderOrders() {
  const container = document.getElementById("orders-container");
  if (!state.token) {
    container.innerHTML = `<div class="empty-state">登录后即可同步与管理你的历史订单</div>`;
    return;
  }
  if (!state.orders.length) {
    container.innerHTML = `<div class="empty-state">还没有下单记录，去厨房挑几道喜欢的菜吧</div>`;
    return;
  }

  const statusMap = {
    pending: { text: "待制作", cls: "status-pending" },
    completed: { text: "已完成", cls: "status-completed" },
    cancelled: { text: "已取消", cls: "status-cancelled" },
  };

  container.innerHTML = state.orders.map((order) => {
    const st = statusMap[order.status] || { text: order.status, cls: "" };
    const items = order.items || [];
    const actionsHtml = order.status === "pending"
      ? `<div class="order-actions">
           <button type="button" class="order-btn cancel" data-action="order-status" data-id="${order.id}" data-status="cancelled">取消</button>
           <button type="button" class="order-btn complete" data-action="order-status" data-id="${order.id}" data-status="completed">已完成</button>
         </div>`
      : "";
    return `
      <div class="order-card">
        <div class="order-head">
          <span class="order-no">${escapeHtml(order.order_no || "#" + order.id)}</span>
          <span class="order-status ${st.cls}">${escapeHtml(st.text)}</span>
        </div>
        <div class="order-time">${escapeHtml(formatOrderTime(order.created_at))}</div>
        ${items.map((it) => `<div class="order-item-line"><span>${escapeHtml(it.dish_name)} × ${Number(it.quantity)}</span><span>¥${(Number(it.price) * Number(it.quantity)).toFixed(2)}</span></div>`).join("")}
        <div class="order-foot-row">
          <span class="order-total">合计 ¥${Number(order.total_amount).toFixed(2)}</span>
          ${actionsHtml}
        </div>
      </div>`;
  }).join("");
}

// ============================================================================
// 五、发现页：V7 冰箱食材反查菜谱 + V3 热门排行榜
// ============================================================================

async function loadRanking() {
  try {
    const list = await apiRequest("/api/v1/dishes/ranking");
    state.ranking = list || [];
  } catch (err) {
    state.ranking = [];
  }
  renderRanking();
}

function renderRanking() {
  const el = document.getElementById("ranking-container");
  if (!state.ranking.length) {
    el.innerHTML = `<div class="empty-state" style="padding:24px;">暂无上榜菜品，去厨房给喜欢的菜点个赞吧</div>`;
    return;
  }
  el.innerHTML = state.ranking.map((item, idx) => `
    <div class="rank-card">
      <div class="rank-num ${idx < 3 ? "top" : ""}">${idx + 1}</div>
      <img class="rank-img" src="${escapeHtml(safeImageUrl(item.image_url))}" alt="${escapeHtml(item.name)}" data-fallback="${FALLBACK_IMG}" />
      <div class="rank-info">
        <div class="rank-name">${escapeHtml(item.name)}</div>
        <div class="rank-sub">¥${Number(item.price).toFixed(2)}${item.calories > 0 ? ` · ${Number(item.calories)} kcal` : ""}</div>
      </div>
      <div class="rank-likes">♥ ${Number(item.like_count)}</div>
    </div>`).join("");
}

/** matchByFridgeIngredients 调用 V7 /api/v1/dishes/match 根据冰箱现有食材匹配推荐菜品。 */
async function matchByFridgeIngredients() {
  const input = document.getElementById("fridge-input");
  const raw = input.value.trim();
  const out = document.getElementById("fridge-result");
  if (!raw) {
    showToast("请先输入 1~3 种冰箱里的食材");
    return;
  }
  try {
    const list = await apiRequest(`/api/v1/dishes/match?ingredients=${encodeURIComponent(raw)}`);
    if (!list || !list.length) {
      out.innerHTML = `<div class="empty-state" style="padding:18px;">暂未在当前菜单配料库中匹配到相关菜品</div>`;
      return;
    }
    out.innerHTML = list.map((m) => `
      <div class="match-row" data-action="open-detail" data-id="${m.dish.id}">
        <img class="match-img" src="${escapeHtml(safeImageUrl(m.dish.image_url))}" alt="${escapeHtml(m.dish.name)}" data-fallback="${FALLBACK_IMG}" />
        <div class="match-info">
          <div class="match-name">${escapeHtml(m.dish.name)}</div>
          <div class="match-hits">命中食材：${escapeHtml((m.matched_ingredients || []).join("、"))}</div>
        </div>
        <span class="match-score">匹配 ${Number(m.match_score)}%</span>
      </div>`).join("");
  } catch (err) {
    showToast(err.message);
  }
}

// ============================================================================
// 六、V7 AI 拍照识菜与结构化配料 Chips 编辑器
// ============================================================================

/** renderDraftIngredients 渲染弹窗内可增删的结构化配料 Chips。 */
function renderDraftIngredients() {
  const wrap = document.getElementById("ingredient-chips-editor");
  if (!state.draftIngredients.length) {
    wrap.innerHTML = `<span class="form-hint">暂无配料，上传图片可由 AI 自动提取或下方手动添加</span>`;
    return;
  }
  wrap.innerHTML = state.draftIngredients.map((ing, idx) => `
    <span class="ing-edit-chip">
      <span>${escapeHtml(ing.name)}</span>
      ${ing.amount ? `<small>${escapeHtml(ing.amount)}</small>` : ""}
      <button type="button" class="ing-remove-btn" data-action="remove-ing" data-index="${idx}" aria-label="移除配料">×</button>
    </span>`).join("");
}

function openAddDishModal() {
  document.getElementById("dish-modal-title").textContent = "AI 拍照添加私房菜";
  document.getElementById("add-dish-submit").textContent = "保存到我的菜单";
  document.getElementById("dish-edit-id").value = "";
  document.getElementById("dish-ai-recognized").value = "false";
  document.getElementById("add-dish-form").reset();
  document.getElementById("toggle-auto-ai").checked = true;
  document.getElementById("dish-preview").classList.add("hidden");
  document.getElementById("upload-placeholder").classList.remove("hidden");
  document.getElementById("ai-meta-banner").classList.add("hidden");
  state.draftIngredients = [];
  renderDraftIngredients();
  openModal("modal-add-dish");
}

function openEditDishModal(id) {
  const dish = state.dishes.find((d) => d.id === id);
  if (!dish) return;
  document.getElementById("dish-modal-title").textContent = "编辑私房菜";
  document.getElementById("add-dish-submit").textContent = "保存修改";
  document.getElementById("dish-edit-id").value = String(dish.id);
  document.getElementById("dish-ai-recognized").value = dish.ai_recognized ? "true" : "false";
  document.getElementById("dish-name").value = dish.name || "";
  document.getElementById("dish-price").value = dish.price;
  document.getElementById("dish-category").value = dish.category || "主食套餐饭";
  document.getElementById("dish-calories").value = dish.calories > 0 ? dish.calories : "";
  document.getElementById("dish-desc").value = dish.description || "";
  document.getElementById("dish-tags").value = Array.isArray(dish.tags) ? dish.tags.join(", ") : "";
  document.getElementById("dish-image-url").value = dish.image_url || "";
  document.getElementById("ai-meta-banner").classList.add("hidden");

  state.draftIngredients = Array.isArray(dish.ingredients)
    ? dish.ingredients.map((i) => ({ name: i.name, amount: i.amount || "" }))
    : [];
  renderDraftIngredients();

  const preview = document.getElementById("dish-preview");
  if (dish.image_url) {
    preview.src = safeImageUrl(dish.image_url);
    preview.classList.remove("hidden");
    document.getElementById("upload-placeholder").classList.add("hidden");
  } else {
    preview.classList.add("hidden");
    document.getElementById("upload-placeholder").classList.remove("hidden");
  }
  openModal("modal-add-dish");
}

/** handleDishFileSelected 处理选图或拖拽图片：开启 AI 自动识别时直调 V7 接口并回填全表单。 */
async function handleDishFileSelected(file) {
  if (!file) return;
  const autoAI = document.getElementById("toggle-auto-ai").checked;
  const uploadZone = document.getElementById("upload-box");
  const scanOverlay = document.getElementById("ai-scan-overlay");
  const preview = document.getElementById("dish-preview");
  const placeholder = document.getElementById("upload-placeholder");
  const banner = document.getElementById("ai-meta-banner");

  // 本地先展示即时预览，提升交互跟手度
  const localObjUrl = URL.createObjectURL(file);
  preview.src = localObjUrl;
  preview.classList.remove("hidden");
  placeholder.classList.add("hidden");

  const formData = new FormData();
  formData.append("file", file);

  try {
    if (autoAI) {
      // 激活 Apple Intelligence 流动光晕扫描动画
      uploadZone.classList.add("scanning");
      scanOverlay.classList.remove("hidden");

      const data = await apiRequest("/api/v1/ai/recognize-dish", { method: "POST", body: formData });

      // 自动回填所有识别字段（Human-in-the-loop：允许用户继续手动微调后再点保存）
      document.getElementById("dish-image-url").value = data.image_url || "";
      document.getElementById("dish-name").value = data.name || "";
      document.getElementById("dish-category").value = data.category || "主食套餐饭";
      document.getElementById("dish-price").value = Number(data.suggested_price || 32).toFixed(2);
      document.getElementById("dish-calories").value = data.calories > 0 ? data.calories : "";
      document.getElementById("dish-desc").value = data.description || "";
      document.getElementById("dish-tags").value = Array.isArray(data.tags) ? data.tags.join(", ") : "";
      document.getElementById("dish-ai-recognized").value = "true";

      state.draftIngredients = Array.isArray(data.ingredients) ? data.ingredients : [];
      renderDraftIngredients();

      // 展示识别元信息（引擎名称、是否命中 SHA-256 缓存、今日剩余配额）
      const cacheBadge = data.from_cache ? "命中图片哈希缓存（0 Token 消耗）" : "新图实时识别";
      banner.textContent = `AI 识别完成 · 引擎：${data.provider} · ${cacheBadge} · 今日剩余额度：${data.quota_remaining} 次`;
      banner.classList.remove("hidden");
      showToast("AI 已自动识别菜名、配料与热量，确认后保存即可");
    } else {
      // 关闭自动 AI 识别时仅走 V6 安全图片上传接口
      showToast("图片上传中...");
      const data = await apiRequest("/api/v1/upload", { method: "POST", body: formData });
      document.getElementById("dish-image-url").value = data.url;
      banner.classList.add("hidden");
      showToast("图片上传成功");
    }
  } catch (err) {
    showToast(err.message);
  } finally {
    uploadZone.classList.remove("scanning");
    scanOverlay.classList.add("hidden");
    URL.revokeObjectURL(localObjUrl);
  }
}

// ============================================================================
// 七、用户认证、点赞与删菜操作
// ============================================================================

function renderUserUI() {
  const topUser = document.getElementById("top-user-text");
  const meNick = document.getElementById("me-nickname");
  const meUser = document.getElementById("me-username");
  const btnLogout = document.getElementById("me-btn-logout");
  const btnAuth = document.getElementById("me-btn-auth");

  if (state.user && state.token) {
    const displayName = state.user.nickname || state.user.username;
    topUser.textContent = displayName;
    meNick.textContent = displayName;
    meUser.textContent = `@${state.user.username} · 已通过 JWT + Redis 双校验登录`;
    btnLogout.classList.remove("hidden");
    btnAuth.textContent = "切换账号";
  } else {
    topUser.textContent = "登录";
    meNick.textContent = "游客小食客";
    meUser.textContent = "登录后解锁 AI 拍照识菜、私房菜管理、点赞与下单";
    btnLogout.classList.add("hidden");
    btnAuth.textContent = "登录 / 注册";
  }
}

function clearLocalAuth() {
  state.token = "";
  state.user = null;
  state.orders = [];
  localStorage.removeItem("kitchen_token");
  localStorage.removeItem("kitchen_user");
  renderUserUI();
  renderOrders();
}

async function logout() {
  try {
    if (state.token) {
      await apiRequest("/api/v1/auth/logout", { method: "POST" });
    }
  } catch (e) { /* 忽略已失效令牌退出报错 */ }
  clearLocalAuth();
  showToast("已安全退出登录，旧 Token 已立即失效");
  await loadDishes();
  await loadRanking();
}

async function toggleLike(dishId) {
  requireLoginThen(async () => {
    try {
      const resp = await apiRequest(`/api/v1/dishes/${dishId}/like`, { method: "POST" });
      const dish = state.dishes.find((d) => d.id === dishId);
      if (dish) {
        dish.liked = resp.liked;
        dish.like_count = resp.like_count;
      }
      renderDishes();
      await loadRanking();
      // 若详情弹窗当前打开，同步刷新其点赞按钮计数
      if (!document.getElementById("modal-dish-detail").classList.contains("hidden")) {
        openDishDetailModal(dishId);
      }
      showToast(resp.liked ? "点赞成功，已计入热门榜" : "已取消点赞");
    } catch (err) {
      showToast(err.message);
    }
  });
}

async function deleteDish(id) {
  if (!confirm("确定删除这道私房菜吗？")) return;
  try {
    await apiRequest(`/api/v1/dishes/${id}`, { method: "DELETE" });
    delete state.cart[id];
    showToast("已删除私房菜");
    await loadDishes();
    await loadRanking();
  } catch (err) {
    showToast(err.message);
  }
}

function pickRandomDish() {
  if (!state.dishes.length) {
    showToast("菜单里还没有菜品哦");
    return null;
  }
  return state.dishes[Math.floor(Math.random() * state.dishes.length)];
}

function openRandomModal() {
  const dish = pickRandomDish();
  if (!dish) return;
  state.randomPick = dish;
  document.getElementById("random-img").src = safeImageUrl(dish.image_url);
  document.getElementById("random-name").textContent = dish.name;
  document.getElementById("random-desc").textContent = dish.description || "";
  document.getElementById("random-price").textContent = `¥${Number(dish.price).toFixed(2)}`;
  openModal("modal-random");
}

// ============================================================================
// 八、全站事件集中绑定与委托（零内联脚本，完美兼容 V6 CSP）
// ============================================================================

function bindEvents() {
  // 1. 全局图片加载失败兜底监听（捕获阶段捕获所有 img error，替代内联 onerror）
  document.addEventListener("error", (e) => {
    const target = e.target;
    if (target && target.tagName === "IMG" && target.dataset.fallback && target.src !== location.origin + target.dataset.fallback) {
      target.src = target.dataset.fallback;
    }
  }, true);

  // 2. 顶部品牌回首页 + 桌面/移动导航切换
  document.getElementById("btn-brand-home").addEventListener("click", () => switchPage("kitchen"));
  document.querySelectorAll(".seg-btn, .tab-item").forEach((btn) => {
    btn.addEventListener("click", () => switchPage(btn.dataset.page));
  });

  // 3. 搜索框防抖与清空按钮
  const searchInput = document.getElementById("search-input");
  const clearBtn = document.getElementById("btn-search-clear");
  let searchTimer = null;
  searchInput.addEventListener("input", () => {
    const val = searchInput.value.trim();
    clearBtn.classList.toggle("hidden", !val);
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      state.keyword = val;
      loadDishes();
    }, 280);
  });
  clearBtn.addEventListener("click", () => {
    searchInput.value = "";
    clearBtn.classList.add("hidden");
    state.keyword = "";
    loadDishes();
  });

  // 4. 分类胶囊事件委托
  document.getElementById("category-bar").addEventListener("click", (e) => {
    const btn = e.target.closest(".cat-pill");
    if (!btn) return;
    state.activeCategory = btn.dataset.cat;
    renderCategoryBar();
    renderDishes();
  });

  // 5. 全局动态按钮统一事件委托（覆盖卡片、详情弹窗、购物车、订单与配料 Chips）
  document.addEventListener("click", (e) => {
    const target = e.target.closest("[data-action]");
    if (!target) return;

    const action = target.dataset.action;
    const id = Number(target.dataset.id);

    if (action === "toggle-like") {
      e.stopPropagation();
      toggleLike(id);
    } else if (action === "open-detail") {
      openDishDetailModal(id);
    } else if (action === "cart-delta") {
      e.stopPropagation();
      updateCart(id, Number(target.dataset.delta));
    } else if (action === "detail-add-cart") {
      updateCart(id, 1);
      closeModal("modal-dish-detail");
      showToast("已加入购物车");
    } else if (action === "edit-dish") {
      e.stopPropagation();
      openEditDishModal(id);
    } else if (action === "delete-dish") {
      e.stopPropagation();
      deleteDish(id);
    } else if (action === "order-status") {
      updateOrderStatus(id, target.dataset.status);
    } else if (action === "remove-ing") {
      const idx = Number(target.dataset.index);
      state.draftIngredients.splice(idx, 1);
      renderDraftIngredients();
    } else if (action === "discover-add-cart") {
      updateCart(id, 1);
      showToast("已加入购物车");
    }
  });

  // 6. 顶栏与个人页快捷入口
  document.getElementById("btn-open-add-dish").addEventListener("click", () => requireLoginThen(openAddDishModal));
  document.getElementById("me-btn-add").addEventListener("click", () => requireLoginThen(openAddDishModal));
  document.getElementById("me-btn-auth").addEventListener("click", () => openModal("modal-auth"));
  document.getElementById("me-btn-logout").addEventListener("click", logout);
  document.getElementById("btn-top-user").addEventListener("click", () => {
    if (state.token) switchPage("me");
    else openModal("modal-auth");
  });

  // 7. 弹窗关闭与遮罩点击关闭
  document.querySelectorAll("[data-close]").forEach((btn) => {
    btn.addEventListener("click", () => closeModal(btn.dataset.close));
  });
  document.querySelectorAll(".modal-mask").forEach((mask) => {
    mask.addEventListener("click", (e) => {
      if (e.target === mask) mask.classList.add("hidden");
    });
  });

  // 8. 登录 / 注册 Tab 切换与提交
  document.querySelectorAll(".auth-tab").forEach((tab) => {
    tab.addEventListener("click", () => {
      state.authMode = tab.dataset.mode;
      document.querySelectorAll(".auth-tab").forEach((t) => t.classList.remove("active"));
      tab.classList.add("active");
      const isReg = state.authMode === "register";
      document.querySelectorAll(".register-only").forEach((el) => el.classList.toggle("hidden", !isReg));
      document.getElementById("auth-submit-btn").textContent = isReg ? "创建账号并登录" : "立即登录";
    });
  });

  document.getElementById("auth-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const username = document.getElementById("auth-username").value.trim();
    const password = document.getElementById("auth-password").value;
    const nickname = document.getElementById("auth-nickname").value.trim();
    const inviteCode = document.getElementById("auth-invite").value.trim();

    try {
      if (state.authMode === "register") {
        await apiRequest("/api/v1/auth/register", {
          method: "POST",
          body: JSON.stringify({ username, password, nickname: nickname || username, invite_code: inviteCode }),
        });
        showToast("注册成功，正在为你登录...");
      }
      const loginData = await apiRequest("/api/v1/auth/login", {
        method: "POST",
        body: JSON.stringify({ username, password }),
      });
      state.token = loginData.token;
      state.user = loginData.user;
      localStorage.setItem("kitchen_token", state.token);
      localStorage.setItem("kitchen_user", JSON.stringify(state.user));
      renderUserUI();
      closeModal("modal-auth");
      document.getElementById("auth-form").reset();
      showToast(`欢迎回来，${state.user.nickname || state.user.username}`);
      await loadDishes();
      await loadOrders();
      await loadRanking();
    } catch (err) {
      showToast(err.message);
    }
  });

  // 9. 图片点击上传与拖拽上传（自动触发 V7 AI 识菜）
  const uploadBox = document.getElementById("upload-box");
  const fileInput = document.getElementById("dish-file");
  uploadBox.addEventListener("click", () => fileInput.click());
  fileInput.addEventListener("change", () => handleDishFileSelected(fileInput.files[0]));
  uploadBox.addEventListener("dragover", (e) => { e.preventDefault(); });
  uploadBox.addEventListener("drop", (e) => {
    e.preventDefault();
    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      handleDishFileSelected(e.dataTransfer.files[0]);
    }
  });

  // 10. 手动向配料 Chips 编辑器添加新配料
  document.getElementById("btn-add-ingredient").addEventListener("click", () => {
    const nameEl = document.getElementById("ing-name-input");
    const amtEl = document.getElementById("ing-amount-input");
    const name = nameEl.value.trim();
    if (!name) {
      showToast("请先填写食材名称");
      return;
    }
    state.draftIngredients.push({ name, amount: amtEl.value.trim() });
    nameEl.value = "";
    amtEl.value = "";
    renderDraftIngredients();
  });

  // 11. 提交保存 / 编辑私房菜（含 V7 配料、标签、热量与简介）
  document.getElementById("add-dish-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const editId = document.getElementById("dish-edit-id").value;
    const name = document.getElementById("dish-name").value.trim();
    const price = parseFloat(document.getElementById("dish-price").value);
    const category = document.getElementById("dish-category").value;
    const calories = parseInt(document.getElementById("dish-calories").value || "0", 10) || 0;
    const description = document.getElementById("dish-desc").value.trim();
    const imageUrl = document.getElementById("dish-image-url").value.trim() || FALLBACK_IMG;
    const aiRecognized = document.getElementById("dish-ai-recognized").value === "true";
    const tags = document.getElementById("dish-tags").value
      .split(/[,，、]/)
      .map((t) => t.trim())
      .filter(Boolean);

    const payload = {
      name,
      price,
      category,
      image_url: imageUrl,
      description,
      calories,
      ingredients: state.draftIngredients,
      tags,
      ai_recognized: aiRecognized,
    };

    try {
      if (editId) {
        await apiRequest(`/api/v1/dishes/${editId}`, { method: "PUT", body: JSON.stringify(payload) });
        showToast("菜品修改已保存");
      } else {
        await apiRequest("/api/v1/dishes", { method: "POST", body: JSON.stringify(payload) });
        showToast("私房菜与配料已保存到菜单");
      }
      closeModal("modal-add-dish");
      state.activeCategory = "全部";
      await loadDishes();
      await loadRanking();
    } catch (err) {
      showToast(err.message);
    }
  });

  // 12. 购物车与下单
  document.getElementById("btn-open-cart").addEventListener("click", () => { renderCartDrawer(); openModal("modal-cart"); });
  document.getElementById("btn-clear-cart").addEventListener("click", () => {
    state.cart = {};
    renderDishes();
    renderCartBar();
    renderCartDrawer();
    closeModal("modal-cart");
  });

  document.getElementById("btn-checkout").addEventListener("click", () => {
    const entries = Object.entries(state.cart)
      .map(([id, qty]) => ({ dish: state.dishes.find((d) => d.id === Number(id)), qty }))
      .filter((it) => it.dish);
    if (!entries.length) return;
    requireLoginThen(async () => {
      try {
        await apiRequest("/api/v1/orders", {
          method: "POST",
          body: JSON.stringify({ items: entries.map((it) => ({ dish_id: it.dish.id, quantity: it.qty })) }),
        });
        state.cart = {};
        renderDishes();
        renderCartBar();
        closeModal("modal-cart");
        await loadOrders();
        showToast("下单成功，已通过 MySQL 事务落库");
      } catch (err) {
        showToast(`下单失败：${err.message}`);
      }
    });
  });

  // 13. 发现页：V7 冰箱食材配菜 + 快捷食材 Chips + 热榜刷新 + 随机挑菜
  document.getElementById("btn-fridge-match").addEventListener("click", matchByFridgeIngredients);
  document.getElementById("fridge-input").addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      matchByFridgeIngredients();
    }
  });
  document.getElementById("quick-ingredient-chips").addEventListener("click", (e) => {
    const btn = e.target.closest(".chip-btn");
    if (!btn) return;
    const input = document.getElementById("fridge-input");
    const cur = input.value.trim();
    const ing = btn.dataset.ing;
    if (!cur.includes(ing)) {
      input.value = cur ? `${cur}, ${ing}` : ing;
    }
    matchByFridgeIngredients();
  });

  document.getElementById("btn-refresh-rank").addEventListener("click", loadRanking);
  document.getElementById("btn-random-dish").addEventListener("click", openRandomModal);
  document.getElementById("btn-random-again").addEventListener("click", openRandomModal);
  document.getElementById("btn-random-add").addEventListener("click", () => {
    if (state.randomPick) {
      updateCart(state.randomPick.id, 1);
      closeModal("modal-random");
      showToast(`已将「${state.randomPick.name}」加入购物车`);
    }
  });

  document.getElementById("btn-discover-roll").addEventListener("click", () => {
    const dish = pickRandomDish();
    if (!dish) return;
    document.getElementById("discover-result").innerHTML = `
      <img src="${escapeHtml(safeImageUrl(dish.image_url))}" alt="${escapeHtml(dish.name)}" data-fallback="${FALLBACK_IMG}" />
      <h3>${escapeHtml(dish.name)}</h3>
      <p class="card-sub" style="margin:6px 0 10px;">${escapeHtml(dish.description || "")}</p>
      <div class="dish-price" style="margin-bottom:14px;">${Number(dish.price).toFixed(2)}</div>
      <button type="button" class="primary-pill-btn" data-action="discover-add-cart" data-id="${dish.id}">加入购物车</button>`;
  });
}

// 启动应用
init();
