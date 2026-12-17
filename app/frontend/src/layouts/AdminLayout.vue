<script setup lang="ts">
import { reactive, ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import BrandLogo from '@/components/BrandLogo.vue'
import { useUserStore } from '@/stores/user'
import { changePassword, logout as logoutApi } from '@/api/user'
import { mallUrl, openInNewTab } from '@/utils/portal'
import { passwordRule } from '@/utils/validation'

const router = useRouter()
const route = useRoute()
const store = useUserStore()

const isCollapse = ref(false)
const passwordVisible = ref(false)
const passwordFormRef = ref<FormInstance>()
const changingPassword = ref(false)
const passwordForm = reactive({
  old_password: '',
  new_password: '',
  confirm_password: '',
})
const passwordRules: FormRules = {
  old_password: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  new_password: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    passwordRule,
  ],
  confirm_password: [
    {
      validator: (_rule, value, callback) => {
        if (value !== passwordForm.new_password) callback(new Error('两次输入的密码不一致'))
        else callback()
      },
      trigger: 'blur',
    },
  ],
}

const menuItems = [
  { path: '/dashboard', title: '数据看板', icon: 'Odometer' },
  { path: '/category', title: '分类管理', icon: 'Menu' },
  { path: '/product', title: '商品管理', icon: 'Goods' },
  { path: '/order', title: '订单管理', icon: 'Document' },
  { path: '/after-sale', title: '售后管理', icon: 'RefreshLeft' },
  { path: '/audit', title: '操作审计', icon: 'DocumentChecked' },
  { path: '/user', title: '用户管理', icon: 'User' },
]

const activeMenu = computed(() => route.path)

function handleSelect(path: string) {
  router.push(path)
}

async function handleLogout() {
  try {
    await logoutApi()
  } catch {
    // 退出接口失败也要清掉本地登录态。
  }
  store.logout()
  router.push('/login')
}

async function submitPassword() {
  if (!passwordFormRef.value) return
  const valid = await passwordFormRef.value.validate().catch(() => false)
  if (!valid) return
  changingPassword.value = true
  try {
    const res = await changePassword({
      old_password: passwordForm.old_password,
      new_password: passwordForm.new_password,
    })
    if (res.code === 200) {
      ElMessage.success('密码修改成功')
      passwordVisible.value = false
      passwordForm.old_password = ''
      passwordForm.new_password = ''
      passwordForm.confirm_password = ''
    } else {
      ElMessage.error(res.msg || '修改失败')
    }
  } catch {
    ElMessage.error('服务器连接失败')
  } finally {
    changingPassword.value = false
  }
}
</script>

<template>
  <el-container class="layout">
    <!-- 侧边栏 -->
    <el-aside :width="isCollapse ? '68px' : '236px'" class="sidebar">
      <div class="logo" @click="router.push('/dashboard')">
        <BrandLogo v-if="!isCollapse" subtitle="管理后台" />
        <div v-else class="mini-seal">拾光</div>
      </div>

      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapse"
        class="side-menu"
        @select="handleSelect"
      >
        <el-menu-item v-for="item in menuItems" :key="item.path" :index="item.path">
          <el-icon><component :is="item.icon" /></el-icon>
          <template #title>{{ item.title }}</template>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <!-- 右侧主体 -->
    <el-container class="body">
      <!-- 顶栏 -->
      <el-header class="header">
        <div class="header-left">
          <el-icon class="collapse-btn" @click="isCollapse = !isCollapse" :size="18">
            <Fold v-if="!isCollapse" />
            <Expand v-else />
          </el-icon>
          <span class="header-title">拾光严选 · 管理后台</span>
        </div>
        <div class="header-right">
          <el-button text type="primary" size="small" @click="openInNewTab(mallUrl('/mall'))">去商城</el-button>
          <el-button text size="small" @click="passwordVisible = true">修改密码</el-button>
          <el-tag type="success" size="small" effect="plain">管理员</el-tag>
          <span class="username">{{ store.username || '管理员' }}</span>
          <el-button type="danger" text size="small" @click="handleLogout">退出登录</el-button>
        </div>
      </el-header>

      <!-- 内容区 -->
      <el-main class="main">
        <RouterView />
      </el-main>
    </el-container>
  </el-container>

  <el-dialog v-model="passwordVisible" title="修改密码" width="460px" destroy-on-close>
    <el-form ref="passwordFormRef" :model="passwordForm" :rules="passwordRules" label-width="90px">
      <el-form-item label="原密码" prop="old_password">
        <el-input v-model="passwordForm.old_password" type="password" show-password />
      </el-form-item>
      <el-form-item label="新密码" prop="new_password">
        <el-input v-model="passwordForm.new_password" type="password" show-password placeholder="8-72 位，含字母和数字" />
      </el-form-item>
      <el-form-item label="确认密码" prop="confirm_password">
        <el-input v-model="passwordForm.confirm_password" type="password" show-password />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="passwordVisible = false">取消</el-button>
      <el-button type="primary" :loading="changingPassword" @click="submitPassword">保存</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.layout {
  height: 100vh;
}

.sidebar {
  background: var(--card);
  border-right: 1px solid var(--line);
  overflow: hidden;
  transition: width 0.28s ease;
  display: flex;
  flex-direction: column;
}

.logo {
  height: 74px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  padding: 0 18px;
  cursor: pointer;
  border-bottom: 1px solid var(--line);
}

.mini-seal {
  width: 38px;
  height: 38px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 13px;
  background: var(--ink);
  color: var(--cream);
  font-family: var(--font-display);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.side-menu {
  padding: 10px 0;
  border-right: none;
  flex: 1;
  overflow-y: auto;
}

.side-menu :deep(.el-menu-item) {
  height: 44px;
  margin: 3px 12px;
  border-radius: 10px;
  color: var(--ink-soft);
  font-size: 13.5px;
  font-weight: 500;
  transition: all 0.16s ease;
}

.side-menu :deep(.el-menu-item:hover) {
  background: var(--cream);
  color: var(--ink);
}

.side-menu :deep(.el-menu-item.is-active) {
  background: var(--ink);
  color: var(--cream);
  font-weight: 600;
  box-shadow: 0 8px 16px rgba(27, 26, 23, 0.16);
}

.side-menu :deep(.el-menu-item.is-active .el-icon) {
  color: var(--accent);
}

.side-menu :deep(.el-menu--collapse .el-menu-item) {
  margin: 3px 10px;
  padding: 0 !important;
  justify-content: center;
}

.body {
  min-width: 0;
  background: transparent;
}

.header {
  height: 64px;
  background: rgba(246, 241, 230, 0.86);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 0 24px;
  border-bottom: 1px solid var(--line);
  z-index: 10;
}

.header-title {
  margin-left: 10px;
  font-family: var(--font-display);
  font-size: 14.5px;
  font-weight: 700;
  color: var(--ink);
}

.header-left {
  display: flex;
  align-items: center;
  min-width: 0;
}

.collapse-btn {
  cursor: pointer;
  color: var(--ink-soft);
  padding: 6px;
  border-radius: 8px;
  transition: all 0.16s ease;
}

.collapse-btn:hover {
  color: var(--accent);
  background: var(--cream);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.header-right .el-button {
  margin-left: 0;
}

.username {
  color: var(--ink);
  font-size: 13px;
  font-weight: 500;
}

.main {
  background: transparent;
  padding: 24px 26px 32px;
  overflow-y: auto;
}

/* 窄屏隐藏重复的站点标题，侧栏收为图标栏 */
@media (max-width: 768px) {
  .header-title {
    display: none;
  }

  .sidebar {
    width: 68px !important;
  }

  .logo {
    justify-content: center;
    padding: 0;
    height: 64px;
  }

  .logo :deep(.brand-copy) {
    display: none;
  }

  .side-menu :deep(.el-menu-item) {
    margin: 3px 10px;
    padding: 0 !important;
    justify-content: center;
  }

  .side-menu :deep(.el-menu-item .el-icon) {
    margin-right: 0;
  }

  .side-menu :deep(.el-menu-item span) {
    display: none;
  }

  .header {
    height: auto;
    min-height: 58px;
    padding: 10px 14px;
    flex-wrap: wrap;
  }

  .header-right {
    gap: 4px;
  }

  .header-right .el-tag,
  .username {
    display: none;
  }

  .main {
    padding: 16px 12px 24px;
  }
}
</style>
