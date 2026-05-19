<template>
  <el-card>
    <template #header>
      <span>SSO（LDAP / OIDC）</span>
      <el-button type="primary" style="float: right" @click="openEdit()">新增</el-button>
    </template>
    <el-table :data="rows" v-loading="loading" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="名称" min-width="120" />
      <el-table-column prop="type" label="类型" width="90" />
      <el-table-column prop="enabled" label="启用" width="80">
        <template #default="{ row }">{{ row.enabled ? '是' : '否' }}</template>
      </el-table-column>
      <el-table-column prop="default_role" label="默认角色" width="120" />
      <el-table-column prop="default_tenant_id" label="默认租户ID" width="110" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dlg" :title="form.id ? '编辑 SSO' : '新增 SSO'" width="640px" destroy-on-close>
      <el-form :model="form" label-width="120px">
        <el-form-item label="名称" required><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="类型" required>
          <el-select v-model="form.type" style="width: 100%">
            <el-option label="LDAP" value="ldap" />
            <el-option label="OIDC" value="oidc" />
          </el-select>
        </el-form-item>
        <el-form-item label="启用"><el-switch v-model="form.enabled" /></el-form-item>
        <el-form-item label="默认角色">
          <el-select v-model="form.default_role" style="width: 100%">
            <el-option label="viewer" value="viewer" />
            <el-option label="operator" value="operator" />
            <el-option label="ops_admin" value="ops_admin" />
            <el-option label="auditor" value="auditor" />
          </el-select>
        </el-form-item>
        <el-form-item label="默认租户ID"><el-input-number v-model="form.default_tenant_id" :min="0" /></el-form-item>
        <el-form-item label="配置 JSON" required>
          <el-input v-model="form.config" type="textarea" :rows="12" placeholder="LDAP/OIDC 连接参数 JSON" />
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" /></el-form-item>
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
import {
  listProviders,
  createProvider,
  updateProvider,
  deleteProvider,
  type SSOProvider
} from '@/api/sso'

const loading = ref(false)
const saving = ref(false)
const dlg = ref(false)
const rows = ref<SSOProvider[]>([])
const form = reactive<Partial<SSOProvider>>({
  name: '',
  type: 'ldap',
  enabled: true,
  default_role: 'viewer',
  default_tenant_id: 0,
  config: '{}',
  remark: ''
})

async function load() {
  loading.value = true
  try {
    const res = await listProviders()
    rows.value = res.list || []
  } finally {
    loading.value = false
  }
}

function openEdit(row?: SSOProvider) {
  if (row) {
    Object.assign(form, JSON.parse(JSON.stringify(row)))
  } else {
    Object.assign(form, {
      id: undefined,
      name: '',
      type: 'ldap',
      enabled: true,
      default_role: 'viewer',
      default_tenant_id: 0,
      config: '{\n  \n}',
      remark: ''
    })
  }
  dlg.value = true
}

async function onSave() {
  saving.value = true
  try {
    const payload: Partial<SSOProvider> = { ...form }
    if (!form.id) delete (payload as { id?: number }).id
    if (form.id) {
      await updateProvider(form.id, payload)
    } else {
      await createProvider(payload)
    }
    ElMessage.success('已保存')
    dlg.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: SSOProvider) {
  await ElMessageBox.confirm(`删除「${row.name}」？`, '确认')
  await deleteProvider(row.id)
  ElMessage.success('已删除')
  await load()
}

onMounted(load)
</script>
