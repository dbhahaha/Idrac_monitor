<template>
  <el-dialog
    :model-value="modelValue"
    :title="editing ? '编辑服务器' : '新增服务器'"
    width="640"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="onOpen"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
      <el-form-item label="BMC IP" prop="bmc_ip">
        <el-input v-model="form.bmc_ip" :disabled="!!editing" placeholder="例如 10.0.0.10" />
      </el-form-item>
      <el-form-item label="端口" prop="bmc_port">
        <el-input-number v-model="form.bmc_port" :min="1" :max="65535" />
        <span style="margin-left: 8px; color: #909399">默认 443（Redfish）或 623（IPMI）</span>
      </el-form-item>
      <el-form-item label="协议" prop="bmc_protocol">
        <el-select v-model="form.bmc_protocol" style="width: 200px">
          <el-option label="自动（Redfish 优先 / IPMI 兜底）" value="auto" />
          <el-option label="Redfish" value="redfish" />
          <el-option label="IPMI" value="ipmi" />
        </el-select>
      </el-form-item>
      <el-form-item label="账号" prop="username">
        <el-input v-model="form.username" placeholder="BMC 账号" />
      </el-form-item>
      <el-form-item :label="editing ? '密码' : '密码'" :prop="editing ? '' : 'password'">
        <el-input
          v-model="form.password"
          type="password"
          show-password
          :placeholder="editing ? '留空则保持原密码不变' : 'BMC 密码'"
        />
      </el-form-item>
      <el-divider content-position="left">主机信息（可选）</el-divider>
      <el-form-item label="主机名">
        <el-input v-model="form.hostname" />
      </el-form-item>
      <el-form-item label="品牌">
        <el-select v-model="form.brand" filterable allow-create clearable style="width: 200px">
          <el-option v-for="b in brands" :key="b" :label="b" :value="b" />
        </el-select>
      </el-form-item>
      <el-form-item label="型号">
        <el-input v-model="form.model" />
      </el-form-item>
      <el-form-item label="机房 / 机柜 / U位">
        <el-input v-model="form.datacenter" style="width: 30%" placeholder="数据中心(文本)" />
        <el-input v-model="form.room" style="width: 20%; margin-left: 8px" placeholder="机房(文本)" />
        <el-input v-model="form.rack" style="width: 20%; margin-left: 8px" placeholder="机柜(文本)" />
        <el-input v-model="form.u_position" style="width: 20%; margin-left: 8px" placeholder="U位(文本)" />
      </el-form-item>
      <el-form-item label="3D 定位">
        <el-select v-model="form.rack_id" placeholder="选择机柜（结构化）" clearable filterable style="width: 50%">
          <el-option v-for="r in rackOptions" :key="r.id" :label="r.name" :value="r.id" />
        </el-select>
        <el-input-number v-model="form.u_start" :min="0" :max="60" style="width: 23%; margin-left: 8px" placeholder="起始U" />
        <el-input-number v-model="form.u_height" :min="1" :max="10" style="width: 23%; margin-left: 8px" placeholder="占用U" />
      </el-form-item>
      <el-form-item label="标签">
        <el-input v-model="form.tags" placeholder="逗号分隔" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="form.remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :loading="submitting" @click="onSubmit">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { createServer, updateServer, type ServerItem } from '@/api/server'
import { dcApi, type Rack } from '@/api/dc'

const rackOptions = ref<Rack[]>([])

const props = defineProps<{
  modelValue: boolean
  editing: ServerItem | null
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'saved'): void
}>()

const brands = ['Dell', 'HPE', 'Huawei', 'Lenovo', 'Inspur', 'Supermicro', 'H3C', 'Sugon']

const formRef = ref<FormInstance>()
const submitting = ref(false)
const form = reactive({
  bmc_ip: '',
  bmc_port: 443,
  bmc_protocol: 'auto',
  username: '',
  password: '',
  hostname: '',
  brand: '',
  model: '',
  datacenter: '',
  room: '',
  rack: '',
  u_position: '',
  tags: '',
  remark: '',
  rack_id: undefined as number | undefined,
  u_start: 0,
  u_height: 1
})
const rules: FormRules = {
  bmc_ip: [{ required: true, message: '请输入 BMC IP', trigger: 'blur' }],
  username: [{ required: true, message: '请输入账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

function reset() {
  Object.assign(form, {
    bmc_ip: '',
    bmc_port: 443,
    bmc_protocol: 'auto',
    username: '',
    password: '',
    hostname: '',
    brand: '',
    model: '',
    datacenter: '',
    room: '',
    rack: '',
    u_position: '',
    tags: '',
    remark: '',
    rack_id: undefined,
    u_start: 0,
    u_height: 1
  })
}

onMounted(async () => {
  try {
    const r = await dcApi.listRack()
    rackOptions.value = r.list
  } catch {
    /* ignore */
  }
})

function onOpen() {
  if (props.editing) {
    const e = props.editing
    Object.assign(form, {
      bmc_ip: e.bmc_ip,
      bmc_port: e.bmc_port,
      bmc_protocol: e.bmc_protocol,
      username: e.bmc_username,
      password: '',
      hostname: e.hostname,
      brand: e.brand,
      model: e.model,
      datacenter: e.datacenter,
      room: e.room,
      rack: e.rack,
      u_position: e.u_position,
      tags: e.tags,
      remark: e.remark,
      rack_id: (e as any).rack_id || undefined,
      u_start: (e as any).u_start || 0,
      u_height: (e as any).u_height || 1
    })
  } else {
    reset()
  }
}

watch(
  () => props.modelValue,
  (v) => {
    if (v) onOpen()
  }
)

async function onSubmit() {
  if (!formRef.value) return
  const ok = await formRef.value.validate().catch(() => false)
  if (!ok) return
  submitting.value = true
  try {
    if (props.editing) {
      await updateServer(props.editing.id, {
        bmc_port: form.bmc_port,
        bmc_protocol: form.bmc_protocol,
        username: form.username,
        password: form.password || undefined,
        hostname: form.hostname,
        brand: form.brand,
        model: form.model,
        datacenter: form.datacenter,
        room: form.room,
        rack: form.rack,
        u_position: form.u_position,
        tags: form.tags,
        remark: form.remark,
        rack_id: form.rack_id,
        u_start: form.u_start,
        u_height: form.u_height
      } as any)
      ElMessage.success('已保存')
    } else {
      await createServer({
        bmc_ip: form.bmc_ip,
        bmc_port: form.bmc_port,
        bmc_protocol: form.bmc_protocol,
        username: form.username,
        password: form.password,
        hostname: form.hostname,
        brand: form.brand,
        model: form.model,
        datacenter: form.datacenter,
        room: form.room,
        rack: form.rack,
        u_position: form.u_position,
        tags: form.tags,
        remark: form.remark,
        rack_id: form.rack_id,
        u_start: form.u_start,
        u_height: form.u_height
      } as any)
      ElMessage.success('创建成功，已加入连通性检查队列')
    }
    emit('saved')
  } catch {
    /* 错误提示由 axios 拦截器统一弹出 */
  } finally {
    submitting.value = false
  }
}
</script>
