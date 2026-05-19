<template>
  <el-dialog
    :model-value="modelValue"
    title="机房机柜管理"
    width="900"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="reload"
  >
    <div class="topo-bar">
      <el-button size="small" @click="onExportTopo">导出拓扑(JSON)</el-button>
      <el-upload
        :auto-upload="false"
        :show-file-list="false"
        :on-change="onImportFileChange"
        accept=".json"
      >
        <el-button size="small">导入拓扑(JSON)</el-button>
      </el-upload>
      <span style="color:#909399;font-size:12px">服务器按 BMC IP 匹配；DC/机房/机柜按名称去重，不存在则创建</span>
    </div>
    <el-tabs v-model="tab">
      <el-tab-pane label="数据中心" name="dc">
        <div class="row-actions">
          <el-button type="primary" size="small" @click="dcForm = { name: '', code: '', region: '', remark: '' }; dcDlg = true">
            新增数据中心
          </el-button>
        </div>
        <el-table :data="dcs" stripe>
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="name" label="名称" />
          <el-table-column prop="code" label="编码" />
          <el-table-column prop="region" label="区域" />
          <el-table-column label="操作" width="180">
            <template #default="{ row }">
              <el-button link type="primary" @click="dcForm = { ...row }; dcDlg = true">编辑</el-button>
              <el-button link type="danger" @click="delDC(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="机房" name="room">
        <div class="row-actions">
          <el-select v-model="filterDC" placeholder="按数据中心筛选" clearable style="width: 200px" @change="loadRooms">
            <el-option v-for="d in dcs" :key="d.id" :label="d.name" :value="d.id" />
          </el-select>
          <el-button type="primary" size="small" @click="newRoom">新增机房</el-button>
        </div>
        <el-table :data="rooms" stripe>
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column label="所属 DC">
            <template #default="{ row }">{{ dcName(row.dc_id) }}</template>
          </el-table-column>
          <el-table-column prop="name" label="名称" />
          <el-table-column prop="code" label="编码" />
          <el-table-column label="操作" width="180">
            <template #default="{ row }">
              <el-button link type="primary" @click="roomForm = { ...row }; roomDlg = true">编辑</el-button>
              <el-button link type="danger" @click="delRoom(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="机柜" name="rack">
        <div class="row-actions">
          <el-select v-model="filterRoom" placeholder="按机房筛选" clearable style="width: 200px" @change="loadRacks">
            <el-option v-for="r in rooms" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
          <el-button type="primary" size="small" @click="newRack">新增机柜</el-button>
          <span style="color:#909399;font-size:12px">行列编号用于 3D 视图中机柜的排列位置</span>
        </div>
        <el-table :data="racks" stripe>
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column label="所属机房">
            <template #default="{ row }">{{ roomName(row.room_id) }}</template>
          </el-table-column>
          <el-table-column prop="name" label="名称" />
          <el-table-column prop="unit_count" label="U 数" width="80" />
          <el-table-column label="行/列" width="100">
            <template #default="{ row }">R{{ row.row_idx }} / C{{ row.col_idx }}</template>
          </el-table-column>
          <el-table-column label="操作" width="180">
            <template #default="{ row }">
              <el-button link type="primary" @click="rackForm = { ...row }; rackDlg = true">编辑</el-button>
              <el-button link type="danger" @click="delRack(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <!-- DC 对话框 -->
    <el-dialog v-model="dcDlg" :title="dcForm.id ? '编辑数据中心' : '新增数据中心'" width="480">
      <el-form label-width="80px">
        <el-form-item label="名称"><el-input v-model="dcForm.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="dcForm.code" /></el-form-item>
        <el-form-item label="区域"><el-input v-model="dcForm.region" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="dcForm.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dcDlg = false">取消</el-button>
        <el-button type="primary" @click="saveDC">确定</el-button>
      </template>
    </el-dialog>

    <!-- Room 对话框 -->
    <el-dialog v-model="roomDlg" :title="roomForm.id ? '编辑机房' : '新增机房'" width="480">
      <el-form label-width="80px">
        <el-form-item label="所属 DC">
          <el-select v-model="roomForm.dc_id" style="width: 100%">
            <el-option v-for="d in dcs" :key="d.id" :label="d.name" :value="d.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="名称"><el-input v-model="roomForm.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="roomForm.code" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="roomForm.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roomDlg = false">取消</el-button>
        <el-button type="primary" @click="saveRoom">确定</el-button>
      </template>
    </el-dialog>

    <!-- Rack 对话框 -->
    <el-dialog v-model="rackDlg" :title="rackForm.id ? '编辑机柜' : '新增机柜'" width="520">
      <el-form label-width="100px">
        <el-form-item label="所属机房">
          <el-select v-model="rackForm.room_id" style="width: 100%">
            <el-option v-for="r in rooms" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="名称"><el-input v-model="rackForm.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="rackForm.code" /></el-form-item>
        <el-form-item label="U 数"><el-input-number v-model="rackForm.unit_count" :min="1" :max="60" /></el-form-item>
        <el-form-item label="行编号 row_idx">
          <el-input-number v-model="rackForm.row_idx" :min="0" />
        </el-form-item>
        <el-form-item label="列编号 col_idx">
          <el-input-number v-model="rackForm.col_idx" :min="0" />
        </el-form-item>
        <el-form-item label="门朝向">
          <el-radio-group v-model="rackForm.rotation">
            <el-radio-button :value="0">朝前 (0°)</el-radio-button>
            <el-radio-button :value="90">朝右 (90°)</el-radio-button>
            <el-radio-button :value="180">朝后 (180°)</el-radio-button>
            <el-radio-button :value="270">朝左 (270°)</el-radio-button>
          </el-radio-group>
          <div class="form-hint">用于 3D 视图机柜玻璃门朝向，可排冷热通道对开</div>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="rackForm.remark" type="textarea" :rows="2" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rackDlg = false">取消</el-button>
        <el-button type="primary" @click="saveRack">确定</el-button>
      </template>
    </el-dialog>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'
import { dcApi, type DC, type Room, type Rack } from '@/api/dc'

const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'changed'): void
}>()

const tab = ref('dc')
const dcs = ref<DC[]>([])
const rooms = ref<Room[]>([])
const racks = ref<Rack[]>([])
const filterDC = ref<number | undefined>()
const filterRoom = ref<number | undefined>()

const dcDlg = ref(false)
const dcForm = ref<Partial<DC>>({ name: '', code: '', region: '', remark: '' })
const roomDlg = ref(false)
const roomForm = ref<Partial<Room>>({})
const rackDlg = ref(false)
const rackForm = ref<Partial<Rack>>({})

function dcName(id: number) {
  return dcs.value.find((d) => d.id === id)?.name || '-'
}
function roomName(id: number) {
  return rooms.value.find((r) => r.id === id)?.name || '-'
}

async function reload() {
  const dcRes = await dcApi.listDC()
  dcs.value = dcRes.list
  const roomRes = await dcApi.listRoom()
  rooms.value = roomRes.list
  loadRacks()
}

async function onExportTopo() {
  const token = localStorage.getItem('access_token')
  const resp = await axios.get('/api/v1/topology-export', {
    responseType: 'blob',
    headers: token ? { Authorization: `Bearer ${token}` } : {}
  })
  const blob = new Blob([resp.data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  a.download = `topology_${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}.json`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  ElMessage.success('已导出')
}

async function onImportFileChange(file: any) {
  if (!file?.raw) return
  try {
    const text = await file.raw.text()
    const data = JSON.parse(text)
    await ElMessageBox.confirm(
      '将基于该 JSON 创建/补全 DC/机房/机柜，并按 BMC IP 绑定服务器到 U 位。继续？',
      '导入拓扑',
      { type: 'warning' }
    )
    const res = await dcApi.importTopology(data)
    ElMessage.success(
      `导入完成：新增 ${res.dc_created} 个 DC，${res.room_created} 个机房，${res.rack_created} 个机柜，绑定 ${res.server_bound} 台服务器，未匹配 ${res.server_missed} 台`
    )
    await reload()
    emit('changed')
  } catch (e: any) {
    if (e?.message) ElMessage.error('导入失败：' + e.message)
  }
}

async function loadRooms() {
  const r = await dcApi.listRoom(filterDC.value)
  rooms.value = r.list
}
async function loadRacks() {
  const r = await dcApi.listRack(filterRoom.value)
  racks.value = r.list
}

async function saveDC() {
  if (dcForm.value.id) {
    await dcApi.updateDC(dcForm.value.id, dcForm.value)
  } else {
    await dcApi.createDC(dcForm.value)
  }
  ElMessage.success('已保存')
  dcDlg.value = false
  await reload()
  emit('changed')
}
async function delDC(row: DC) {
  await ElMessageBox.confirm(`确认删除数据中心 ${row.name}？`, '提示', { type: 'warning' })
  await dcApi.deleteDC(row.id)
  ElMessage.success('已删除')
  await reload()
  emit('changed')
}

function newRoom() {
  roomForm.value = { dc_id: filterDC.value || dcs.value[0]?.id, name: '', code: '', remark: '' }
  roomDlg.value = true
}
async function saveRoom() {
  if (!roomForm.value.dc_id) {
    ElMessage.warning('请选择所属数据中心')
    return
  }
  if (roomForm.value.id) {
    await dcApi.updateRoom(roomForm.value.id, roomForm.value)
  } else {
    await dcApi.createRoom(roomForm.value)
  }
  ElMessage.success('已保存')
  roomDlg.value = false
  await reload()
  emit('changed')
}
async function delRoom(row: Room) {
  await ElMessageBox.confirm(`确认删除机房 ${row.name}？`, '提示', { type: 'warning' })
  await dcApi.deleteRoom(row.id)
  ElMessage.success('已删除')
  await reload()
  emit('changed')
}

/** 计算指定机房下的下一个可用 (row_idx, col_idx)：
 *  - 默认行 0，列取同行最大 col + 1
 *  - 若 racks.value 当前未加载该机房的数据，则只能基于已有数据推算
 */
function nextRackPosition(roomId?: number): { row_idx: number; col_idx: number } {
  if (!roomId) return { row_idx: 0, col_idx: 0 }
  const sameRoom = racks.value.filter((r) => r.room_id === roomId)
  if (sameRoom.length === 0) return { row_idx: 0, col_idx: 0 }
  const row = 0
  const maxCol = sameRoom
    .filter((r) => (r.row_idx ?? 0) === row)
    .reduce((m, r) => Math.max(m, r.col_idx ?? 0), -1)
  return { row_idx: row, col_idx: maxCol + 1 }
}

function newRack() {
  const roomId = filterRoom.value || rooms.value[0]?.id
  const pos = nextRackPosition(roomId)
  rackForm.value = {
    room_id: roomId,
    name: '',
    code: '',
    unit_count: 42,
    row_idx: pos.row_idx,
    col_idx: pos.col_idx,
    rotation: 0,
    remark: ''
  }
  rackDlg.value = true
}
async function saveRack() {
  if (!rackForm.value.room_id) {
    ElMessage.warning('请选择所属机房')
    return
  }
  const row = rackForm.value.row_idx ?? 0
  const col = rackForm.value.col_idx ?? 0
  const conflict = racks.value.find(
    (r) =>
      r.room_id === rackForm.value.room_id &&
      r.id !== rackForm.value.id &&
      (r.row_idx ?? 0) === row &&
      (r.col_idx ?? 0) === col
  )
  if (conflict) {
    try {
      await ElMessageBox.confirm(
        `位置 R${row} / C${col} 已被机柜「${conflict.name}」占用，3D 视图会自动错开显示。确认仍要保存吗？`,
        '位置重复',
        { type: 'warning' }
      )
    } catch {
      return
    }
  }
  if (rackForm.value.id) {
    await dcApi.updateRack(rackForm.value.id, rackForm.value)
  } else {
    await dcApi.createRack(rackForm.value)
  }
  ElMessage.success('已保存')
  rackDlg.value = false
  await reload()
  emit('changed')
}
async function delRack(row: Rack) {
  await ElMessageBox.confirm(`确认删除机柜 ${row.name}？`, '提示', { type: 'warning' })
  await dcApi.deleteRack(row.id)
  ElMessage.success('已删除')
  await reload()
  emit('changed')
}
</script>

<style scoped lang="scss">
.row-actions {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  align-items: center;
}
.topo-bar {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 12px;
  padding: 8px 12px;
  background: #f5f7fa;
  border-radius: 4px;
}
.form-hint {
  margin-top: 6px;
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}
</style>
