<template>
  <div class="callback-page">
    <el-card>
      <div v-if="error" class="error">{{ error }}</div>
      <div v-else>正在完成单点登录...</div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { getMe } from '@/api/auth'
import { ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const error = ref('')

onMounted(async () => {
  const access = String(route.query.access_token || '')
  const refresh = String(route.query.refresh_token || '')
  let redirect = String(route.query.redirect || '/dashboard')
  redirect = redirect.replace(/^\/#\/?/, '/')
  if (!redirect.startsWith('/')) redirect = '/' + redirect
  if (!access || !refresh) {
    error.value = '缺少 token 参数'
    return
  }
  localStorage.setItem('access_token', access)
  localStorage.setItem('refresh_token', refresh)
  userStore.token = access
  try {
    await userStore.fetchMe()
    ElMessage.success('单点登录成功')
    router.replace(redirect)
  } catch (e: any) {
    error.value = e?.message || '获取用户信息失败'
  }
})
</script>

<style scoped lang="scss">
.callback-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1e3c72 0%, #2a5298 100%);
}
.error {
  color: #f56c6c;
}
</style>
