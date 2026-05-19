<template>
  <div>
    <el-row :gutter="16">
      <el-col :span="6" v-for="card in cards" :key="card.title">
        <el-card shadow="hover">
          <div class="card">
            <div class="label">{{ card.title }}</div>
            <div class="value" :style="{ color: card.color }">{{ card.value }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="6" v-for="card in alertCards" :key="card.title">
        <el-card shadow="hover">
          <div class="card">
            <div class="label">{{ card.title }}</div>
            <div class="value" :style="{ color: card.color }">{{ card.value }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card style="margin-top: 16px" header="最新告警（Top 10）">
      <el-table :data="latestAlerts" stripe v-loading="loading">
        <el-table-column label="级别" width="90">
          <template #default="{ row }">
            <el-tag :type="severityTag(row.severity)">{{ severityLabel(row.severity) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="标题" min-width="220">
          <template #default="{ row }">
            <div style="font-weight: 500">{{ row.title }}</div>
            <div style="color: #909399; font-size: 12px">{{ row.bmc_ip }} {{ row.hostname }}</div>
          </template>
        </el-table-column>
        <el-table-column label="最近时间" width="180">
          <template #default="{ row }">{{ fmtTime(row.last_at) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'firing' ? 'danger' : row.status === 'acked' ? 'warning' : 'success'">
              {{ row.status === 'firing' ? '触发中' : row.status === 'acked' ? '已确认' : '已解除' }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { statsServer } from '@/api/server'
import { statsAlert, listAlerts, type AlertItem } from '@/api/alert'
import { fmtTime, severityLabel, severityTag } from '@/utils/format'

const cards = ref([
  { title: '纳管服务器', value: 0, color: '#409EFF' },
  { title: '在线', value: 0, color: '#67C23A' },
  { title: '异常', value: 0, color: '#F56C6C' },
  { title: '健康警告', value: 0, color: '#E6A23C' }
])
const alertCards = ref([
  { title: '触发中告警', value: 0, color: '#F56C6C' },
  { title: '其中严重', value: 0, color: '#F56C6C' },
  { title: '其中警告', value: 0, color: '#E6A23C' },
  { title: '今日新增', value: 0, color: '#409EFF' }
])
const latestAlerts = ref<AlertItem[]>([])
const loading = ref(false)

async function reload() {
  loading.value = true
  try {
    const [s, a, l] = await Promise.all([
      statsServer(),
      statsAlert(),
      listAlerts({ page: 1, size: 10 })
    ])
    cards.value[0].value = s.total
    cards.value[1].value = s.online
    cards.value[2].value = s.offline
    cards.value[3].value = s.warning + s.critical
    alertCards.value[0].value = a.firing
    alertCards.value[1].value = a.critical
    alertCards.value[2].value = a.warning
    alertCards.value[3].value = a.today
    latestAlerts.value = l.list
  } finally {
    loading.value = false
  }
}

onMounted(reload)
</script>

<style scoped lang="scss">
.card {
  text-align: center;
  padding: 8px 0;
  .label {
    color: #909399;
    font-size: 14px;
    margin-bottom: 8px;
  }
  .value {
    font-size: 28px;
    font-weight: 600;
  }
}
</style>
