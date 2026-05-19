<template>
  <div class="login-page">
    <div class="login-box">
      <div class="lang-switch">
        <el-dropdown trigger="click" @command="onLocale">
          <span class="locale-link">
            <el-icon><Promotion /></el-icon>
            {{ locale === 'en-US' ? 'English' : '中文' }}
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="zh-CN">中文</el-dropdown-item>
              <el-dropdown-item command="en-US">English</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>

      <div class="title">{{ t('login.title') }}</div>
      <div class="sub-title">{{ t('login.subtitle') }}</div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        size="large"
        @keyup.enter="onSubmit"
      >
        <el-form-item prop="username">
          <el-input v-model="form.username" :placeholder="t('login.username')" :prefix-icon="User" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input
            v-model="form.password"
            :placeholder="t('login.password')"
            :prefix-icon="Lock"
            type="password"
            show-password
          />
        </el-form-item>
        <el-button
          type="primary"
          size="large"
          style="width: 100%"
          :loading="loading"
          @click="onSubmit"
        >
          {{ t('login.login') }}
        </el-button>
      </el-form>

      <template v-if="providers.length">
        <el-divider>{{ t('login.sso') }}</el-divider>
        <div class="sso-list">
          <el-button
            v-for="p in providers"
            :key="p.id"
            plain
            size="default"
            @click="onSSOClick(p)"
          >
            <el-icon style="margin-right: 4px"><Promotion /></el-icon>
            {{ p.name }}
            <span class="sso-type">({{ p.type.toUpperCase() }})</span>
          </el-button>
        </div>
      </template>

      <div class="tip">默认管理员：admin；初始密码以部署环境配置为准</div>
    </div>

    <el-dialog v-model="ldapDialog" :title="ldapName + ' 登录'" width="380px">
      <el-form :model="ldapForm" label-width="80px">
        <el-form-item label="账号">
          <el-input v-model="ldapForm.username" autocomplete="username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="ldapForm.password" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="ldapDialog = false">取消</el-button>
        <el-button type="primary" :loading="ldapLoading" @click="onLDAPSubmit">登录</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { User, Lock, Promotion } from '@element-plus/icons-vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { useI18n } from 'vue-i18n'
import { setLocale, type Locale } from '@/locales'
import {
  listEnabledProviders,
  ldapLogin,
  oidcRedirectUrl,
  type PublicProvider
} from '@/api/sso'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const { t, locale } = useI18n()

const formRef = ref<FormInstance>()
const form = reactive({ username: '', password: '' })
const rules: FormRules = {
  username: [{ required: true, message: 'username', trigger: 'blur' }],
  password: [{ required: true, message: 'password', trigger: 'blur' }]
}
const loading = ref(false)
const providers = ref<PublicProvider[]>([])
const ldapDialog = ref(false)
const ldapLoading = ref(false)
const ldapName = ref('')
const ldapForm = reactive({ providerId: 0, username: '', password: '' })

function onLocale(cmd: Locale) {
  setLocale(cmd)
  window.location.reload()
}

onMounted(async () => {
  try {
    providers.value = (await listEnabledProviders()) || []
  } catch {
    /* ignore */
  }
})

async function onSubmit() {
  if (!formRef.value) return
  const ok = await formRef.value.validate().catch(() => false)
  if (!ok) return
  loading.value = true
  try {
    const data = await userStore.login(form.username, form.password)
    ElMessage.success('登录成功')
    if (data.must_change_pwd) {
      ElMessage.warning('首次登录请尽快修改密码')
      router.push('/profile')
    } else {
      const redirect = (route.query.redirect as string) || '/dashboard'
      router.push(redirect)
    }
  } finally {
    loading.value = false
  }
}

function onSSOClick(p: PublicProvider) {
  if (p.type === 'ldap') {
    ldapName.value = p.name
    ldapForm.providerId = p.id
    ldapForm.username = ''
    ldapForm.password = ''
    ldapDialog.value = true
  } else {
    const redirect = (route.query.redirect as string) || '/dashboard'
    window.location.href = oidcRedirectUrl(p.id, redirect)
  }
}

async function onLDAPSubmit() {
  if (!ldapForm.username || !ldapForm.password) {
    ElMessage.warning('请输入账号密码')
    return
  }
  ldapLoading.value = true
  try {
    const data = await ldapLogin(ldapForm.providerId, ldapForm.username, ldapForm.password)
    userStore.applyAuth(data)
    ldapDialog.value = false
    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/dashboard'
    router.push(redirect)
  } finally {
    ldapLoading.value = false
  }
}
</script>

<style scoped lang="scss">
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 100%);
}
.login-box {
  width: 380px;
  padding: 36px 32px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
  position: relative;
}
.lang-switch {
  position: absolute;
  top: 12px;
  right: 16px;
}
.locale-link {
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: #606266;
  font-size: 13px;
  &:hover { color: #409eff; }
}
.title {
  font-size: 20px;
  font-weight: 600;
  text-align: center;
  margin-bottom: 8px;
}
.sub-title {
  text-align: center;
  color: #909399;
  margin-bottom: 24px;
}
.tip {
  margin-top: 16px;
  color: #909399;
  font-size: 12px;
  text-align: center;
}
.sso-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sso-type {
  color: #909399;
  font-size: 12px;
  margin-left: 4px;
}
</style>
