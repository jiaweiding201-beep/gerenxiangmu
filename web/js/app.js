// ==================== 配置与全局状态 ====================
const CATEGORIES = [
  { key: "主食 & 粗粮", sub: "Complètes" },
  { key: "小食", sub: "Tapas" },
  { key: "水果 & 酸奶", sub: "Yaourt" },
  { key: "鲜蔬", sub: "Légumes frais" },
  { key: "主食套餐饭", sub: "Menu riz" },
];

const state = {
  token: localStorage.getItem("kitchen_token") || "",
  user: JSON.parse(localStorage.getItem("kitchen_user") || "null"),
  dishes: [],
  activeCategory: "主食套餐饭",
  keyword: "",
  cart: {}, // { dishId: count }
  orders: JSON.parse(localStorage.getItem("kitchen_orders") || "[]"),
  authMode: "login",
  randomPick: null,
};

// ==================== 通用请求封装 ====================
async function apiRequest(path, options = {}) {
  const headers = options.headers || {};
  if (state.token) {
    headers["Authorization"] = `Bearer ${state.token}`;
  }
  if (!(options.body instanceof FormData) && options.body && !headers["Content-Type"]) {
    headers["Content-Type"] = "application/json";
  }

  const res = await fetch(path, { ...options, headers });
  const json = await res.json();

  if (json.code === 401) {
    logout(false);
    showToast("登录已过期，请重新登录");
    openModal("modal-auth");
    throw new Error(json.msg || "请先登录");
  }
  if (json.code !== 0) {
    throw new Error(json.msg || "请求失败");
  }
  return json.data;
}

function showToast(msg) {
  const el = document.getElementById("toast");
  el.textContent = msg;
  el.classList.remove("hidden");
  clearTimeout(showToast._timer);
  showToast._timer = setTimeout(() => el.classList.add("hidden"), 2200);
}

function openModal(id) {
  document.getElementById(id).classList.remove("hidden");
}

function closeModal(id) {
  document.getElementById(id).classList.add("hidden");
}

// ==================== 初始化与数据拉取 ====================
async function init() {
  bindEvents();
  renderUserUI();
  renderOrders();
  await checkHealth();
  await loadDishes();
}

async function checkHealth() {
  const pill = document.getElementById("health-status");
  try {
    const data = await apiRequest("/api/v1/health");
    pill.textContent = `MySQL:${data.mysql} · Redis:${data.redis}`;
    pill.className = "status-pill ok";
  } catch (e) {
    pill.textContent = "未连接后端";
    pill.className = "status-pill err";
  }
}

async function loadDishes() {
  try {
    const query = state.keyword ? `?keyword=${encodeURIComponent(state.keyword)}` : "";
    const list = await apiRequest(`/api/v1/dishes${query}`);
    state.dishes = list || [];
    document.getElementById("me-dish-count").textContent = `${state.dishes.length} 道`;
    renderSidebar();
    renderDishes();
    renderCartBar();
  } catch (err) {
    document.getElementById("dish-list-container").innerHTML = `
      <div class="empty-state">
        <p style="font-size:15px;font-weight:600;color:#333;margin-bottom:8px;">还没有连上 Go 后端哦</p>
        <p>请先按教程启动 Go 后端，再访问 <code>http://localhost:8080</code></p>
      </div>
    `;
  }
}

// ==================== 渲染逻辑 ====================
function renderUserUI() {
  const topUser = document.getElementById("top-user-text");
  const meNick = document.getElementById("me-nickname");
  const meUser = document.getElementById("me-username");
  const btnLogout = document.getElementById("me-btn-logout");

  if (state.user && state.token) {
    const displayName = state.user.nickname || state.user.username;
    topUser.textContent = `Hi, ${displayName}`;
    meNick.textContent = displayName;
    meUser.textContent = `账号：@${state.user.username}（已登录）`;
    btnLogout.classList.remove("hidden");
  } else {
    topUser.textContent = "未登录 · 点此登录";
    meNick.textContent = "游客小食客";
    meUser.textContent = "登录后可以添加和管理自己的私房菜";
    btnLogout.classList.add("hidden");
  }
}

function renderSidebar() {
  const sidebar = document.getElementById("category-sidebar");
  sidebar.innerHTML = CATEGORIES.map((c) => {
    const active = c.key === state.activeCategory ? "active" : "";
    return `
      <div class="cat-item ${active}" data-cat="${c.key}">
        <div>${c.key}</div>
        <small>${c.sub}</small>
      </div>
    `;
  }).join("");

  sidebar.querySelectorAll(".cat-item").forEach((el) => {
    el.addEventListener("click", () => {
      state.activeCategory = el.dataset.cat;
      renderSidebar();
      const target = document.getElementById(`sec-${state.activeCategory}`);
      if (target) {
        target.scrollIntoView({ behavior: "smooth", block: "start" });
      }
    });
  });
}

function renderDishes() {
  const container = document.getElementById("dish-list-container");
  if (!state.dishes.length) {
    container.innerHTML = `<div class="empty-state">没有找到相关菜品，点左上角「＋ 添加私房菜」试试吧～</div>`;
    return;
  }

  let html = "";
  CATEGORIES.forEach((cat) => {
    const items = state.dishes.filter((d) => d.category === cat.key);
    if (!items.length) return;
    html += `
      <section id="sec-${cat.key}">
        <div class="category-section-title">${cat.key} <small>${cat.sub}</small></div>
        ${items.map(renderDishCard).join("")}
      </section>
    `;
  });

  // 兜底：显示不属于预置 5 个分类的菜品
  const knownKeys = new Set(CATEGORIES.map((c) => c.key));
  const others = state.dishes.filter((d) => !knownKeys.has(d.category));
  if (others.length) {
    html += `
      <section>
        <div class="category-section-title">其他私房菜</div>
        ${others.map(renderDishCard).join("")}
      </section>
    `;
  }

  container.innerHTML = html;

  // 绑定加减 & 删除事件
  container.querySelectorAll(".step-btn.plus").forEach((btn) => {
    btn.addEventListener("click", () => updateCart(Number(btn.dataset.id), 1));
  });
  container.querySelectorAll(".step-btn.minus").forEach((btn) => {
    btn.addEventListener("click", () => updateCart(Number(btn.dataset.id), -1));
  });
  container.querySelectorAll(".delete-dish-btn").forEach((btn) => {
    btn.addEventListener("click", () => deleteDish(Number(btn.dataset.id)));
  });
}

function renderDishCard(dish) {
  const count = state.cart[dish.id] || 0;
  const imgSrc = dish.image_url || "/assets/dish_beef_rice.jpg";
  const badgeHtml = dish.is_default
    ? `<span class="dish-badge">招牌默认</span>`
    : `<span class="dish-badge mine">我的私房菜</span>
       <button class="delete-dish-btn" data-id="${dish.id}" title="删除此菜品">删除</button>`;

  return `
    <div class="dish-card">
      <img class="dish-img" src="${imgSrc}" alt="${escapeHtml(dish.name)}" onerror="this.src='/assets/dish_beef_rice.jpg'" />
      <div class="dish-content">
        <div>
          <div class="dish-top">
            <div class="dish-name">${escapeHtml(dish.name)}</div>
          </div>
          <div class="dish-tags">${badgeHtml}</div>
        </div>
        <div class="dish-bottom">
          <div class="dish-price">${Number(dish.price).toFixed(2)}</div>
          <div class="stepper">
            ${
              count > 0
                ? `<button class="step-btn minus" data-id="${dish.id}">−</button>
                   <span class="step-count">${count}</span>`
                : ""
            }
            <button class="step-btn plus" data-id="${dish.id}">＋</button>
          </div>
        </div>
      </div>
    </div>
  `;
}

function updateCart(dishId, delta) {
  const next = (state.cart[dishId] || 0) + delta;
  if (next <= 0) {
    delete state.cart[dishId];
  } else {
    state.cart[dishId] = next;
  }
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
    badge.textContent = totalCount;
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
    listEl.innerHTML = `<div class="empty-state">购物车空空如也～</div>`;
    return;
  }

  listEl.innerHTML = entries
    .map(
      ({ dish, qty }) => `
      <div class="cart-row">
        <div>
          <div class="cart-row-name">${escapeHtml(dish.name)}</div>
          <div class="cart-row-price">¥${(dish.price * qty).toFixed(2)}</div>
        </div>
        <div class="stepper">
          <button class="step-btn minus" onclick="updateCart(${dish.id}, -1)">−</button>
          <span class="step-count">${qty}</span>
          <button class="step-btn plus" onclick="updateCart(${dish.id}, 1)">＋</button>
        </div>
      </div>
    `
    )
    .join("");
}

function renderOrders() {
  const container = document.getElementById("orders-container");
  if (!state.orders.length) {
    container.innerHTML = `<div class="empty-state">还没有下单记录，去厨房挑几道菜吧～</div>`;
    return;
  }
  container.innerHTML = state.orders
    .map(
      (order) => `
      <div class="order-card">
        <div class="order-head">
          <span>单号 #${order.id}</span>
          <span>${order.time}</span>
        </div>
        ${order.items
          .map(
            (it) => `
            <div class="order-item-line">
              <span>${escapeHtml(it.name)} × ${it.qty}</span>
              <span>¥${(it.price * it.qty).toFixed(2)}</span>
            </div>
          `
          )
          .join("")}
        <div class="order-foot">合计 ¥${order.total.toFixed(2)}</div>
      </div>
    `
    )
    .join("");
}

// ==================== 业务交互 ====================
function logout(showMsg = true) {
  state.token = "";
  state.user = null;
  localStorage.removeItem("kitchen_token");
  localStorage.removeItem("kitchen_user");
  renderUserUI();
  if (showMsg) {
    showToast("已退出登录");
    loadDishes();
  }
}

async function deleteDish(id) {
  if (!confirm("确定删除这道私房菜吗？")) return;
  try {
    await apiRequest(`/api/v1/dishes/${id}`, { method: "DELETE" });
    delete state.cart[id];
    showToast("删除成功");
    await loadDishes();
  } catch (err) {
    showToast(err.message);
  }
}

function pickRandomDish() {
  if (!state.dishes.length) {
    showToast("菜单里还没有菜品哦");
    return null;
  }
  const idx = Math.floor(Math.random() * state.dishes.length);
  return state.dishes[idx];
}

function openRandomModal() {
  const dish = pickRandomDish();
  if (!dish) return;
  state.randomPick = dish;
  document.getElementById("random-img").src = dish.image_url || "/assets/dish_beef_rice.jpg";
  document.getElementById("random-name").textContent = dish.name;
  document.getElementById("random-price").textContent = `¥${Number(dish.price).toFixed(2)}`;
  openModal("modal-random");
}

function requireLoginThen(callback) {
  if (!state.token) {
    showToast("请先登录账号");
    openModal("modal-auth");
    return;
  }
  callback();
}

function escapeHtml(str) {
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

// ==================== 事件绑定 ====================
function bindEvents() {
  // 底部 Tab 切换
  document.querySelectorAll(".nav-item").forEach((btn) => {
    btn.addEventListener("click", () => {
      document.querySelectorAll(".nav-item").forEach((b) => b.classList.remove("active"));
      document.querySelectorAll(".page").forEach((p) => p.classList.remove("active"));
      btn.classList.add("active");
      document.getElementById(`page-${btn.dataset.page}`).classList.add("active");
      if (btn.dataset.page === "me") checkHealth();
    });
  });

  // 搜索展开 & 过滤
  const searchWrap = document.getElementById("search-wrap");
  const searchInput = document.getElementById("search-input");
  document.getElementById("btn-search-toggle").addEventListener("click", () => {
    searchWrap.classList.toggle("open");
    if (searchWrap.classList.contains("open")) searchInput.focus();
  });

  let searchTimer = null;
  searchInput.addEventListener("input", () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      state.keyword = searchInput.value.trim();
      loadDishes();
    }, 300);
  });

  // 顶部按钮
  document.getElementById("btn-open-add-dish").addEventListener("click", () => {
    requireLoginThen(() => openModal("modal-add-dish"));
  });

  document.getElementById("btn-top-user").addEventListener("click", () => {
    if (state.token) {
      document.querySelector('.nav-item[data-page="me"]').click();
    } else {
      openModal("modal-auth");
    }
  });

  // 我的页面按钮
  document.getElementById("me-btn-auth").addEventListener("click", () => openModal("modal-auth"));
  document.getElementById("me-btn-add").addEventListener("click", () => {
    requireLoginThen(() => openModal("modal-add-dish"));
  });
  document.getElementById("me-btn-logout").addEventListener("click", () => logout(true));

  // 关闭弹窗按钮与遮罩点击
  document.querySelectorAll("[data-close]").forEach((btn) => {
    btn.addEventListener("click", () => closeModal(btn.dataset.close));
  });
  document.querySelectorAll(".modal-mask").forEach((mask) => {
    mask.addEventListener("click", (e) => {
      if (e.target === mask) mask.classList.add("hidden");
    });
  });

  // 登录 / 注册 Tab 切换
  document.querySelectorAll(".auth-tab").forEach((tab) => {
    tab.addEventListener("click", () => {
      state.authMode = tab.dataset.mode;
      document.querySelectorAll(".auth-tab").forEach((t) => t.classList.remove("active"));
      tab.classList.add("active");
      const isReg = state.authMode === "register";
      document.querySelectorAll(".register-only").forEach((el) => {
        el.classList.toggle("hidden", !isReg);
      });
      document.getElementById("auth-submit-btn").textContent = isReg ? "注册账号" : "立即登录";
    });
  });

  // 提交登录 / 注册表单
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
          body: JSON.stringify({
            username,
            password,
            nickname: nickname || username,
            invite_code: inviteCode,
          }),
        });
        showToast("注册成功！正在自动登录...");
      }

      // 登录获取 JWT Token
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
      showToast(`欢迎回来，${state.user.nickname || state.user.username}！`);
      await loadDishes();
    } catch (err) {
      showToast(err.message);
    }
  });

  // 图片上传交互
  const fileInput = document.getElementById("dish-file");
  document.getElementById("upload-box").addEventListener("click", () => fileInput.click());

  fileInput.addEventListener("change", async () => {
    const file = fileInput.files[0];
    if (!file) return;
    const formData = new FormData();
    formData.append("file", file);

    try {
      showToast("图片上传中...");
      const data = await apiRequest("/api/v1/upload", {
        method: "POST",
        body: formData,
      });
      document.getElementById("dish-image-url").value = data.url;
      const preview = document.getElementById("dish-preview");
      preview.src = data.url;
      preview.classList.remove("hidden");
      document.getElementById("upload-placeholder").classList.add("hidden");
      showToast("图片上传成功！");
    } catch (err) {
      showToast(`上传失败：${err.message}`);
    }
  });

  // 提交添加菜品表单
  document.getElementById("add-dish-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const name = document.getElementById("dish-name").value.trim();
    const price = parseFloat(document.getElementById("dish-price").value);
    const category = document.getElementById("dish-category").value;
    const imageUrl = document.getElementById("dish-image-url").value.trim() || "/assets/dish_beef_rice.jpg";

    try {
      await apiRequest("/api/v1/dishes", {
        method: "POST",
        body: JSON.stringify({
          name,
          price,
          category,
          image_url: imageUrl,
        }),
      });
      closeModal("modal-add-dish");
      document.getElementById("add-dish-form").reset();
      document.getElementById("dish-preview").classList.add("hidden");
      document.getElementById("upload-placeholder").classList.remove("hidden");
      state.activeCategory = category;
      showToast("菜品添加成功！");
      await loadDishes();
    } catch (err) {
      showToast(err.message);
    }
  });

  // 购物车抽屉 & 下单
  document.getElementById("btn-open-cart").addEventListener("click", () => {
    renderCartDrawer();
    openModal("modal-cart");
  });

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

    const total = entries.reduce((sum, it) => sum + it.dish.price * it.qty, 0);
    const order = {
      id: Date.now().toString().slice(-6),
      time: new Date().toLocaleString("zh-CN", { hour12: false }),
      items: entries.map((it) => ({ name: it.dish.name, price: it.dish.price, qty: it.qty })),
      total,
    };

    state.orders.unshift(order);
    localStorage.setItem("kitchen_orders", JSON.stringify(state.orders));
    state.cart = {};
    renderDishes();
    renderCartBar();
    renderOrders();
    showToast("🎉 下单成功！已加入今日订单");
  });

  // 随机点餐
  document.getElementById("btn-random-dish").addEventListener("click", openRandomModal);
  document.getElementById("btn-random-again").addEventListener("click", openRandomModal);
  document.getElementById("btn-random-add").addEventListener("click", () => {
    if (state.randomPick) {
      updateCart(state.randomPick.id, 1);
      closeModal("modal-random");
      showToast(`已将「${state.randomPick.name}」加入购物车`);
    }
  });

  // 发现页转盘
  document.getElementById("btn-discover-roll").addEventListener("click", () => {
    const dish = pickRandomDish();
    if (!dish) return;
    document.getElementById("discover-result").innerHTML = `
      <img src="${dish.image_url || "/assets/dish_beef_rice.jpg"}" alt="${escapeHtml(dish.name)}" />
      <h3>${escapeHtml(dish.name)}</h3>
      <p style="color:#e86c3a;font-weight:700;margin:6px 0 12px;">¥${Number(dish.price).toFixed(2)}</p>
      <button class="secondary-btn" onclick="updateCart(${dish.id}, 1); showToast('已加入购物车！');">＋ 加入购物车</button>
    `;
  });
}

window.updateCart = updateCart;
window.showToast = showToast;

init();
