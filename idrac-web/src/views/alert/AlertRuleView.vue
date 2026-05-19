<template>
  <el-card>
    <div class="toolbar">
      <div style="color: #606266">
        预置规则示例：CPU 温度 &gt; 85℃ 触发"严重"告警；整机健康 = critical 触发"严重"告警。
      </div>
      <div style="flex: 1"></div>
      <el-button @click="reload">刷新</el-button>
      <el-button type="primary" @click="onCreate">新增规则</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe style="margin-top: 16px">
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="名称" min-width="160" />
      <el-table-column label="启用" width="80">
        <template #default="{ row }">
          <el-switch
            :model-value="row.enabled"
            @change="(v: any) => onToggle(row, !!v)"
          />
        </template>
      </el-table-column>
      <el-table-column label="目标" width="120">
        <template #default="{ row }">{{ targetLabel(row.target) }}</template>
      </el-table-column>
      <el-table-column label="条件" min-width="220">
        <template #default="{ row }">
          <span v-if="row.target === 'health'">
            状态 = <b>{{ row.status_eq }}</b>
          </span>
          <span v-else>
            <span v-if="row.sensor_name">{{ row.sensor_name }} </span>
            <b>{{ opSymbol(row.op) }}</b> {{ row.threshold }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="级别" width="90">
        <template #default="{ row }">
          <el-tag :type="severityTag(row.severity)">{{ severityLabel(row.severity) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="brand_filter" label="品牌过滤" width="120" />
      <el-table-column label="操作" width="160">
        <template #default="{ row }">
          <el-button link type="primary" @click="onEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dlg" :title="form.id ? '编辑规则' : '新增规则'" width="640">
      <el-form :model="form" label-width="120px">
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" />
        </el-form-item>
        <el-form-item label="目标">
          <el-select v-model="form.target" style="width: 200px">
            <el-option label="温度（℃）" value="temperature" />
            <el-option label="风扇（RPM）" value="fan" />
            <el-option label="功耗（W）" value="power" />
            <el-option label="整机健康状态" value="health" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.target !== 'health'" label="传感器名称">
          <el-input v-model="form.sensor_name" placeholder="留空匹配所有同类传感器；可填关键字部分" />
        </el-form-item>
        <el-form-item v-if="form.target !== 'health'" label="比较符 / 阈值">
          <el-select v-model="form.op" style="width: 120px; margin-right: 8px">
            <el-option label="&gt;" value="gt" />
            <el-option label="&gt;=" value="gte" />
            <el-option label="&lt;" value="lt" />
            <el-option label="&lt;=" value="lte" />
            <el-option label="=" value="eq" />
            <el-option label="!=" value="ne" />
          </el-select>
          <el-input-number v-model="form.threshold" :step="0.1" />
        </el-form-item>
        <el-form-item v-if="form.target === 'health'" label="匹配状态">
          <el-select v-model="form.status_eq" style="width: 200px">
            <el-option label="critical" value="critical" />
            <el-option label="warning" value="warning" />
          </el-select>
        </el-form-item>
        <el-form-item label="告警级别">
          <el-select v-model="form.severity" style="width: 200px">
            <el-option label="严重 critical" value="critical" />
            <el-option label="警告 warning" value="warning" />
            <el-option label="提示 info" value="info" />
          </el-select>
        </el-form-item>
        <el-form-item label="品牌过滤">
          <el-input v-model="form.brand_filter" placeholder="如 Dell；留空对所有品牌生效" />
        </el-form-item>
        <el-form-item label="标签过滤">
          <el-input v-model="form.tags_filter" placeholder="逗号分隔，需全部命中" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">取消</el-button>
        <el-button type="primary" @click="save">确定</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ruleApi, type AlertRule } from '@/api/rule'
import { severityLabel, severityTag } from '@/utils/format'

const list = ref<AlertRule[]>([])
const loading = ref(false)
const dlg = ref(false)
const form = ref<Partial<AlertRule>>({
  enabled: true, target: 'temperature', op: 'gt', severity: 'warning'
})

async function reload() {
  loading.value = true
  try {
    const res = await ruleApi.list()
    list.value = res.list
  } finally {
    loading.value = false
  }
}

function onCreate() {
  form.value = {
    name: '', enabled: true, target: 'temperature',
    sensor_name: '', op: 'gt', threshold: 80,
    severity: 'warning', brand_filter: '', tags_filter: '', remark: ''
  }
  dlg.value = true
}

function onEdit(row: AlertRule) {
  form.value = { ...row }
  dlg.value = true
}

async function save() {
  if (!form.value.name) {
    ElMessage.warning('请填写规则名称')
    return
  }
  if (form.value.id) {
    await ruleApi.update(form.value.id, form.value)
  } else {
    await ruleApi.create(form.value)
  }
  ElMessage.success('已保存')
  dlg.value = false
  reload()
}

async function onDelete(row: AlertRule) {
  await ElMessageBox.confirm(`确认删除规则 ${row.name}？`, '提示', { type: 'warning' })
  await ruleApi.remove(row.id)
  ElMessage.success('已删除')
  reload()
}

async function onToggle(row: AlertRule, v: boolean) {
  await ruleApi.update(row.id, { ...row, enabled: v })
  row.enabled = v
}

function targetLabel(t: string) {
  return { temperature: '温度', fan: '风扇', power: '功耗', health: '健康状态' }[t] || t
}
function opSymbol(o: string) {
  return { gt: '>', gte: '>=', lt: '<', lte: '<=', eq: '=', ne: '!=' }[o] || o
}

onMounted(reload)
</script>

<style scoped lang="scss">
.toolbar { display: flex; gap: 8px; align-items: center; }
</style>
