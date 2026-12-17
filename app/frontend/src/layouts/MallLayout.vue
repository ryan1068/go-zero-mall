<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BrandLogo from '@/components/BrandLogo.vue'
import { listCart } from '@/api/cart'
import { useUserStore } from '@/stores/user'
import { adminUrl, openInNewTab } from '@/utils/portal'

const router = useRouter()
const route = useRoute()
const store = useUserStore()
const keyword = ref('')
const mobileSearchRef = ref<{ focus: () => void } | null>(null)
const cartCount = ref(0)

const isHome = computed(() => route.path === '/mall')
const isDiscover = computed(
  () => route.path.startsWith('/mall/products') || route.path.startsWith('/mall/product/'),
)
const isCart = computed(() => route.path === '/mall/cart')
const isOrders = computed(() => route.path.startsWith('/mall/order'))
const isMine = computed(() => route.path.startsWith('/mall/address'))
const avatarText = computed(() => (store.username || '拾').slice(0, 1).toUpperCase())

function search() {
  router.push({ path: '/mall/products', query: { keyword: keyword.value.trim() || undefined } })
}

function focusSearch() {
  mobileSearchRef.value?.focus()
}

async function loadCartCount() {
  if (!store.isLoggedIn) {
    cartCount.value = 0
    return
  }
  try {
    const data = await listCart()
    cartCount.value = (data.list ?? []).reduce((sum, item) => sum + item.quantity, 0)
  } catch {
    // 角标加载失败不影响页面展示；401 由请求拦截器统一处理。
    cartCount.value = 0
  }
}

function handleLogout() {
  store.logout()
  cartCount.value = 0
  router.push('/login')
}

onMounted(loadCartCount)
watch(() => route.fullPath, loadCartCount)
watch(() => store.isLoggedIn, loadCartCount)
</script>

<template>
  <div class="mall-shell">
    <div class="ann-bar">
      <span><i />满 99 包邮</span>
      <span><i />48 小时内发货</span>
      <span><i />7 天无理由退换</span>
      <span><i />拾光严选 · 品质可溯</span>
    </div>

    <header class="mall-header">
      <div class="brand-container header-inner">
        <div class="brand" @click="router.push('/mall')">
          <BrandLogo subtitle="SHIGUANG SELECT" />
        </div>

        <nav class="desktop-nav">
          <RouterLink to="/mall" exact-active-class="is-active">首页</RouterLink>
          <RouterLink
            to="/mall/products"
            :class="{ 'is-active': route.path === '/mall/products' && route.query.sort !== 'sales' }"
          >
            全部商品
          </RouterLink>
          <RouterLink
            to="/mall/products?sort=sales"
            :class="{ 'is-active': route.path === '/mall/products' && route.query.sort === 'sales' }"
          >
            限时好物
          </RouterLink>
          <RouterLink to="/mall/orders" active-class="is-active">我的订单</RouterLink>
          <RouterLink to="/mall/addresses" active-class="is-active">收货地址</RouterLink>
        </nav>

        <div class="h-actions">
          <div class="desktop-search">
            <el-input
              v-model="keyword"
              class="desktop-search-input"
              placeholder="搜一搜好物…"
              clearable
              @keyup.enter="search"
            />
            <button class="search-go" type="button" @click="search">搜索</button>
          </div>

          <button class="icon-btn search-trigger" type="button" aria-label="搜索" @click="focusSearch">
            <svg viewBox="0 0 24 24">
              <circle cx="11" cy="11" r="6.2" />
              <path d="M15.6 15.6 20 20" />
            </svg>
          </button>
          <button class="icon-btn" type="button" aria-label="购物车" @click="router.push('/mall/cart')">
            <svg viewBox="0 0 24 24">
              <path d="M5 8h14l-1.2 11.2a1.6 1.6 0 0 1-1.6 1.4H7.8a1.6 1.6 0 0 1-1.6-1.4L5 8Z" />
              <path d="M8.6 8a3.4 3.4 0 0 1 6.8 0" />
            </svg>
            <span v-if="cartCount > 0" class="badge">{{ cartCount > 99 ? '99+' : cartCount }}</span>
          </button>
          <RouterLink :to="store.isLoggedIn ? '/mall/addresses' : '/login'" class="avatar" aria-label="我的账号">
            {{ avatarText }}
          </RouterLink>
        </div>
      </div>
    </header>

    <div class="brand-container search-row">
      <div class="search-pill">
        <svg viewBox="0 0 24 24">
          <circle cx="11" cy="11" r="6.2" />
          <path d="M15.6 15.6 20 20" />
        </svg>
        <el-input
          ref="mobileSearchRef"
          v-model="keyword"
          class="search-input"
          placeholder="搜一搜，今天想找点什么？"
          clearable
          @keyup.enter="search"
        />
        <button class="search-go" type="button" @click="search">搜索</button>
      </div>
    </div>

    <main class="mall-main">
      <RouterView />
    </main>

    <footer class="mall-footer">
      <div class="brand-container footer-inner">
        <div class="footer-left">
          <b>拾光严选</b> · SHIGUANG SELECT<br />
          把好物收进时光里 · 慢慢挑，认真选
        </div>
        <div class="footer-links">
          <RouterLink to="/mall/orders">我的订单</RouterLink>
          <RouterLink to="/mall/addresses">收货地址</RouterLink>
          <template v-if="store.isLoggedIn">
            <a v-if="store.isAdmin" href="javascript:;" @click="openInNewTab(adminUrl('/dashboard'))">管理后台</a>
            <a href="javascript:;" @click="handleLogout">退出登录</a>
          </template>
          <template v-else>
            <RouterLink to="/login">登录</RouterLink>
            <RouterLink to="/register">免费注册</RouterLink>
          </template>
        </div>
      </div>
    </footer>

    <nav class="bottom-nav" aria-label="底部导航">
      <RouterLink to="/mall" class="nav-item" :class="{ on: isHome }">
        <svg viewBox="0 0 24 24">
          <path d="M4 10.5 12 4l8 6.5V20H4v-9.5Z" />
          <path d="M9.7 20v-5.4h4.6V20" />
        </svg>
        <span>首页</span>
      </RouterLink>
      <RouterLink to="/mall/products" class="nav-item" :class="{ on: isDiscover }">
        <svg viewBox="0 0 24 24">
          <rect x="4" y="4" width="6.5" height="6.5" rx="1.6" />
          <rect x="13.5" y="4" width="6.5" height="6.5" rx="1.6" />
          <rect x="4" y="13.5" width="6.5" height="6.5" rx="1.6" />
          <rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.6" />
        </svg>
        <span>逛逛</span>
      </RouterLink>
      <RouterLink to="/mall/cart" class="cart-btn" :class="{ on: isCart }" aria-label="购物车">
        <svg viewBox="0 0 24 24">
          <path d="M5 8h14l-1.2 11.2a1.6 1.6 0 0 1-1.6 1.4H7.8a1.6 1.6 0 0 1-1.6-1.4L5 8Z" />
          <path d="M8.6 8a3.4 3.4 0 0 1 6.8 0" />
        </svg>
      </RouterLink>
      <RouterLink to="/mall/orders" class="nav-item" :class="{ on: isOrders }">
        <svg viewBox="0 0 24 24">
          <path d="M6 4h12v16l-6-3.4L6 20V4Z" />
        </svg>
        <span>订单</span>
      </RouterLink>
      <RouterLink to="/mall/addresses" class="nav-item" :class="{ on: isMine }">
        <svg viewBox="0 0 24 24">
          <circle cx="12" cy="8.4" r="3.6" />
          <path d="M4.8 20c.8-3.5 3.6-5.6 7.2-5.6s6.4 2.1 7.2 5.6" />
        </svg>
        <span>我的</span>
      </RouterLink>
    </nav>
  </div>
</template>

<style scoped>
.mall-shell {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.ann-bar {
  display: none;
}

.mall-header {
  position: sticky;
  top: 0;
  z-index: 30;
  background: rgba(246, 241, 230, 0.86);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
}

.header-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding-top: 26px;
  padding-bottom: 18px;
}

.brand {
  cursor: pointer;
  flex-shrink: 0;
}

.desktop-nav {
  display: none;
  align-items: center;
  gap: 6px;
}

.desktop-nav a {
  color: var(--ink2);
  font-size: 14px;
  font-weight: 500;
  padding: 10px 16px;
  border-radius: 12px;
  white-space: nowrap;
  transition: color 0.18s ease, background 0.18s ease;
}

.desktop-nav a:hover {
  color: var(--ink);
}

.desktop-nav a.is-active {
  color: var(--ink);
  font-weight: 700;
  background: rgba(27, 26, 23, 0.06);
}

.h-actions {
  display: flex;
  align-items: center;
  gap: 9px;
  flex-shrink: 0;
}

.desktop-search {
  display: none;
  align-items: center;
  gap: 8px;
  width: 240px;
  height: 42px;
  padding: 0 6px 0 16px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 22px;
  transition: border-color 0.18s ease, box-shadow 0.18s ease;
}

.desktop-search:focus-within {
  border-color: var(--line2);
  box-shadow: 0 0 0 4px var(--brand-wash);
}

.desktop-search-input {
  flex: 1;
  min-width: 0;
}

.desktop-search-input :deep(.el-input__wrapper) {
  background: transparent;
  box-shadow: none !important;
  padding: 0;
}

.desktop-search-input :deep(.el-input__inner) {
  font-size: 12.5px;
  color: var(--ink);
}

.desktop-search-input :deep(.el-input__inner::placeholder) {
  color: var(--muted);
}

.icon-btn {
  position: relative;
  width: 38px;
  height: 38px;
  border-radius: 50%;
  background: var(--card);
  border: 1px solid var(--line);
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: border-color 0.18s ease, transform 0.18s ease;
}

.icon-btn:hover {
  border-color: var(--line2);
  transform: translateY(-1px);
}

.icon-btn svg {
  width: 18px;
  height: 18px;
  stroke: var(--ink);
  stroke-width: 1.8;
  fill: none;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.badge {
  position: absolute;
  top: -2px;
  right: -2px;
  min-width: 17px;
  height: 17px;
  border-radius: 9px;
  background: var(--accent);
  color: #fff;
  font-size: 10px;
  font-weight: 700;
  display: grid;
  place-items: center;
  border: 2px solid var(--bg);
  padding: 0 4px;
  box-sizing: content-box;
  line-height: 1;
}

.avatar {
  display: none;
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: linear-gradient(135deg, #f0a58c, #d95d39);
  place-items: center;
  color: #fff;
  font-size: 13px;
  font-weight: 700;
}

.search-row {
  margin-bottom: 16px;
}

.search-pill {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 46px;
  padding: 0 8px 0 16px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 18px;
  box-shadow: 0 2px 0 rgba(27, 26, 23, 0.03);
  transition: border-color 0.18s ease, box-shadow 0.18s ease;
}

.search-pill:focus-within {
  border-color: var(--line2);
  box-shadow: 0 0 0 4px var(--brand-wash);
}

.search-pill > svg {
  width: 17px;
  height: 17px;
  flex-shrink: 0;
  stroke: var(--ink2);
  stroke-width: 1.8;
  fill: none;
  stroke-linecap: round;
}

.search-input {
  flex: 1;
  min-width: 0;
}

.search-input :deep(.el-input__wrapper) {
  background: transparent;
  box-shadow: none !important;
  padding: 0;
}

.search-input :deep(.el-input__inner) {
  font-size: 13px;
  color: var(--ink);
  letter-spacing: 0.2px;
}

.search-input :deep(.el-input__inner::placeholder) {
  color: var(--muted);
}

.search-go {
  flex-shrink: 0;
  height: 32px;
  padding: 0 13px;
  border: none;
  border-radius: 12px;
  background: var(--ink);
  color: var(--cream);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 1px;
  cursor: pointer;
  display: grid;
  place-items: center;
  transition: background 0.18s ease;
}

.search-go:hover {
  background: #2e2b26;
}

.mall-main {
  flex: 1;
  width: 100%;
  max-width: 1240px;
  margin: 0 auto;
  padding: 0 20px 116px;
}

.mall-footer {
  display: none;
}

/* 底部黑色悬浮胶囊导航（移动端） */
.bottom-nav {
  position: fixed;
  left: 50%;
  bottom: calc(18px + env(safe-area-inset-bottom));
  transform: translateX(-50%);
  width: min(430px, calc(100% - 40px));
  height: 68px;
  border-radius: 26px;
  background: rgba(27, 26, 23, 0.92);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  display: flex;
  align-items: center;
  justify-content: space-around;
  box-shadow: 0 18px 32px rgba(27, 26, 23, 0.28);
  z-index: 50;
  padding: 0 6px;
}

.nav-item {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  font-size: 9.5px;
  color: rgba(255, 246, 233, 0.55);
  letter-spacing: 0.5px;
  padding: 6px 10px;
}

.nav-item svg {
  width: 21px;
  height: 21px;
  stroke: rgba(255, 246, 233, 0.62);
  stroke-width: 1.7;
  fill: none;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.nav-item.on {
  color: var(--cream);
}

.nav-item.on svg {
  stroke: var(--cream);
}

.nav-item.on::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 50%;
  width: 4px;
  height: 4px;
  margin-left: -2px;
  border-radius: 50%;
  background: var(--accent);
}

.cart-btn {
  width: 46px;
  height: 46px;
  border-radius: 50%;
  background: var(--accent);
  display: grid;
  place-items: center;
  margin-top: -28px;
  box-shadow: 0 8px 16px rgba(228, 87, 46, 0.4);
  flex-shrink: 0;
}

.cart-btn svg {
  width: 21px;
  height: 21px;
  stroke: #fff;
  stroke-width: 1.7;
  fill: none;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.cart-btn.on {
  box-shadow: 0 0 0 3px rgba(255, 246, 233, 0.32), 0 8px 16px rgba(228, 87, 46, 0.4);
}

@media (min-width: 1024px) {
  .ann-bar {
    height: 38px;
    background: var(--ink);
    color: var(--cream);
    font-size: 12px;
    letter-spacing: 0.6px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 26px;
  }

  .ann-bar span {
    opacity: 0.82;
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  .ann-bar i {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--accent);
    display: inline-block;
  }

  .header-inner {
    padding-top: 26px;
    padding-bottom: 22px;
  }

  .brand :deep(.seal) {
    width: 46px;
    height: 46px;
    border-radius: 15px;
    font-size: 19px;
  }

  .brand :deep(.seal i) {
    width: 8px;
    height: 8px;
    right: -3px;
    top: -3px;
  }

  .brand :deep(.brand-copy strong) {
    font-size: 22px;
  }

  .brand :deep(.brand-copy small) {
    font-size: 9px;
    letter-spacing: 2.4px;
  }

  .desktop-nav {
    display: flex;
  }

  .h-actions {
    gap: 12px;
  }

  .desktop-search {
    display: flex;
  }

  .desktop-search .search-go {
    height: 30px;
    padding: 0 12px;
    border-radius: 16px;
    font-size: 11.5px;
  }

  .search-trigger {
    display: none;
  }

  .icon-btn {
    width: 42px;
    height: 42px;
  }

  .icon-btn svg {
    width: 19px;
    height: 19px;
  }

  .badge {
    min-width: 18px;
    height: 18px;
    font-size: 10.5px;
  }

  .avatar {
    display: grid;
  }

  .search-row {
    display: none;
  }

  .mall-main {
    padding: 0 20px;
  }

  .mall-footer {
    display: block;
    margin-top: 64px;
    padding: 26px 0 70px;
    border-top: 1px solid var(--line);
    color: var(--muted);
  }

  .footer-inner {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 24px;
  }

  .footer-left {
    font-size: 12px;
    line-height: 1.9;
  }

  .footer-left b {
    color: var(--ink);
    font-weight: 700;
  }

  .footer-links {
    display: flex;
    gap: 28px;
    font-size: 12.5px;
    color: var(--ink2);
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .footer-links a {
    transition: color 0.18s ease;
  }

  .footer-links a:hover {
    color: var(--ink);
  }

  .bottom-nav {
    display: none;
  }
}
</style>
