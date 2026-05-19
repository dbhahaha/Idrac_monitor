<template>
  <el-card>
    <template #header>
      <span>{{ t('report.title') }}</span>
    </template>

    <el-row :gutter="16">
      <el-col :span="12">
        <el-card shadow="hover">
          <template #header>
            <span>{{ t('report.serversExcel') }}</span>
          </template>
          <p style="color:#909399;font-size:13px">
            {{ t('report.serversDesc') }}
          </p>
          <el-button type="primary" :loading="loading.servers" @click="onAssets">
            {{ t('report.exportServers') }}
          </el-button>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card shadow="hover">
          <template #header>
            <span>{{ t('report.alertsExcel') }}</span>
          </template>
          <p style="color:#909399;font-size:13px">
            {{ t('report.alertsDesc') }}
          </p>
          <el-form inline>
            <el-form-item :label="t('common.status')">
              <el-select v-model="alertFilter.status" clearable style="width:120px">
                <el-option label="firing" value="firing" />
                <el-option label="acked" value="acked" />
                <el-option label="resolved" value="resolved" />
              </el-select>
            </el-form-item>
            <el-form-item label="severity">
              <el-select v-model="alertFilter.severity" clearable style="width:120px">
                <el-option :label="t('common.critical')" value="critical" />
                <el-option :label="t('common.warning')" value="warning" />
                <el-option :label="t('common.info')" value="info" />
              </el-select>
            </el-form-item>
          </el-form>
          <el-button type="primary" :loading="loading.alerts" @click="onAlerts">
            {{ t('report.exportAlerts') }}
          </el-button>
        </el-card>
      </el-col>
    </el-row>
  </el-card>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const { t } = useI18n()

const alertFilter = reactive({ status: '', severity: '' })
const loading = reactive({
  servers: false,
  alerts: false
})

function token() {
  return localStorage.getItem('access_token') || ''
}

async function download(url: string, filename: string, params?: any) {
  const resp = await axios.get(url, {
    responseType: 'blob',
    params,
    headers: token() ? { Authorization: `Bearer ${token()}` } : {}
  })
  const ct = (resp.headers['content-type'] as string) || 'application/octet-stream'
  const blob = new Blob([resp.data], { type: ct })
  const u = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = u
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(u)
}

async function onAssets() {
  loading.servers = true
  try {
    await download('/api/v1/reports/servers', `servers_${dateStr()}.xlsx`)
    ElMessage.success('导出成功')
  } finally {
    loading.servers = false
  }
}
async function onAlerts() {
  loading.alerts = true
  try {
    await download('/api/v1/reports/alerts', `alerts_${dateStr()}.xlsx`, alertFilter)
    ElMessage.success('导出成功')
  } finally {
    loading.alerts = false
  }
}

function dateStr() {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}`
}
</script>

<style scoped lang="scss">
.el-card {
  margin-bottom: 16px;
}
</style>
