<template>
  <el-card>
    <div class="toolbar">
      <el-input
        v-model="keyword"
        placeholder="搜索 主机名/SN/BMC IP/资产编号"
        clearable
        style="width: 320px"
        @keyup.enter="reload"
        @clear="reload"
      />
      <el-select v-model="connFilter" placeholder="连通性" clearable style="width: 130px" @change="reload">
        <el-option label="在线" value="ok" />
        <el-option label="异常" value="fail" />
        <el-option label="检测中" value="testing" />
        <el-option label="未检测" value="unknown" />
      </el-select>
      <el-select v-model="healthFilter" placeholder="健康" clearable style="width: 130px" @change="reload">
        <el-option label="正常" value="ok" />
        <el-option label="警告" value="warning" />
        <el-option label="严重" value="critical" />
        <el-option label="未知" value="unknown" />
      </el-select>
      <div style="flex: 1"></div>
      <el-button @click="reload">刷新</el-button>
      <el-button v-if="can('report.read')" @click="onExport">导出 Excel</el-button>
      <el-button v-if="can('server.admin')" @click="onImport">批量导入</el-button>
      <el-button v-if="can('server.write')" type="primary" @click="onCreate">新增</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe style="margin-top: 16px">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column label="主机名 / BMC" min-width="180">
        <template #default="{ row }">
          <div>{{ row.hostname || '-' }}</div>
          <div style="color: #909399; font-size: 12px">{{ row.bmc_ip }}:{{ row.bmc_port }}</div>
        </template>
      </el-table-column>
      <el-table-column label="品牌/型号" min-width="160">
        <template #default="{ row }">
          <div>{{ row.brand || '-' }}</div>
          <div style="color: #909399; font-size: 12px">{{ row.model || '-' }}</div>
        </template>
      </el-table-column>
      <el-table-column prop="sn" label="序列号" min-width="140" />
      <el-table-column prop="bmc_protocol" label="协议" width="90" />
      <el-table-column label="连通性" width="140">
        <template #default="{ row }">
          <el-tooltip
            v-if="row.conn_status === 'fail' && row.conn_error"
            :content="row.conn_error"
            placement="top"
          >
            <el-tag :type="connStatusTag(row.conn_status)">
              {{ connStatusLabel(row.conn_status) }}
            </el-tag>
          </el-tooltip>
          <el-tag v-else :type="connStatusTag(row.conn_status)">
            {{ connStatusLabel(row.conn_status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="健康" width="90">
        <template #default="{ row }">
          <el-tag :type="healthTag(row.health)">{{ healthLabel(row.health) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="最近检测" width="160">
        <template #default="{ row }">{{ fmtTime(row.conn_checked_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="300" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="can('server.write')"
            link type="primary"
            :loading="checkingId === row.id"
            @click="onCheck(row)"
          >
            检测连通
          </el-button>
          <el-dropdown
            v-if="can('server.write')"
            trigger="click"
            @command="(c) => onPower(row, c)"
          >
            <el-button link type="warning">电源 <el-icon><ArrowDown /></el-icon></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="on">开机</el-dropdown-item>
                <el-dropdown-item command="graceful_off">优雅关机</el-dropdown-item>
                <el-dropdown-item command="off">强制关机</el-dropdown-item>
                <el-dropdown-item command="reboot">重启</el-dropdown-item>
                <el-dropdown-item command="force_restart">强制重启</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <el-button link type="primary" @click="$router.push(`/servers/${row.id}`)">详情</el-button>
          <el-button v-if="can('server.write')" link type="primary" @click="onEdit(row)">编辑</el-button>
          <el-button v-if="can('server.write')" link type="danger" @click="onDelete(row)">删除</el-button>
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

    <ServerFormDialog
      v-model="dialogVisible"
      :editing="editing"
      @saved="onSaved"
    />

    <el-dialog v-model="importVisible" title="批量导入服务器" width="640">
      <div class="import-doc">
        <p style="margin-top:0">
          支持的表头字段（不区分大小写、中英文兼容）：
        </p>
        <ul style="margin:0;padding-left:18px;color:#606266;line-height:1.8">
          <li><b>必填</b>：<code>bmc_ip</code>、<code>username</code>、<code>password</code></li>
          <li><b>BMC</b>：<code>bmc_port</code>、<code>protocol</code>（auto / redfish / ipmi）</li>
          <li><b>基础</b>：<code>hostname</code>、<code>brand</code>、<code>model</code>、<code>tags</code>、<code>remark</code></li>
          <li>
            <b>3D 位置</b>：<code>datacenter</code>、<code>room</code>、<code>rack</code>、<code>u_start</code>、<code>u_height</code>、<code>u_position</code>（文本备注）<br />
            <span style="color:#909399">若 DC/机房/机柜 不存在会自动创建（机柜默认 42U）。</span>
          </li>
        </ul>
        <div style="margin:8px 0">
          <el-link type="primary" underline="never" @click="downloadTemplate">
            <el-icon style="vertical-align:middle"><Download /></el-icon>
            下载导入模板（含示例）
          </el-link>
        </div>
      </div>
      <el-upload
        drag
        :auto-upload="false"
        :on-change="onFileChange"
        :show-file-list="true"
        :limit="1"
        accept=".xlsx,.xls"
      >
        <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
        <div class="el-upload__text">将文件拖到此处或<em>点击选择</em></div>
      </el-upload>
      <template #footer>
        <el-button @click="importVisible = false">取消</el-button>
        <el-button type="primary" :loading="importing" :disabled="!importFile" @click="doImport">
          开始导入
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importResultVisible" title="导入结果" width="640">
      <p>
        总行数：<b>{{ importResult?.total }}</b> ，
        成功：<b style="color: #67c23a">{{ importResult?.success }}</b> ，
        失败：<b style="color: #f56c6c">{{ importResult?.failed }}</b>
      </p>
      <p v-if="(importResult?.success ?? 0) > 0" style="color: #909399">
        导入成功的服务器已自动加入"连通性检查"队列，可稍后刷新查看状态。
      </p>
      <el-table v-if="(importResult?.failures?.length ?? 0) > 0" :data="importResult?.failures" border>
        <el-table-column prop="row" label="行" width="60" />
        <el-table-column prop="bmc_ip" label="BMC IP" width="160" />
        <el-table-column prop="error" label="失败原因" />
      </el-table>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { UploadFile } from 'element-plus'
import { UploadFilled, ArrowDown, Download } from '@element-plus/icons-vue'
import axios from 'axios'
import {
  listServers,
  deleteServer,
  checkConn,
  powerControl,
  importServers,
  type ServerItem,
  type ImportResult
} from '@/api/server'
import {
  fmtTime,
  connStatusLabel,
  connStatusTag,
  healthLabel,
  healthTag
} from '@/utils/format'
import { can } from '@/utils/permission'
import ServerFormDialog from './ServerFormDialog.vue'

const list = ref<ServerItem[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(20)
const keyword = ref('')
const connFilter = ref('')
const healthFilter = ref('')
const loading = ref(false)
const checkingId = ref<number | null>(null)

async function reload() {
  loading.value = true
  try {
    const data = await listServers({
      page: page.value,
      size: size.value,
      keyword: keyword.value || undefined,
      conn_status: connFilter.value || undefined,
      health: healthFilter.value || undefined
    })
    list.value = data.list
    total.value = data.total
  } finally {
    loading.value = false
  }
}

const dialogVisible = ref(false)
const editing = ref<ServerItem | null>(null)

function onCreate() {
  editing.value = null
  dialogVisible.value = true
}

function onEdit(row: ServerItem) {
  editing.value = row
  dialogVisible.value = true
}

function onSaved() {
  dialogVisible.value = false
  reload()
}

async function onDelete(row: ServerItem) {
  await ElMessageBox.confirm(`确认删除服务器 ${row.bmc_ip}？`, '提示', { type: 'warning' })
  await deleteServer(row.id)
  ElMessage.success('已删除')
  reload()
}

async function onCheck(row: ServerItem) {
  checkingId.value = row.id
  try {
    const res = await checkConn(row.id)
    if (res.error) {
      ElMessage.error('检测失败：' + res.error)
    } else if (res.authed) {
      ElMessage.success(`检测成功，协议：${res.protocol}，厂商：${res.manufacturer || '-'}`)
    } else {
      ElMessage.warning(`端口可达，但未取得完整信息（协议：${res.protocol || '-'}）`)
    }
    reload()
  } finally {
    checkingId.value = null
  }
}

async function onPower(row: ServerItem, action: string) {
  const labels: Record<string, string> = {
    on: '开机',
    off: '强制关机',
    graceful_off: '优雅关机',
    reboot: '重启',
    force_restart: '强制重启'
  }
  await ElMessageBox.confirm(
    h('div', null, [
      h('p', null, `确认对 ${row.bmc_ip} 执行【${labels[action] || action}】？`),
      h('p', { style: 'color:#f56c6c' }, '该操作不可撤销，请谨慎。')
    ]),
    '电源操作确认',
    { type: 'warning' }
  )
  await powerControl(row.id, action)
  ElMessage.success('已下发')
}

// 导入
const importVisible = ref(false)
const importing = ref(false)
const importFile = ref<File | null>(null)
const importResult = ref<ImportResult | null>(null)
const importResultVisible = ref(false)

function onImport() {
  importFile.value = null
  importVisible.value = true
}

async function downloadTemplate() {
  await downloadFile('/api/v1/servers/import-template', 'servers_template.xlsx')
}

async function onExport() {
  await downloadFile('/api/v1/reports/servers', `servers_${dateStr()}.xlsx`)
  ElMessage.success('导出完成')
}

function dateStr() {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}`
}

async function downloadFile(url: string, filename: string) {
  const token = localStorage.getItem('access_token')
  const resp = await axios.get(url, {
    responseType: 'blob',
    headers: token ? { Authorization: `Bearer ${token}` } : {}
  })
  const blob = new Blob([resp.data], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
  })
  const objUrl = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = objUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(objUrl)
}

function onFileChange(uploadFile: UploadFile) {
  importFile.value = uploadFile.raw ?? null
}

async function doImport() {
  if (!importFile.value) return
  importing.value = true
  try {
    const res = await importServers(importFile.value)
    importResult.value = res
    importVisible.value = false
    importResultVisible.value = true
    reload()
  } finally {
    importing.value = false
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
