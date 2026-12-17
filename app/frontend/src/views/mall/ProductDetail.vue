<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getProduct } from '@/api/product'
import { addCart } from '@/api/cart'
import { formatPrice } from '@/utils/format'
import { useUserStore } from '@/stores/user'
import type { ProductInfo } from '@/types/api'

const route = useRoute()
const router = useRouter()
const store = useUserStore()
const product = ref<ProductInfo | null>(null)
const quantity = ref(1)
const loading = ref(false)
const activeImage = ref('')

async function load() {
  loading.value = true
  try {
    product.value = await getProduct(Number(route.params.id))
    activeImage.value = product.value.cover_image || product.value.images?.[0] || ''
  } catch {
    ElMessage.error('商品不存在或已下架')
    router.push('/mall/products')
  } finally {
    loading.value = false
  }
}

function requireLogin(): boolean {
  if (!store.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return false
  }
  return true
}

async function handleAddCart() {
  if (!requireLogin() || !product.value) return
  try {
    const res = await addCart(product.value.id, quantity.value)
    if (res.code === 200) ElMessage.success('已加入购物车')
    else ElMessage.error(res.msg || '加入购物车失败')
  } catch {
    ElMessage.error('加入购物车失败')
  }
}

function handleBuyNow() {
  if (!requireLogin() || !product.value) return
  router.push({
    path: '/mall/checkout',
    query: { buy_now: 1, product_id: product.value.id, quantity: quantity.value },
  })
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="product-detail-page">
    <div class="breadcrumb">
      <a @click="router.push('/mall')">首页</a>
      <span>/</span>
      <a @click="router.push('/mall/products')">全部好物</a>
      <span v-if="product">/ {{ product.name }}</span>
    </div>

    <section v-if="product" class="detail-card paper-card paper-card--strong">
      <div class="gallery">
        <div class="main-image">
          <img :src="activeImage || '/products/book.svg'" :alt="product.name" />
          <span v-if="product.is_recommend === 1" class="seal-tag main-tag">拾光精选</span>
        </div>
        <div v-if="product.images?.length" class="thumbs">
          <button
            v-for="img in product.images"
            :key="img"
            type="button"
            class="thumb"
            :class="{ active: img === activeImage }"
            @click="activeImage = img"
          >
            <img :src="img" :alt="product.name" />
          </button>
        </div>
      </div>

      <div class="info">
        <p class="eyebrow">SHIGUANG SELECT · 拾光精选</p>
        <h1>{{ product.name }}</h1>
        <p class="subtitle">{{ product.subtitle || '拾光严选 · 品质好物' }}</p>

        <div class="price-panel">
          <div class="price-main">
            <span class="label">拾光价</span>
            <span class="price-text"><span class="price-symbol">¥</span>{{ formatPrice(product.price) }}</span>
            <span v-if="product.original_price > product.price" class="price-original">
              ¥{{ formatPrice(product.original_price) }}
            </span>
          </div>
          <div class="price-meta">
            <span>已售 {{ product.sales }} 件</span>
            <span>库存 {{ product.stock }} {{ product.unit }}</span>
          </div>
        </div>

        <div class="tags">
          <span class="seal-tag seal-tag--gold">正品保障</span>
          <span class="seal-tag seal-tag--gold">满额包邮</span>
          <span class="seal-tag">七天无理由</span>
        </div>

        <div class="quantity-row">
          <span class="field-label">数量</span>
          <el-input-number v-model="quantity" :min="1" :max="Math.min(product.stock, 99)" />
          <span class="stock-hint">{{ product.stock > 0 ? `库存充足` : '暂时缺货' }}</span>
        </div>

        <div class="actions">
          <el-button size="large" class="cart-btn" :disabled="product.stock <= 0" @click="handleAddCart">
            加入购物车
          </el-button>
          <el-button type="primary" size="large" class="buy-btn" :disabled="product.stock <= 0" @click="handleBuyNow">
            立即购买
          </el-button>
        </div>

        <div class="service-list">
          <div><span class="seal-tag seal-tag--gold">发货</span> 下单后 48 小时内发出</div>
          <div><span class="seal-tag seal-tag--gold">售后</span> 七天无理由退换，售后无忧</div>
          <div><span class="seal-tag seal-tag--gold">品质</span> 拾光精选供应链，品质可溯</div>
        </div>
      </div>
    </section>

    <section v-if="product" class="detail-body paper-card">
      <div class="section-heading">
        <div>
          <h2>商品详情</h2>
          <p>DETAILS · 拾光严选</p>
        </div>
      </div>
      <p class="detail-text">{{ product.detail || '暂无更多详情，拾光严选正在补充中。' }}</p>
    </section>
  </div>
</template>

<style scoped>
.product-detail-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.breadcrumb {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--muted);
  font-size: 12px;
}

.breadcrumb a {
  color: var(--muted);
  cursor: pointer;
  transition: color 0.16s ease;
}

.breadcrumb a:hover {
  color: var(--brand);
}

.detail-card {
  display: grid;
  grid-template-columns: minmax(0, 470px) minmax(0, 1fr);
  gap: 42px;
  padding: 32px;
}

.gallery {
  min-width: 0;
}

.main-image {
  position: relative;
  height: 430px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-lg);
  border: 1px solid var(--line);
  background:
    radial-gradient(circle at 50% 44%, rgba(228, 87, 46, 0.08), transparent 62%),
    var(--paper-deep);
  overflow: hidden;
}

.main-image img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  padding: 30px;
}

.main-tag {
  position: absolute;
  top: 16px;
  left: 16px;
}

.thumbs {
  display: flex;
  gap: 10px;
  margin-top: 12px;
  overflow-x: auto;
}

.thumb {
  width: 68px;
  height: 68px;
  flex-shrink: 0;
  padding: 5px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--paper-deep);
  cursor: pointer;
  transition: all 0.16s ease;
}

.thumb.active {
  border-color: var(--brand);
  box-shadow: 0 0 0 3px var(--brand-wash);
}

.thumb img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.info {
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.eyebrow {
  margin: 0 0 12px;
  color: var(--accent);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.16em;
}

.info h1 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 32px;
  line-height: 1.25;
  letter-spacing: 0.2px;
  font-weight: 700;
  color: var(--ink);
}

.subtitle {
  margin: 10px 0 22px;
  color: var(--muted);
  font-size: 14px;
}

.price-panel {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding: 20px 22px;
  border-radius: 18px;
  color: var(--ink);
  background: var(--cream);
  border: 1px solid var(--line);
}

.price-main {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex-wrap: wrap;
}

.label {
  font-size: 12px;
  color: var(--ink2);
  letter-spacing: 0.06em;
}

.price-main .price-text {
  color: var(--ink);
  font-size: 38px;
}

.price-main .price-original {
  color: var(--muted);
}

.price-meta {
  display: flex;
  flex-direction: column;
  gap: 5px;
  text-align: right;
  font-size: 12px;
  color: var(--ink2);
  white-space: nowrap;
}

.tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin: 20px 0;
}

.quantity-row {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 18px 0;
  border-top: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
}

.field-label {
  color: var(--muted);
  font-size: 13px;
  font-weight: 500;
}

.stock-hint {
  color: var(--muted);
  font-size: 12px;
}

.actions {
  display: flex;
  gap: 12px;
  margin: 24px 0;
}

.actions .el-button {
  flex: 1;
  min-width: 0;
  height: 46px;
  border-radius: 22px;
  font-weight: 600;
  letter-spacing: 0.04em;
  margin-left: 0;
}

.cart-btn {
  border-color: var(--brand);
  color: var(--brand-deep);
  background: var(--brand-soft);
}

.cart-btn:hover {
  background: #f7eedf;
  border-color: var(--brand);
  color: var(--brand-deep);
}

.service-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  color: var(--ink-soft);
  font-size: 12.5px;
}

.service-list div {
  display: flex;
  align-items: center;
  gap: 9px;
}

.detail-body {
  padding: 26px 32px 36px;
}

.detail-text {
  margin: 0;
  color: var(--ink-soft);
  line-height: 2;
  font-size: 14px;
  white-space: pre-wrap;
}

@media (max-width: 960px) {
  .detail-card {
    grid-template-columns: 1fr;
    gap: 24px;
    padding: 18px;
  }

  .main-image {
    height: 320px;
  }

  .info h1 {
    font-size: 25px;
  }

  .price-panel {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .price-meta {
    flex-direction: row;
    gap: 16px;
    text-align: left;
  }

  .price-main .price-text {
    font-size: 32px;
  }

  .detail-body {
    padding: 20px 18px 28px;
  }
}

@media (max-width: 480px) {
  .main-image {
    height: 260px;
  }

  .main-image img {
    padding: 20px;
  }

  .actions {
    flex-direction: column;
  }
}
</style>
