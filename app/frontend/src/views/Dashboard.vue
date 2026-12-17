<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { adminListOrders, dashboard } from '@/api/order'
import { productStats } from '@/api/product'
import { formatPrice, formatTime, orderStatusText, orderStatusType } from '@/utils/format'
import type { DashboardData, OrderInfo, ProductStats } from '@/types/api'

const router = useRouter()
const data = ref<DashboardData>({
  today_order_count: 0,
  today_paid_amount: 0,
  pending_shipment_count: 0,
  product_count: 0,
  low_stock_count: 0,
})
const stats = ref<ProductStats>({ total: 0, on_sale: 0, off_sale: 0, low_stock: 0 })
const recent = ref<OrderInfo[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const [d, s, orders] = await Promise.all([
      dashboard(),
      productStats(),
      adminListOrders({ page: 1, page_size: 5 }),
    ])
    data.value = d
    stats.value = s
    recent.value = orders.list ?? []
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="dashboard">
    <h3 class="page-title">数据看板</h3>

    <div class="stat-grid">
      <div class="stat-card paper-card">
        <div class="stat-label">今日订单</div>
        <div class="stat-value">{{ data.today_order_count }}</div>
      </div>
      <div class="stat-card paper-card stat-card--accent">
        <div class="stat-label">今日销售额</div>
        <div class="stat-value">¥{{ formatPrice(data.today_paid_amount) }}</div>
      </div>
      <div class="stat-card paper-card">
        <div class="stat-label">待发货订单</div>
        <div class="stat-value">{{ data.pending_shipment_count }}</div>
      </div>
      <div class="stat-card paper-card">
        <div class="stat-label">商品总数</div>
        <div class="stat-value">{{ data.product_count }}</div>
      </div>
    </div>

    <div class="second-row">
      <section class="panel paper-card">
        <div class="panel-title">商品状态</div>
        <div class="mini-stat"><span>上架商品</span><b>{{ stats.on_sale }}</b></div>
        <div class="mini-stat"><span>下架商品</span><b>{{ stats.off_sale }}</b></div>
        <div class="mini-stat"><span>低库存商品</span><b class="warn">{{ stats.low_stock }}</b></div>
      </section>

      <section class="panel paper-card orders-panel">
        <div class="panel-head">
          <span class="panel-title">最近订单</span>
          <el-button text type="primary" @click="router.push('/order')">查看全部</el-button>
        </div>
        <el-table :data="recent" size="small">
          <el-table-column prop="order_no" label="订单号" min-width="190" />
          <el-table-column label="金额" width="100">
            <template #default="{ row }">¥{{ formatPrice(row.pay_amount) }}</template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="orderStatusType(row.status)" size="small">{{ orderStatusText(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="时间" width="170">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
        </el-table>
      </section>
    </div>
  </div>
</template>

<style scoped>
.page-title {
  margin: 0 0 18px;
  font-family: var(--font-display);
  font-size: 24px;
  font-weight: 700;
  letter-spacing: 0.2px;
  color: var(--ink);
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.stat-card {
  padding: 20px 22px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  border-radius: 20px;
  position: relative;
  overflow: hidden;
}

.stat-card--accent {
  background: var(--pine);
  border-color: var(--pine);
  color: var(--cream);
}

.stat-card--accent::after {
  content: '';
  position: absolute;
  right: 18px;
  top: 18px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--accent);
}

.stat-label {
  color: var(--muted);
  font-size: 12px;
  font-weight: 500;
}

.stat-value {
  font-family: var(--font-display);
  font-size: 28px;
  font-weight: 700;
  letter-spacing: 0.2px;
  color: var(--ink);
  font-variant-numeric: tabular-nums;
  line-height: 1.15;
}

.stat-card--accent .stat-label {
  color: rgba(255, 246, 233, 0.72);
}

.stat-card--accent .stat-value {
  color: var(--cream);
}

.second-row {
  display: grid;
  grid-template-columns: minmax(240px, 1fr) minmax(0, 2fr);
  gap: 16px;
  margin-top: 16px;
  align-items: start;
}

.panel {
  padding: 20px 22px;
}

.panel-title {
  display: block;
  margin-bottom: 14px;
  font-family: var(--font-display);
  font-size: 15px;
  font-weight: 700;
  color: var(--ink);
}

.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.panel-head .panel-title {
  margin-bottom: 0;
}

.mini-stat {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 11px 0;
  border-bottom: 1px solid var(--line);
  color: var(--ink-soft);
  font-size: 13px;
}

.mini-stat:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.mini-stat b {
  color: var(--ink);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.mini-stat b.warn {
  color: var(--accent-deep);
}

.orders-panel :deep(.el-table) {
  border-radius: 0;
}

@media (max-width: 1100px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .second-row {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  .page-title {
    font-size: 22px;
  }

  .stat-grid {
    gap: 12px;
  }

  .stat-card {
    padding: 16px;
  }

  .stat-value {
    font-size: 22px;
  }

  .panel {
    padding: 16px;
  }
}
</style>
