<template>
  <el-row :gutter="16">
    <el-col :span="12">
      <el-card>
        <template #header>
          <div style="display:flex;align-items:center;justify-content:space-between">
            <span>维保到期预警（{{ daysAhead }} 天内）</span>
            <el-input-number v-model="daysAhead" :min="7" :max="365" size="small" @change="loadExpiring" />
          </div>
        </template>
        <el-empty v-if="!expiring.length" description="暂无即将到期或已过期的服务器" :image-size="60" />
        <el-table v-else :data="expiring" stripe>
          <el-table-column label="主机名" prop="hostname" min-width="160" />
          <el-table-column label="BMC" prop="bmc_ip" />
          <el-table-column label="厂商" prop="vendor" />
          <el-table-column label="到期" width="160">
            <template #default="{ row }">{{ fmtDate(row.warranty_end) }}</template>
          </el-table-column>
          <el-table-column label="剩余天数" width="120">
            <template #default="{ row }">
              <el-tag :type="row.days_left <= 0 ? 'danger' : row.days_left <= 30 ? 'warning' : 'info'">
                {{ row.days_left }} 天
              </el-tag>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </el-col>

    <el-col :span="12">
      <el-card>
        <template #header>
          <div style="display:flex;align-items:center;justify-content:space-between">
            <span>维保合同</span>
            <el-button type="primary" size="small" @click="onCreate">新增维保记录</el-button>
          </div>
        </template>
        <el-table :data="list" stripe v-loading="loading">
          <el-table-column label="主机" min-width="160">
            <template #default="{ row }">服务器#{{ row.server_id }}</template>
          </el-table-column>
          <el-table-column label="厂商" prop="vendor" />
          <el-table-column label="等级" prop="level" />
          <el-table-column label="合同" prop="contract" />
          <el-table-column label="起止" width="200">
            <template #default="{ row }">
              {{ fmtDate(row.start_at) }} ~ {{ fmtDate(row.end_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="140">
            <template #default="{ row }">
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
          @current-change="(v: number) => { page = v; reload() }"
        />
      </el-card>
    </el-col>
  </el-row>

  <el-dialog v-model="dlg" :title="form.id ? '编辑维保' : '新增维保'" width="560">
    <el-form :model="form" label-width="100px">
      <el-form-item label="服务器 ID">
        <el-input-number v-model="form.server_id" :min="1" />
      </el-form-item>
      <el-form-item label="厂商"><el-input v-model="form.vendor" /></el-form-item>
      <el-form-item label="服务等级"><el-input v-model="form.level" placeholder="例如：7x24, NBD" /></el-form-item>
      <el-form-item label="合同号"><el-input v-model="form.contract" /></el-form-item>
      <el-form-item label="生效日期">
        <el-date-picker v-model="form.start_at" type="date" value-format="YYYY-MM-DDTHH:mm:ss[Z]" style="width: 100%" />
      </el-form-item>
      <el-form-item label="到期日期">
        <el-date-picker v-model="form.end_at" type="date" value-format="YYYY-MM-DDTHH:mm:ss[Z]" style="width: 100%" />
      </el-form-item>
      <el-form-item label="成本">
        <el-input-number v-model="form.cost" :min="0" :precision="2" />
      </el-form-item>
      <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dlg = false">取消</el-button>
      <el-button type="primary" @click="save">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { maintApi, type MaintRecord, type ExpiringServer } from '@/api/maint'

const expiring = ref<ExpiringServer[]>([])
const daysAhead = ref(90)

const list = ref<MaintRecord[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(10)
const loading = ref(false)

const dlg = ref(false)
const form = ref<Partial<MaintRecord>>({})

async function loadExpiring() {
  const r = await maintApi.expiring(daysAhead.value)
  expiring.value = r.list
}

async function reload() {
  loading.value = true
  try {
    const r = await maintApi.list(undefined, page.value, size.value)
    list.value = r.list
    total.value = r.total
  } finally {
    loading.value = false
  }
}

function onCreate() {
  form.value = { server_id: undefined, vendor: '', level: '', contract: '', start_at: null, end_at: null, cost: 0, remark: '' }
  dlg.value = true
}
function onEdit(row: MaintRecord) {
  form.value = { ...row }
  dlg.value = true
}
async function save() {
  if (!form.value.server_id) {
    ElMessage.warning('请填写服务器 ID')
    return
  }
  if (form.value.id) {
    await maintApi.update(form.value.id, form.value)
  } else {
    await maintApi.create(form.value)
  }
  ElMessage.success('已保存')
  dlg.value = false
  await Promise.all([reload(), loadExpiring()])
}
async function onDelete(row: MaintRecord) {
  await ElMessageBox.confirm('确认删除？', '提示', { type: 'warning' })
  await maintApi.remove(row.id)
  ElMessage.success('已删除')
  await Promise.all([reload(), loadExpiring()])
}

function fmtDate(v?: string | null) {
  return v ? v.substring(0, 10) : '-'
}

onMounted(async () => {
  await Promise.all([reload(), loadExpiring()])
})
</script>
