<script setup lang="ts">
import { useRouter } from 'vue-router'
import { formatPrice } from '@/utils/format'
import type { ProductInfo } from '@/types/api'

const props = defineProps<{ product: ProductInfo }>()
const router = useRouter()
</script>

<template>
  <article class="product-card" @click="router.push(`/mall/product/${props.product.id}`)">
    <div class="image-wrap">
      <img :src="props.product.cover_image || '/products/book.svg'" :alt="props.product.name" loading="lazy" />
      <span v-if="props.product.is_recommend === 1" class="tag">拾光精选</span>
      <span v-else-if="props.product.original_price > props.product.price" class="tag hot">今日特价</span>
      <span v-if="props.product.stock > 0 && props.product.stock <= 10" class="tag ghost right">
        仅剩 {{ props.product.stock }}
      </span>
      <span v-if="props.product.stock <= 0" class="sold-out">已售罄</span>
    </div>
    <div class="body">
      <h3>{{ props.product.name }}</h3>
      <p class="subline">{{ props.product.subtitle || '拾光严选 · 品质好物' }}</p>
      <div class="row">
        <div class="price price-text">
          <span class="price-symbol">¥</span>{{ formatPrice(props.product.price) }}
          <span v-if="props.product.original_price > props.product.price" class="price-original">
            ¥{{ formatPrice(props.product.original_price) }}
          </span>
        </div>
        <span class="add" aria-hidden="true">+</span>
      </div>
    </div>
  </article>
</template>

<style scoped>
.product-card {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 20px;
  padding: 8px 8px 12px;
  position: relative;
  cursor: pointer;
  box-shadow: 0 1px 0 rgba(27, 26, 23, 0.02), 0 10px 24px rgba(27, 26, 23, 0.045);
  transition: transform 0.22s ease, box-shadow 0.22s ease;
}

.product-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 16px 32px rgba(27, 26, 23, 0.1);
}

.image-wrap {
  position: relative;
  aspect-ratio: 4 / 3;
  border-radius: 14px;
  overflow: hidden;
  background: #efe6d6;
}

.image-wrap img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  filter: saturate(0.86) contrast(0.99);
  transition: transform 0.4s ease;
}

.product-card:hover .image-wrap img {
  transform: scale(1.03);
}

.tag {
  position: absolute;
  left: 8px;
  top: 8px;
  background: rgba(255, 253, 247, 0.92);
  color: var(--ink);
  font-size: 9.5px;
  font-weight: 700;
  letter-spacing: 0.6px;
  padding: 4px 8px;
  border-radius: 9px;
  backdrop-filter: blur(4px);
  z-index: 1;
}

.tag.hot {
  background: var(--accent);
  color: #fff;
}

.tag.ghost {
  left: auto;
  right: 8px;
}

.sold-out {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  background: rgba(27, 26, 23, 0.56);
  color: var(--cream);
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 3px;
}

.name,
h3 {
  margin: 10px 2px 0;
  font-family: var(--font-display);
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.35;
  letter-spacing: 0.1px;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.subline {
  font-size: 10px;
  color: var(--muted);
  margin: 4px 2px 0;
  letter-spacing: 0.3px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 9px 2px 0;
}

.price {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.2px;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.price .price-original {
  font-size: 10px;
  margin-left: 5px;
}

.add {
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  border-radius: 50%;
  background: var(--ink);
  color: var(--cream);
  display: grid;
  place-items: center;
  font-size: 17px;
  font-weight: 300;
  line-height: 1;
}

@media (min-width: 1024px) {
  .product-card {
    padding: 12px 12px 18px;
    border-radius: 24px;
    box-shadow: 0 1px 0 rgba(27, 26, 23, 0.02), 0 14px 28px rgba(27, 26, 23, 0.05);
  }

  .image-wrap {
    aspect-ratio: auto;
    height: 214px;
    border-radius: 18px;
  }

  .tag {
    left: 12px;
    top: 12px;
    font-size: 11px;
    padding: 6px 11px;
    border-radius: 12px;
  }

  h3 {
    margin: 14px 4px 0;
    font-size: 17px;
  }

  .subline {
    margin: 5px 4px 0;
    font-size: 12px;
  }

  .row {
    margin: 14px 4px 0;
  }

  .price {
    font-size: 22px;
    letter-spacing: -0.3px;
  }

  .add {
    width: 36px;
    height: 36px;
    font-size: 21px;
  }
}
</style>
