<template>
  <el-card>
    <div class="toolbar">
      <el-input
        v-model="keyword"
        placeholder="搜索 标题/内容/主机/IP"
        clearable
        style="width: 320px"
        @keyup.enter="reload"
        @clear="reload"
      />
      <el-select v-model="statusFilter" placeholder="状态" clearable style="width: 120px" @change="reload">
        <el-option label="触发中" value="firing" />
        <el-option label="已确认" value="acked" />
        <el-option label="已解除" value="resolved" />
      </el-select>
      <el-select v-model="severityFilter" placeholder="级别" clearable style="width: 120px" @change="reload">
        <el-option label="严重" value="critical" />
        <el-option label="警告" value="warning" />
        <el-option label="提示" value="info" />
      </el-select>
      <div style="flex: 1"></div>
      <el-button @click="onExport">导出 Excel</el-button>
      <el-button @click="reload">刷新</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe style="margin-top: 16px">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column label="级别" width="90">
        <template #default="{ row }">
          <el-tag :type="severityTag(row.severity)">{{ severityLabel(row.severity) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="标题/内容" min-width="280">
        <template #default="{ row }">
          <div style="font-weight: 500">{{ row.title }}</div>
          <div style="color: #909399; font-size: 12px">{{ row.message }}</div>
        </template>
      </el-table-column>
      <el-table-column label="主机 / BMC" min-width="160">
        <template #default="{ row }">
          <div>{{ row.hostname || '-' }}</div>
          <div style="color: #909399; font-size: 12px">{{ row.bmc_ip }}</div>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusTag(row.status)">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="count" label="次数" width="70" />
      <el-table-column label="首次/最近" width="180">
        <template #default="{ row }">
          <div style="font-size: 12px">首：{{ fmtTime(row.first_at) }}</div>
          <div style="font-size: 12px">最近：{{ fmtTime(row.last_at) }}</div>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="row.status === 'firing' && can('alert.handle')"
            link type="warning"
            @click="onAck(row)"
          >
            确认
          </el-button>
          <el-button
            v-if="row.status !== 'resolved' && can('alert.handle')"
            link type="success"
            @click="onResolve(row)"
          >
            解除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      style="margin-top: 12px; justify-content: flex-end; display: flex"
      :current-page="page"
      :page-size="size"
      :total="total"
      :page-sizes="[10, 20, 50, 100]"
      layout="total, sizes, prev, pager, next"
      @current-change="(v) => { page = v; reload() }"
      @size-change="(v) => { size = v; reload() }"
    />
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import { listAlerts, ackAlert, resolveAlert, type AlertItem } from '@/api/alert'
import { fmtTime, severityLabel, severityTag } from '@/utils/format'
import { can } from '@/utils/permission'

const list = ref<AlertItem[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(20)
const keyword = ref('')
const statusFilter = ref('')
const severityFilter = ref('')
const loading = ref(false)

async function reload() {
  loading.value = true
  try {
    const data = await listAlerts({
      page: page.value,
      size: size.value,
      keyword: keyword.value || undefined,
      status: statusFilter.value || undefined,
      severity: severityFilter.value || undefined
    })
    list.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function statusLabel(s: string) {
  return s === 'firing' ? '触发中' : s === 'acked' ? '已确认' : s === 'resolved' ? '已解除' : s
}
function statusTag(s: string): 'danger' | 'warning' | 'success' | 'info' {
  return s === 'firing' ? 'danger' : s === 'acked' ? 'warning' : s === 'resolved' ? 'success' : 'info'
}

async function onAck(row: AlertItem) {
  await ackAlert(row.id)
  ElMessage.success('已确认')
  reload()
}
async function onResolve(row: AlertItem) {
  await resolveAlert(row.id)
  ElMessage.success('已解除')
  reload()
}

async function onExport() {
  const token = localStorage.getItem('access_token')
  const params: any = {}
  if (statusFilter.value) params.status = statusFilter.value
  if (severityFilter.value) params.severity = severityFilter.value
  const resp = await axios.get('/api/v1/reports/alerts', {
    responseType: 'blob',
    params,
    headers: token ? { Authorization: `Bearer ${token}` } : {}
  })
  const blob = new Blob([resp.data], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
  })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  a.download = `alerts_${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}.xlsx`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  ElMessage.success('导出完成')
}

onMounted(reload)
</script>

<style scoped lang="scss">
.toolbar {
  display: flex;
  gap: 8px;
  align-items: center;
}
</style>
