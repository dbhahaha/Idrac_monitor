<template>
  <el-card>
    <div class="toolbar">
      <div style="color: #606266">
        通知通道列表 —— 未配置任何通道时，告警仅入库不会外发。
      </div>
      <div style="flex: 1"></div>
      <el-button @click="reload">刷新</el-button>
      <el-button type="primary" @click="onCreate">新增通道</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe style="margin-top: 16px">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="名称" />
      <el-table-column label="类型" width="120">
        <template #default="{ row }">
          <el-tag>{{ typeLabel(row.type) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="启用" width="90">
        <template #default="{ row }">
          <el-switch
            :model-value="row.enabled"
            :loading="togglingId === row.id"
            @change="(v: any) => onToggle(row, !!v)"
          />
        </template>
      </el-table-column>
      <el-table-column label="最低级别" width="120">
        <template #default="{ row }">
          {{ row.min_severity }}
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" :loading="testingId === row.id" @click="onTest(row)">
            发送测试
          </el-button>
          <el-button link type="primary" @click="onEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      style="margin-top: 12px; justify-content: flex-end; display: flex"
      :current-page="page"
      :page-size="size"
      :total="total"
      layout="total, prev, pager, next"
      @current-change="(v) => { page = v; reload() }"
    />

    <ChannelFormDialog v-model="dialogVisible" :editing="editing" @saved="onSaved" />
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listChannels,
  deleteChannel,
  testChannel,
  updateChannel,
  type ChannelItem
} from '@/api/notify'
import ChannelFormDialog from './ChannelFormDialog.vue'

const list = ref<ChannelItem[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(20)
const loading = ref(false)
const testingId = ref<number | null>(null)
const togglingId = ref<number | null>(null)

const dialogVisible = ref(false)
const editing = ref<ChannelItem | null>(null)

async function reload() {
  loading.value = true
  try {
    const data = await listChannels({ page: page.value, size: size.value })
    list.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function typeLabel(t: string) {
  return (
    {
      email: '邮件',
      dingtalk: '钉钉',
      wecom: '企业微信',
      feishu: '飞书',
      webhook: 'Webhook',
      sms: '短信',
      voice: '电话语音'
    } as Record<string, string>
  )[t] || t
}

function onCreate() {
  editing.value = null
  dialogVisible.value = true
}
function onEdit(row: ChannelItem) {
  editing.value = row
  dialogVisible.value = true
}
function onSaved() {
  dialogVisible.value = false
  reload()
}

async function onDelete(row: ChannelItem) {
  await ElMessageBox.confirm(`确认删除通道 ${row.name}？`, '提示', { type: 'warning' })
  await deleteChannel(row.id)
  ElMessage.success('已删除')
  reload()
}

async function onTest(row: ChannelItem) {
  testingId.value = row.id
  try {
    await testChannel(row.id)
    ElMessage.success('测试消息已发送')
  } finally {
    testingId.value = null
  }
}

async function onToggle(row: ChannelItem, v: boolean) {
  togglingId.value = row.id
  try {
    await updateChannel(row.id, { enabled: v })
    row.enabled = v
    ElMessage.success(v ? '已启用' : '已禁用')
  } finally {
    togglingId.value = null
  }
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
