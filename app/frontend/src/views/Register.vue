<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import BrandLogo from '@/components/BrandLogo.vue'
import { useUserStore } from '@/stores/user'
import { ADMIN_PORT, isAdminMode, mallUrl, openInNewTab } from '@/utils/portal'
import { passwordRule } from '@/utils/validation'

const router = useRouter()
const store = useUserStore()
const formRef = ref<FormInstance>()
const loading = ref(false)

function goMall() {
  if (isAdminMode()) {
    openInNewTab(mallUrl('/mall'))
  } else {
    router.push('/mall')
  }
}

const form = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  nickname: '',
  email: '',
  phone: '',
})

const rules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 64, message: '用户名长度为 3-64 个字符', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    passwordRule,
  ],
  confirmPassword: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    {
      validator: (_rule, value, callback) => {
        if (value !== form.password) callback(new Error('两次输入的密码不一致'))
        else callback()
      },
      trigger: 'blur',
    },
  ],
  email: [{ type: 'email', message: '邮箱格式不正确', trigger: 'blur' }],
}

async function handleRegister() {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    const res = await store.register({
      username: form.username.trim(),
      password: form.password,
      nickname: form.nickname.trim(),
      email: form.email.trim(),
      phone: form.phone.trim(),
    })
    if (res.code === 200) {
      ElMessage.success('注册成功')
      const ok = await store.login(form.username.trim(), form.password)
      router.push(ok ? '/mall' : '/login')
    } else if (res.code === 409) {
      ElMessage.error('用户名已存在')
    } else {
      ElMessage.error(res.msg || '注册失败')
    }
  } catch {
    ElMessage.error('服务器连接失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <section class="brand-panel">
      <div class="brand-panel-inner">
        <BrandLogo size="lg" subtitle="SHIGUANG SELECT" light />
        <div class="brand-copy">
          <p class="eyebrow">JOIN SHIGUANG</p>
          <h1>新客入席，<br />好物相伴</h1>
          <p class="desc">注册拾光严选，把喜欢的东西慢慢收进生活里。新客注册即享精选好物与专属服务。</p>
        </div>
        <div class="brand-points">
          <div><span class="seal-tag seal-tag--gold">新客</span><span>注册即享精选好物</span></div>
          <div><span class="seal-tag seal-tag--gold">包邮</span><span>满额包邮，48 小时发货</span></div>
          <div><span class="seal-tag seal-tag--gold">安心</span><span>七天无理由退换</span></div>
        </div>
        <div class="brand-seal">拾光<br />严选</div>
      </div>
    </section>

    <section class="form-panel">
      <div class="form-card">
        <p class="form-eyebrow">CREATE ACCOUNT</p>
        <h2>注册拾光严选</h2>
        <p class="form-sub">填写信息，开启你的拾光之旅</p>

        <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
          <el-row :gutter="14">
            <el-col :xs="24" :sm="12">
              <el-form-item label="用户名" prop="username">
                <el-input v-model="form.username" placeholder="3-64 个字符" />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
              <el-form-item label="昵称">
                <el-input v-model="form.nickname" placeholder="选填" />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
              <el-form-item label="密码" prop="password">
                <el-input v-model="form.password" type="password" show-password placeholder="8-72 位，含字母和数字" />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
              <el-form-item label="确认密码" prop="confirmPassword">
                <el-input v-model="form.confirmPassword" type="password" show-password placeholder="再次输入密码" />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
              <el-form-item label="邮箱" prop="email">
                <el-input v-model="form.email" placeholder="选填" />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
              <el-form-item label="手机号">
                <el-input v-model="form.phone" placeholder="选填" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-form-item>
            <el-button type="primary" :loading="loading" class="register-btn" @click="handleRegister">注 册</el-button>
          </el-form-item>
        </el-form>

        <div class="form-links">
          <el-link type="primary" @click="router.push('/login')">已有账号？去登录</el-link>
          <el-link @click="goMall">先去逛逛</el-link>
        </div>
        <div class="form-hint">管理后台请访问 :{{ ADMIN_PORT }}</div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 1.04fr 0.96fr;
  background: var(--paper);
}

.brand-panel {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 56px 64px;
  color: var(--paper);
  background:
    radial-gradient(circle at 84% 12%, rgba(228, 87, 46, 0.52), transparent 40%),
    radial-gradient(circle at 8% 92%, rgba(39, 77, 63, 0.55), transparent 42%),
    var(--ink);
}

.brand-panel::before {
  content: '';
  position: absolute;
  right: -120px;
  top: -140px;
  width: 420px;
  height: 420px;
  border: 1px solid rgba(255, 246, 233, 0.12);
  border-radius: 50%;
  pointer-events: none;
}

.brand-panel::after {
  content: '';
  position: absolute;
  inset: 0;
  opacity: 0.1;
  background-image: radial-gradient(rgba(255, 246, 233, 0.55) 0.6px, transparent 0.6px);
  background-size: 9px 9px;
  pointer-events: none;
}

.brand-panel-inner {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 460px;
  display: flex;
  flex-direction: column;
  gap: 38px;
}

.brand-copy .eyebrow {
  margin: 0 0 14px;
  color: var(--cream);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.18em;
  opacity: 0.85;
}

.brand-copy h1 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 46px;
  line-height: 1.16;
  letter-spacing: 0.2px;
  font-weight: 700;
}

.brand-copy .desc {
  margin: 20px 0 0;
  color: rgba(255, 246, 233, 0.64);
  font-size: 14px;
  line-height: 1.9;
  max-width: 370px;
}

.brand-points {
  display: flex;
  flex-direction: column;
  gap: 12px;
  color: rgba(255, 246, 233, 0.72);
  font-size: 13px;
}

.brand-points div {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-points .seal-tag {
  background: rgba(255, 246, 233, 0.12);
  color: var(--paper);
}

.brand-seal {
  position: absolute;
  right: -36px;
  bottom: -44px;
  width: 156px;
  height: 156px;
  display: flex;
  align-items: center;
  justify-content: center;
  text-align: center;
  border: 1px solid rgba(255, 246, 233, 0.16);
  border-radius: 50%;
  color: rgba(255, 246, 233, 0.26);
  font-family: var(--font-display);
  font-size: 24px;
  font-weight: 700;
  line-height: 1.4;
  letter-spacing: 0.08em;
}

.form-panel {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
  background:
    radial-gradient(circle at 92% 4%, rgba(228, 87, 46, 0.08), transparent 34%),
    var(--paper);
}

.form-card {
  width: 100%;
  max-width: 480px;
  padding: 34px 38px;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 24px;
  box-shadow: var(--shadow-soft);
}

.form-card :deep(.el-input__wrapper) {
  border-radius: 14px;
  padding: 4px 14px;
}

.form-eyebrow {
  margin: 0 0 10px;
  color: var(--accent);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.16em;
}

.form-card h2 {
  margin: 0;
  font-family: var(--font-display);
  font-size: 27px;
  font-weight: 700;
  letter-spacing: 0.2px;
  color: var(--ink);
}

.form-sub {
  margin: 8px 0 22px;
  color: var(--muted);
  font-size: 13px;
}

.register-btn {
  width: 100%;
  height: 46px;
  border-radius: 22px;
  letter-spacing: 0.08em;
  font-weight: 600;
}

.form-links {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 4px;
}

.form-hint {
  margin-top: 20px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
  color: var(--muted);
  font-size: 11px;
  text-align: center;
}

@media (max-width: 860px) {
  .auth-page {
    grid-template-columns: 1fr;
  }

  .brand-panel {
    padding: 30px 22px;
  }

  .brand-panel-inner {
    gap: 20px;
  }

  .brand-copy h1 {
    font-size: 30px;
  }

  .brand-copy .desc {
    margin-top: 12px;
    font-size: 13px;
    line-height: 1.75;
  }

  .brand-points,
  .brand-seal {
    display: none;
  }

  .form-panel {
    padding: 24px 16px 40px;
  }

  .form-card {
    padding: 24px 20px;
    border-radius: 20px;
  }

  .form-card h2 {
    font-size: 23px;
  }
}
</style>
