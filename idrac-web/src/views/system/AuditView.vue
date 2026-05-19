<template>
  <el-card>
    <div class="toolbar">
      <el-input v-model="filters.username" placeholder="用户名" clearable style="width:180px" @keyup.enter="reload" />
      <el-input v-model="filters.keyword" placeholder="路径/内容关键字" clearable style="width:220px" @keyup.enter="reload" />
      <el-select v-model="filters.action" placeholder="操作类型" clearable style="width:180px" @change="reload">
        <el-option v-for="o in actionOptions" :key="o" :label="o" :value="o" />
      </el-select>
      <div style="flex:1"></div>
      <el-button @click="reload">刷新</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe style="margin-top:16px">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column label="时间" width="160">
        <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column prop="username" label="用户" width="120" />
      <el-table-column prop="ip" label="IP" width="140" />
      <el-table-column label="方法" width="80">
        <template #default="{ row }">
          <el-tag size="small" :type="methodTag(row.method) as any">{{ row.method }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="path" label="路径" min-width="220" show-overflow-tooltip />
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-tag size="small">{{ row.action }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag size="small" :type="row.status >= 400 ? 'danger' : 'success'">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="耗时(ms)" prop="latency_ms" width="100" />
      <el-table-column label="详情" width="80">
        <template #default="{ row }">
          <el-button link type="primary" @click="show(row)">查看</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      style="margin-top: 12px; justify-content: flex-end; display: flex"
      :current-page="page"
      :page-size="size"
      :total="total"
      layout="total, prev, pager, next"
      @current-change="(v: number) => { page = v; reload() }"
    />

    <el-dialog v-model="detailVisible" :title="`日志 #${current?.id}`" width="640">
      <pre v-if="current" class="audit-detail">{{ formatBody(current) }}</pre>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { auditApi, type AuditLog } from '@/api/audit'
import { fmtTime } from '@/utils/format'

const list = ref<AuditLog[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(20)
const loading = ref(false)
const filters = reactive({ username: '', keyword: '', action: '' })

const actionOptions = [
  'create_server', 'update_server', 'delete_server',
  'import', 'power_control', 'rack_assign',
  'create_user', 'delete_user', 'change_password',
  'create_channel', 'ack_alert', 'resolve_alert'
]

const detailVisible = ref(false)
const current = ref<AuditLog | null>(null)

async function reload() {
  loading.value = true
  try {
    const res = await auditApi.list({
      page: page.value,
      size: size.value,
      username: filters.username || undefined,
      keyword: filters.keyword || undefined,
      action: filters.action || undefined
    })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

function show(row: AuditLog) {
  current.value = row
  detailVisible.value = true
}

function methodTag(m: string) {
  return { GET: 'info', POST: 'success', PUT: 'warning', DELETE: 'danger', PATCH: 'warning' }[m] || 'info'
}

function formatBody(l: AuditLog) {
  const parts: string[] = []
  parts.push(`路径：${l.method} ${l.path}`)
  if (l.query) parts.push(`Query：${l.query}`)
  if (l.body) {
    try {
      parts.push(`Body：\n${JSON.stringify(JSON.parse(l.body), null, 2)}`)
    } catch {
      parts.push(`Body：${l.body}`)
    }
  }
  if (l.error) parts.push(`错误：${l.error}`)
  parts.push(`UA：${l.user_agent}`)
  return parts.join('\n\n')
}

onMounted(reload)
</script>

<style scoped lang="scss">
.toolbar { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.audit-detail {
  white-space: pre-wrap;
  word-break: break-all;
  background: #f5f7fa;
  padding: 12px;
  border-radius: 4px;
  max-height: 60vh;
  overflow: auto;
  font-size: 12px;
  margin: 0;
}
</style>
