<template>
  <el-card>
    <template #header>
      <span>资产生命周期工单</span>
      <el-button v-if="can('lifecycle.write')" type="primary" style="float: right" @click="openCreate">提交工单</el-button>
    </template>
    <el-form :inline="true" class="filter">
      <el-form-item label="状态">
        <el-select v-model="q.status" clearable placeholder="全部" style="width: 130px" @change="load">
          <el-option label="待审批" value="pending" />
          <el-option label="已审批" value="approved" />
          <el-option label="已完成" value="executed" />
          <el-option label="已驳回" value="rejected" />
          <el-option label="已撤销" value="canceled" />
        </el-select>
      </el-form-item>
      <el-form-item label="类型">
        <el-select v-model="q.type" clearable placeholder="全部" style="width: 130px" @change="load">
          <el-option label="上架" value="online" />
          <el-option label="下架" value="offline" />
          <el-option label="维护" value="maintenance" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button @click="load">刷新</el-button>
      </el-form-item>
    </el-form>

    <el-table :data="rows" v-loading="loading" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="server_id" label="服务器ID" width="100" />
      <el-table-column prop="type" label="类型" width="100" />
      <el-table-column prop="status" label="状态" width="100" />
      <el-table-column prop="requester_name" label="申请人" width="100" />
      <el-table-column prop="reason" label="原因" min-width="140" show-overflow-tooltip />
      <el-table-column label="操作" width="260" fixed="right">
        <template #default="{ row }">
          <el-button v-if="can('lifecycle.admin') && row.status === 'pending'" link type="success" @click="doApprove(row)">通过</el-button>
          <el-button v-if="can('lifecycle.admin') && row.status === 'pending'" link type="warning" @click="doReject(row)">驳回</el-button>
          <el-button v-if="can('lifecycle.admin') && row.status === 'approved'" link type="primary" @click="doExecute(row)">执行</el-button>
          <el-button v-if="can('lifecycle.write') && row.status === 'pending'" link @click="doCancel(row)">撤销</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-model:current-page="q.page"
      v-model:page-size="q.size"
      :total="total"
      layout="total, prev, pager, next"
      @current-change="load"
    />

    <el-dialog v-model="dlg" title="提交工单" width="520px" destroy-on-close>
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="服务器 ID" required>
          <el-input-number v-model="createForm.server_id" :min="1" style="width: 100%" />
        </el-form-item>
        <el-form-item label="类型" required>
          <el-select v-model="createForm.type" style="width: 100%">
            <el-option label="上架 online" value="online" />
            <el-option label="下架 offline" value="offline" />
            <el-option label="维护 maintenance" value="maintenance" />
          </el-select>
        </el-form-item>
        <el-form-item label="目标机柜ID"><el-input-number v-model="createForm.target_rack_id" :min="0" style="width: 100%" /></el-form-item>
        <el-form-item label="U 起始"><el-input-number v-model="createForm.target_u_start" :min="0" /></el-form-item>
        <el-form-item label="占 U 高"><el-input-number v-model="createForm.target_u_height" :min="1" /></el-form-item>
        <el-form-item label="原因"><el-input v-model="createForm.reason" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="createForm.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitCreate">提交</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listTickets,
  createTicket,
  approveTicket,
  rejectTicket,
  executeTicket,
  cancelTicket,
  type LifecycleTicket
} from '@/api/lifecycle'
import { can } from '@/utils/permission'

const loading = ref(false)
const saving = ref(false)
const dlg = ref(false)
const rows = ref<LifecycleTicket[]>([])
const total = ref(0)
const q = reactive({ page: 1, size: 20, status: '', type: '' })
const createForm = reactive({
  server_id: 0,
  type: 'offline',
  target_rack_id: 0,
  target_u_start: 0,
  target_u_height: 1,
  reason: '',
  remark: ''
})

async function load() {
  loading.value = true
  try {
    const res = await listTickets({ page: q.page, size: q.size, status: q.status || undefined, type: q.type || undefined })
    rows.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(createForm, {
    server_id: 0,
    type: 'offline',
    target_rack_id: 0,
    target_u_start: 0,
    target_u_height: 1,
    reason: '',
    remark: ''
  })
  dlg.value = true
}

async function submitCreate() {
  if (!createForm.server_id) {
    ElMessage.warning('请填写服务器 ID')
    return
  }
  saving.value = true
  try {
    await createTicket({ ...createForm })
    ElMessage.success('已提交')
    dlg.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function doApprove(row: LifecycleTicket) {
  await approveTicket(row.id)
  ElMessage.success('已审批')
  await load()
}

async function doReject(row: LifecycleTicket) {
  const { value } = await ElMessageBox.prompt('请输入驳回原因', '驳回', {
    inputPlaceholder: '原因',
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  })
  await rejectTicket(row.id, value || '')
  ElMessage.success('已驳回')
  await load()
}

async function doExecute(row: LifecycleTicket) {
  await ElMessageBox.confirm('确认执行该工单？将变更资产状态/机位。', '执行')
  await executeTicket(row.id)
  ElMessage.success('已执行')
  await load()
}

async function doCancel(row: LifecycleTicket) {
  await ElMessageBox.confirm('撤销该工单？', '确认')
  await cancelTicket(row.id)
  ElMessage.success('已撤销')
  await load()
}

onMounted(load)
</script>

<style scoped>
.filter {
  margin-bottom: 12px;
}
</style>
