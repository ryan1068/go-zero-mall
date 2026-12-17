<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import ProductCard from '@/components/ProductCard.vue'
import { listCategories, listProducts } from '@/api/product'
import { formatPrice } from '@/utils/format'
import type { CategoryInfo, ProductInfo } from '@/types/api'

const router = useRouter()
const categories = ref<CategoryInfo[]>([])
const products = ref<ProductInfo[]>([])
const loading = ref(false)

const topCategories = computed(() => categories.value.filter((cat) => cat.parent_id === 0))
const pickProducts = computed(() => products.value.slice(0, 4))
const featurePicks = computed(() => products.value.slice(4, 7))
const newProducts = computed(() => products.value.slice(7, 11))
const heroImage = computed(() => products.value[0]?.cover_image || '/products/headphones.svg')
const pickCountNumber = computed(() => String(pickProducts.value.length).padStart(2, '0'))
const pickCountText = computed(() => `${pickCountNumber.value} 件好物`)

async function load() {
  loading.value = true
  try {
    const [cats, list] = await Promise.all([
      listCategories(),
      listProducts({ page: 1, page_size: 12, sort: 'default' }),
    ])
    categories.value = cats
    products.value = list.list ?? []
  } finally {
    loading.value = false
  }
}

function goCategory(id: number) {
  router.push({ path: '/mall/products', query: { category_id: id } })
}

function discountLabel(product: ProductInfo): string {
  if (!product.original_price || product.original_price <= product.price) return ''
  const fold = Math.round((product.price / product.original_price) * 10)
  return fold < 10 ? `${fold} 折` : '特价'
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="home">
    <div class="chips">
      <span class="cat-label">CATEGORIES</span>
      <button type="button" class="chip on" @click="router.push('/mall/products')">
        <span class="dot" />全部
      </button>
      <button
        v-for="cat in topCategories"
        :key="cat.id"
        type="button"
        class="chip"
        @click="goCategory(cat.id)"
      >
        {{ cat.name }}
      </button>
    </div>

    <section class="hero">
      <div class="hero-copy">
        <div class="eyebrow">
          <b>WEEKLY EDIT</b>
          <em>·</em>
          <span>第 12 期 · 周末精选</span>
        </div>
        <h1>把好物<br />收进时光里</h1>
        <p class="desc">
          慢慢挑，认真选，买得安心。<br />
          <span>图书 · 数码 · 食品 · 生活好物</span><span class="desc-extra">，每一件都值得留下来。</span>
        </p>
        <div class="cta">
          <button type="button" class="hero-btn" @click="router.push('/mall/products')">
            开始逛逛 <i>→</i>
          </button>
          <a class="hero-link" @click="router.push('/mall/products?sort=newest')">看看本周上新</a>
        </div>
      </div>
      <div class="hero-art">
        <span class="ring r1" />
        <span class="ring r2" />
        <div class="art">
          <img :src="heroImage" alt="" />
        </div>
        <div class="stamp">拾光<br />精选</div>
        <div class="chipf">
          <b>今日精选 · {{ pickCountNumber }} 件</b>
          <small>编辑逐件挑过的好物</small>
        </div>
      </div>
    </section>

    <div class="sec sec-pick">
      <div>
        <h2>今日精选</h2>
        <div class="sub">EDITOR'S PICK · {{ pickCountText }}</div>
      </div>
      <a href="javascript:;" class="more" @click="router.push('/mall/products')">全部 <span>›</span></a>
    </div>
    <div v-if="pickProducts.length" class="grid">
      <ProductCard v-for="product in pickProducts" :key="product.id" :product="product" />
    </div>
    <el-empty v-else description="好物正在上架中" />

    <section class="feature">
      <span class="fg" />
      <span class="fg2" />
      <div class="txt">
        <div class="kicker">LIMITED TIME · 限时好物</div>
        <div class="ttl">今晚 8 点开抢<br />好价只留 24 小时</div>
        <div class="meta">三件精选 · 低至 6 折<span class="meta-extra"> · 售完即止</span></div>
      </div>
      <div v-if="featurePicks.length" class="picks">
        <div
          v-for="product in featurePicks"
          :key="product.id"
          class="pick"
          @click="router.push(`/mall/product/${product.id}`)"
        >
          <div class="im">
            <img :src="product.cover_image || '/products/book.svg'" :alt="product.name" loading="lazy" />
          </div>
          <div class="nm">{{ product.name }}</div>
          <div class="pr">
            <b><small>¥</small>{{ formatPrice(product.price) }}</b>
            <span v-if="discountLabel(product)" class="off">{{ discountLabel(product) }}</span>
          </div>
        </div>
      </div>
      <button type="button" class="feature-btn" @click="router.push('/mall/products?sort=sales')">
        去看看 →
      </button>
    </section>

    <div class="sec sec-new">
      <div>
        <h2>新品上架</h2>
        <div class="sub">JUST IN · 本周新到</div>
      </div>
      <a href="javascript:;" class="more" @click="router.push('/mall/products?sort=newest')">全部 <span>›</span></a>
    </div>
    <div v-if="newProducts.length" class="strip">
      <div
        v-for="product in newProducts"
        :key="product.id"
        class="mini"
        @click="router.push(`/mall/product/${product.id}`)"
      >
        <div class="im">
          <img :src="product.cover_image || '/products/book.svg'" :alt="product.name" loading="lazy" />
        </div>
        <div class="mini-copy">
          <div class="nm">{{ product.name }}</div>
          <div class="ds">{{ product.subtitle || '拾光严选 · 品质好物' }}</div>
          <div class="pr">
            <b>¥{{ formatPrice(product.price) }}</b>
            <s v-if="product.original_price > product.price">¥{{ formatPrice(product.original_price) }}</s>
          </div>
        </div>
      </div>
    </div>
    <el-empty v-else description="新品正在上架中" />
  </div>
</template>

<style scoped>
.home {
  display: flex;
  flex-direction: column;
}

.cat-label {
  display: none;
}

.chips {
  display: flex;
  gap: 8px;
  margin-bottom: 18px;
  overflow-x: auto;
  scrollbar-width: none;
}

.chips::-webkit-scrollbar {
  display: none;
}

.chip {
  flex: 0 0 auto;
  height: 34px;
  padding: 0 15px;
  border-radius: 17px;
  border: 1px solid var(--line2);
  font-size: 13px;
  color: var(--ink2);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  cursor: pointer;
  transition: all 0.18s ease;
}

.chip:hover {
  border-color: var(--ink2);
  color: var(--ink);
}

.chip.on {
  background: var(--ink);
  color: var(--cream);
  border-color: var(--ink);
  font-weight: 600;
}

.dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--accent);
  display: inline-block;
  margin-right: 6px;
}

.hero {
  position: relative;
  overflow: hidden;
  margin: 0 0 26px;
  border-radius: 28px;
  background: linear-gradient(142deg, #ee7246 0%, #da4a22 58%, #b93a15 100%);
  color: var(--cream);
  padding: 22px;
  box-shadow: 0 16px 32px rgba(190, 60, 20, 0.24), inset 0 1px 0 rgba(255, 255, 255, 0.25);
  min-height: 330px;
}

.ring {
  position: absolute;
  border: 1px solid rgba(255, 246, 233, 0.25);
  border-radius: 50%;
  pointer-events: none;
}

.ring.r1 {
  width: 250px;
  height: 250px;
  right: -96px;
  top: -86px;
}

.ring.r2 {
  width: 170px;
  height: 170px;
  right: -56px;
  top: -46px;
  border-color: rgba(255, 246, 233, 0.18);
}

.hero-copy {
  position: relative;
  z-index: 1;
}

.eyebrow {
  font-size: 10px;
  letter-spacing: 2.4px;
  font-weight: 600;
  opacity: 0.9;
  display: flex;
  align-items: center;
  gap: 8px;
}

.eyebrow b {
  font-weight: 700;
}

.eyebrow em {
  font-style: normal;
  opacity: 0.6;
}

.hero h1 {
  margin-top: 44px;
  font-family: var(--font-display);
  font-size: 40px;
  line-height: 1.12;
  font-weight: 700;
  letter-spacing: -0.4px;
}

.desc {
  margin-top: 12px;
  font-size: 12px;
  line-height: 1.7;
  color: rgba(255, 246, 233, 0.86);
  letter-spacing: 0.3px;
}

.desc-extra {
  display: none;
}

.cta {
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 20px;
}

.hero-btn {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  background: var(--cream);
  color: var(--ink);
  font-size: 13.5px;
  font-weight: 700;
  border: none;
  border-radius: 22px;
  padding: 0 18px;
  height: 42px;
  letter-spacing: 0.4px;
  box-shadow: 0 8px 18px rgba(90, 25, 5, 0.25);
  cursor: pointer;
  transition: transform 0.18s ease;
}

.hero-btn:hover {
  transform: translateY(-1px);
}

.hero-btn i {
  font-style: normal;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--ink);
  color: var(--cream);
  display: grid;
  place-items: center;
  font-size: 11px;
  line-height: 1;
}

.hero-link {
  display: none;
}

.hero-art {
  display: contents;
}

.art {
  position: absolute;
  right: -30px;
  bottom: -34px;
  width: 172px;
  height: 172px;
  border-radius: 50%;
  background: var(--cream);
  display: grid;
  place-items: center;
  transform: rotate(-9deg);
  box-shadow: 0 18px 30px rgba(90, 25, 5, 0.3);
}

.art img {
  width: 146px;
  height: 110px;
  border-radius: 16px;
  display: block;
  object-fit: cover;
}

.stamp {
  position: absolute;
  right: 22px;
  top: 22px;
  width: 52px;
  height: 52px;
  border-radius: 50%;
  border: 1px solid rgba(255, 246, 233, 0.55);
  color: rgba(255, 246, 233, 0.9);
  display: grid;
  place-items: center;
  font-size: 10px;
  line-height: 1.25;
  text-align: center;
  letter-spacing: 1px;
  transform: rotate(8deg);
}

.chipf {
  display: none;
}

.sec {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.sec h2 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 21px;
  letter-spacing: 0.3px;
  font-weight: 700;
  line-height: 1.1;
  color: var(--ink);
}

.sec .sub {
  font-size: 9px;
  letter-spacing: 1.8px;
  color: var(--muted);
  font-weight: 600;
  margin-top: 5px;
}

.sec .more {
  font-size: 12px;
  color: var(--ink2);
  display: flex;
  align-items: center;
  gap: 3px;
  padding-bottom: 2px;
  white-space: nowrap;
}

.sec .more span {
  opacity: 0.5;
  font-size: 14px;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 26px;
}

.feature {
  position: relative;
  overflow: hidden;
  margin: 0 0 26px;
  border-radius: 24px;
  background: var(--pine);
  color: var(--cream);
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px 16px 16px 20px;
}

.feature .fg {
  position: absolute;
  right: -40px;
  top: -60px;
  width: 200px;
  height: 200px;
  border-radius: 50%;
  background: rgba(255, 246, 233, 0.07);
}

.feature .fg2 {
  display: none;
}

.feature .txt {
  flex: 1;
  position: relative;
  z-index: 1;
  min-width: 0;
}

.feature .kicker {
  font-size: 9.5px;
  letter-spacing: 2px;
  opacity: 0.72;
  font-weight: 600;
}

.feature .ttl {
  font-size: 19px;
  font-weight: 700;
  margin-top: 6px;
  line-height: 1.3;
}

.feature .meta {
  font-size: 11px;
  opacity: 0.8;
  margin-top: 6px;
}

.meta-extra {
  display: none;
}

.picks {
  display: none;
}

.feature-btn {
  position: relative;
  z-index: 1;
  background: var(--cream);
  color: var(--ink);
  font-size: 12px;
  font-weight: 700;
  padding: 9px 14px;
  border: none;
  border-radius: 16px;
  white-space: nowrap;
  cursor: pointer;
  flex-shrink: 0;
}

.strip {
  display: flex;
  gap: 10px;
  overflow-x: auto;
  margin-bottom: 8px;
  padding-bottom: 4px;
  scrollbar-width: none;
}

.strip::-webkit-scrollbar {
  display: none;
}

.mini {
  flex: 0 0 118px;
  border-radius: 18px;
  background: var(--card);
  border: 1px solid var(--line);
  padding: 10px;
  cursor: pointer;
}

.strip .mini:nth-child(n + 4) {
  display: none;
}

.mini .im {
  height: 76px;
  border-radius: 12px;
  overflow: hidden;
  background: #efe6d6;
}

.mini .im img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  filter: saturate(0.86);
}

.mini .ds {
  display: none;
}

.mini .nm {
  font-size: 11.5px;
  font-weight: 600;
  margin-top: 8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.mini .pr {
  margin-top: 3px;
  display: flex;
  align-items: baseline;
  gap: 5px;
}

.mini .pr b {
  font-size: 14px;
  font-weight: 700;
}

.mini .pr s {
  font-size: 10px;
  color: var(--muted);
}

@media (min-width: 1024px) {
  .home > .hero {
    order: 1;
  }

  .home > .chips {
    order: 2;
  }

  .home > .sec-pick {
    order: 3;
  }

  .home > .grid {
    order: 4;
  }

  .home > .feature {
    order: 5;
  }

  .home > .sec-new {
    order: 6;
  }

  .home > .strip {
    order: 7;
  }

  .hero {
    display: grid;
    grid-template-columns: 1.12fr 0.88fr;
    gap: 0;
    height: 470px;
    min-height: 0;
    padding: 0;
    margin-bottom: 0;
    border-radius: 34px;
    background: linear-gradient(135deg, #f0794d 0%, #e4572e 46%, #bc3c16 100%);
    box-shadow: 0 26px 48px rgba(190, 60, 20, 0.22), inset 0 1px 0 rgba(255, 255, 255, 0.25);
  }

  .hero-copy {
    padding: 54px 0 50px 58px;
    position: relative;
    z-index: 2;
    display: flex;
    flex-direction: column;
  }

  .hero-art {
    display: block;
    position: relative;
  }

  .eyebrow {
    font-size: 11px;
    letter-spacing: 2.8px;
    gap: 9px;
  }

  .hero h1 {
    margin-top: 68px;
    font-size: 76px;
    line-height: 1.06;
    letter-spacing: -1.5px;
  }

  .desc {
    margin-top: 20px;
    font-size: 15px;
    line-height: 1.75;
    letter-spacing: 0.4px;
  }

  .desc-extra {
    display: inline;
  }

  .cta {
    margin-top: 34px;
    gap: 20px;
  }

  .hero-btn {
    height: 54px;
    padding: 0 24px;
    font-size: 15.5px;
    border-radius: 26px;
    gap: 10px;
  }

  .hero-btn i {
    width: 24px;
    height: 24px;
    font-size: 12px;
  }

  .hero-link {
    display: inline-block;
    font-size: 14px;
    color: rgba(255, 246, 233, 0.9);
    border-bottom: 1px solid rgba(255, 246, 233, 0.4);
    padding-bottom: 2px;
    cursor: pointer;
  }

  .ring.r1 {
    width: 440px;
    height: 440px;
    right: -110px;
    top: -40px;
  }

  .ring.r2 {
    width: 310px;
    height: 310px;
    right: -46px;
    top: 22px;
    border-color: rgba(255, 246, 233, 0.17);
  }

  .art {
    right: 96px;
    top: 88px;
    bottom: auto;
    width: 300px;
    height: 300px;
    transform: rotate(-8deg);
    box-shadow: 0 26px 40px rgba(90, 25, 5, 0.28);
    z-index: 2;
  }

  .art img {
    width: 256px;
    height: 192px;
    border-radius: 22px;
  }

  .stamp {
    right: 44px;
    top: 44px;
    width: 74px;
    height: 74px;
    font-size: 12px;
    line-height: 1.35;
    letter-spacing: 1.5px;
    transform: rotate(9deg);
    z-index: 3;
  }

  .chipf {
    display: block;
    position: absolute;
    left: 26px;
    bottom: 30px;
    z-index: 3;
    background: rgba(255, 246, 233, 0.14);
    backdrop-filter: blur(6px);
    border: 1px solid rgba(255, 246, 233, 0.3);
    border-radius: 18px;
    padding: 12px 16px;
    font-size: 12px;
    line-height: 1.5;
  }

  .chipf b {
    display: block;
    font-size: 14px;
    font-weight: 700;
    margin-bottom: 2px;
  }

  .chipf small {
    opacity: 0.8;
    font-size: 11px;
  }

  .chips {
    align-items: center;
    gap: 10px;
    margin: 28px 0 6px;
    overflow: visible;
  }

  .cat-label {
    display: inline;
    font-size: 12px;
    letter-spacing: 2px;
    color: var(--muted);
    font-weight: 600;
    margin-right: 8px;
  }

  .chip {
    height: 40px;
    padding: 0 20px;
    border-radius: 20px;
    font-size: 14px;
  }

  .dot {
    margin-right: 7px;
  }

  .sec {
    margin: 52px 0 20px;
  }

  .sec h2 {
    font-size: 34px;
    letter-spacing: 0.5px;
  }

  .sec .sub {
    font-size: 10px;
    letter-spacing: 2.4px;
    margin-top: 8px;
  }

  .sec .more {
    font-size: 13.5px;
    gap: 4px;
  }

  .sec .more span {
    font-size: 16px;
  }

  .grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 20px;
    margin-bottom: 0;
  }

  .feature {
    margin: 54px 0 0;
    border-radius: 30px;
    gap: 28px;
    padding: 34px 38px;
    min-height: 196px;
  }

  .feature .fg {
    right: -60px;
    top: -140px;
    width: 420px;
    height: 420px;
  }

  .feature .fg2 {
    display: block;
    position: absolute;
    right: 120px;
    bottom: -190px;
    width: 320px;
    height: 320px;
    border-radius: 50%;
    border: 1px solid rgba(255, 246, 233, 0.14);
  }

  .feature .kicker {
    font-size: 10.5px;
    letter-spacing: 2.6px;
  }

  .feature .ttl {
    font-size: 32px;
    margin-top: 10px;
    line-height: 1.28;
    letter-spacing: 0.3px;
  }

  .feature .meta {
    font-size: 13px;
    margin-top: 10px;
  }

  .meta-extra {
    display: inline;
  }

  .picks {
    display: flex;
    gap: 14px;
    position: relative;
    z-index: 1;
  }

  .pick {
    width: 172px;
    background: var(--cream);
    color: var(--ink);
    border-radius: 20px;
    padding: 10px 10px 12px;
    cursor: pointer;
    flex-shrink: 0;
  }

  .pick .im {
    height: 86px;
    border-radius: 14px;
    overflow: hidden;
    background: #efe6d6;
  }

  .pick .im img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    filter: saturate(0.86);
  }

  .pick .nm {
    font-size: 12.5px;
    font-weight: 600;
    margin-top: 8px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .pick .pr {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    margin-top: 4px;
  }

  .pick .pr b {
    font-size: 16px;
    font-weight: 700;
  }

  .pick .pr b small {
    font-size: 11px;
    font-weight: 600;
    margin-right: 1px;
  }

  .pick .off {
    font-size: 10px;
    font-weight: 700;
    color: var(--accent);
    background: #fbe7de;
    border-radius: 8px;
    padding: 2px 6px;
  }

  .feature-btn {
    font-size: 14px;
    padding: 14px 22px;
    border-radius: 20px;
  }

  .strip {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 20px;
    overflow: visible;
    margin-bottom: 8px;
    padding-bottom: 0;
  }

  .strip .mini:nth-child(n + 4) {
    display: flex;
  }

  .mini {
    flex: initial;
    display: flex;
    align-items: center;
    gap: 14px;
    border-radius: 22px;
    padding: 12px 12px 16px;
  }

  .mini .im {
    width: 82px;
    height: 82px;
    border-radius: 16px;
    flex: 0 0 82px;
    margin: 0;
  }

  .mini-copy {
    min-width: 0;
    flex: 1;
  }

  .mini .nm {
    font-size: 14px;
    margin-top: 0;
  }

  .mini .ds {
    display: block;
    font-size: 11px;
    color: var(--muted);
    margin-top: 3px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .mini .pr {
    margin-top: 6px;
    display: block;
    font-size: 16px;
    font-weight: 700;
    white-space: normal;
  }

  .mini .pr b {
    font-size: 16px;
  }

  .mini .pr s {
    display: none;
  }
}
</style>
