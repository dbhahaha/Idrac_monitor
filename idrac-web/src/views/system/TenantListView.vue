<template>
  <el-card>
    <template #header>
      <span>租户管理</span>
      <el-button type="primary" style="float: right" @click="openEdit()">新增租户</el-button>
    </template>
    <el-table :data="rows" v-loading="loading" border stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column prop="code" label="编码" width="120" />
      <el-table-column prop="status" label="状态" width="90">
        <template #default="{ row }">{{ row.status === 1 ? '启用' : '禁用' }}</template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
      <el-table-column label="操作" width="140" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dlg" :title="form.id ? '编辑租户' : '新增租户'" width="480px">
      <el-form :model="form" label-width="88px">
        <el-form-item label="名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="form.code" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="onSave">保存</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listTenants, createTenant, updateTenant, deleteTenant, type Tenant } from '@/api/tenant'

const loading = ref(false)
const saving = ref(false)
const dlg = ref(false)
const rows = ref<Tenant[]>([])
const form = reactive<Partial<Tenant>>({ name: '', code: '', status: 1, remark: '' })

async function load() {
  loading.value = true
  try {
    const res = await listTenants()
    rows.value = res.list || []
  } finally {
    loading.value = false
  }
}

function openEdit(row?: Tenant) {
  if (row) Object.assign(form, row)
  else Object.assign(form, { id: undefined, name: '', code: '', status: 1, remark: '' })
  dlg.value = true
}

async function onSave() {
  saving.value = true
  try {
    if (form.id) await updateTenant(form.id, form)
    else await createTenant(form)
    ElMessage.success('已保存')
    dlg.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: Tenant) {
  await ElMessageBox.confirm(`删除租户「${row.name}」？`, '确认')
  await deleteTenant(row.id)
  ElMessage.success('已删除')
  await load()
}

onMounted(load)
</script>
