<template>
  <el-card>
    <div class="toolbar">
      <el-select v-model="dcID" placeholder="数据中心" style="width:180px" @change="onDCChange">
        <el-option v-for="d in dcs" :key="d.id" :label="d.name" :value="d.id" />
      </el-select>
      <el-select v-model="roomID" placeholder="机房" style="width:180px" @change="onRoomChange">
        <el-option v-for="r in rooms" :key="r.id" :label="r.name" :value="r.id" />
      </el-select>
      <el-select
        v-model="visibleRackIDs"
        multiple
        collapse-tags
        collapse-tags-tooltip
        placeholder="选择要并排显示的机柜"
        style="min-width: 260px; max-width: 480px"
        @change="onVisibleRacksChange"
      >
        <el-option v-for="r in racks" :key="r.id" :label="r.name" :value="r.id" />
      </el-select>
      <div style="flex:1"></div>
      <el-tag v-if="selectedIDs.length" type="warning">已选 {{ selectedIDs.length }} 台</el-tag>
      <el-button
        v-if="selectedIDs.length > 1"
        type="warning"
        @click="onBatchMove"
      >
        批量搬迁到…
      </el-button>
      <el-button @click="loadAll">刷新</el-button>
      <el-button type="primary" :disabled="!dirty" @click="onSave">
        保存布局
        <el-tag v-if="dirty" type="warning" size="small" effect="dark" style="margin-left:6px">未保存</el-tag>
      </el-button>
    </div>

    <div class="layout" v-loading="loading">
      <!-- 左侧池 -->
      <div class="left-pool">
        <div class="panel-header">
          未分配（{{ pool.length }}）
          <el-input
            v-model="poolKeyword"
            placeholder="搜索"
            size="small"
            style="margin-left:8px;width:140px"
            clearable
            @keyup.enter="loadPool"
            @clear="loadPool"
          />
        </div>
        <div class="pool-list">
          <div
            v-for="s in pool"
            :key="s.id"
            class="pool-item"
            :class="{ dragging: dragging?.serverIDs.includes(s.id), selected: selectedIDs.includes(s.id) }"
            draggable="true"
            @click.exact="onItemClick(s.id, $event, 'pool')"
            @click.shift="onItemShift(s.id, 'pool')"
            @dragstart="onDragStartFromPool($event, s)"
            @dragend="onDragEnd"
          >
            <div class="pi-name">{{ s.hostname || s.bmc_ip }}</div>
            <div class="pi-meta">
              {{ s.brand || '-' }} / {{ s.model || '-' }}
              <el-tag size="small" :type="healthTag(s.health)">{{ healthLabel(s.health) }}</el-tag>
            </div>
            <div class="pi-h">
              <span>占 U：</span>
              <el-input-number v-model="s.u_height" :min="1" :max="10" size="small" />
            </div>
          </div>
          <el-empty v-if="!pool.length" description="没有未分配的服务器" :image-size="60" />
        </div>
      </div>

      <!-- 右侧：多个机柜并排 -->
      <div class="rack-list">
        <div
          v-for="rk in visibleRacks"
          :key="rk.id"
          class="rack-wrap"
        >
          <div class="rack-card">
            <div class="rack-title">
              {{ rk.name }} · {{ rk.unit_count }}U
              <span class="rt-count">{{ (workingByRack[rk.id]?.length || 0) }} 台</span>
            </div>
            <div class="rack-body">
              <div
                v-for="u in displayUnits(rk)"
                :key="u.u"
                class="u-row"
                :class="{
                  occupied: !!u.server,
                  hover: hoverU?.rackID === rk.id && hoverU?.u === u.u && dragging
                }"
                @dragover.prevent="onDragOverU(rk.id, u.u, $event)"
                @drop.prevent="onDropU(rk.id, u.u)"
              >
                <div class="u-label">U{{ u.u }}</div>
                <div class="u-slot">
                  <template v-if="u.server && u.isStart">
                    <div
                      class="u-server"
                      :style="{ height: u.span * 28 + 'px' }"
                      :class="[
                        'health-' + (u.server.health || 'unknown'),
                        { 'selected': selectedIDs.includes(u.server.id) }
                      ]"
                      draggable="true"
                      @click.exact="onItemClick(u.server.id, $event, 'rack', rk.id)"
                      @click.shift="onItemShift(u.server.id, 'rack', rk.id)"
                      @dragstart="onDragStartFromRack($event, u.server, rk.id)"
                      @dragend="onDragEnd"
                    >
                      <div class="us-title">{{ u.server.hostname || u.server.bmc_ip }}</div>
                      <div class="us-meta">U{{ u.server.u_start }}~U{{ u.server.u_start + u.server.u_height - 1 }} · {{ u.server.brand }}</div>
                      <el-button
                        class="us-unassign"
                        type="danger"
                        size="small"
                        link
                        @click.stop="onUnassign(rk.id, u.server)"
                      >移出</el-button>
                    </div>
                  </template>
                </div>
              </div>
            </div>
          </div>
        </div>
        <el-empty
          v-if="!visibleRacks.length"
          description="请选择机柜（顶部下拉框）"
          style="margin: auto"
        />
      </div>
    </div>

    <!-- 批量搬迁对话框 -->
    <el-dialog v-model="moveDlg" title="批量搬迁" width="540">
      <div style="margin-bottom: 12px; color: #606266">
        即将搬迁 {{ selectedIDs.length }} 台服务器到目标机柜。
      </div>
      <el-form label-width="100px">
        <el-form-item label="目标机柜">
          <el-select v-model="moveTargetRack" placeholder="选择机柜" filterable style="width: 100%">
            <el-option-group v-for="r in rooms" :key="r.id" :label="r.name">
              <el-option
                v-for="rk in racksByRoom(r.id)"
                :key="rk.id"
                :label="rk.name + (rk.id === firstSelectedRackID ? '（当前）' : '')"
                :value="rk.id"
              />
            </el-option-group>
          </el-select>
        </el-form-item>
        <el-form-item label="起始 U 位">
          <el-input-number v-model="moveStartU" :min="0" :max="60" />
          <span style="margin-left:8px;color:#909399">从该 U 位开始依次堆叠；0 表示不占位仅入柜</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="moveDlg = false">取消</el-button>
        <el-button type="primary" @click="doBatchMove">确认搬迁</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  dcApi,
  type DC, type Room, type Rack, type RackDetail, type ServerInRack, type UnassignedServer
} from '@/api/dc'
import { healthLabel, healthTag } from '@/utils/format'

const dcs = ref<DC[]>([])
const rooms = ref<Room[]>([])
const racks = ref<Rack[]>([])
const dcID = ref<number>()
const roomID = ref<number>()
const visibleRackIDs = ref<number[]>([])
const rackMap = ref<Record<number, RackDetail>>({})
const workingByRack = ref<Record<number, ServerInRack[]>>({})

const pool = ref<UnassignedServer[]>([])
const poolKeyword = ref('')
const loading = ref(false)
const dirty = ref(false)

// 选择
const selectedIDs = ref<number[]>([])
const lastClickID = ref<number | null>(null)

// 拖拽
type DragSrc = {
  source: 'pool' | 'rack'
  rackID?: number
  serverIDs: number[]
  uHeights: number[]
}
const dragging = ref<DragSrc | null>(null)
const hoverU = ref<{ rackID: number; u: number } | null>(null)

const visibleRacks = computed(() =>
  racks.value.filter((r) => visibleRackIDs.value.includes(r.id))
)
const firstSelectedRackID = computed(() => {
  for (const id of selectedIDs.value) {
    for (const rid of Object.keys(workingByRack.value)) {
      if (workingByRack.value[+rid].some((s) => s.id === id)) {
        return +rid
      }
    }
  }
  return null
})

function racksByRoom(rid: number) {
  return racks.value.filter((r) => r.room_id === rid)
}

async function bootstrap() {
  const r = await dcApi.listDC()
  dcs.value = r.list
  if (dcs.value.length > 0 && !dcID.value) {
    dcID.value = dcs.value[0].id
    await onDCChange()
  }
}
async function onDCChange() {
  if (!dcID.value) return
  const r = await dcApi.listRoom(dcID.value)
  rooms.value = r.list
  roomID.value = r.list[0]?.id
  await onRoomChange()
}
async function onRoomChange() {
  if (!roomID.value) {
    racks.value = []
    visibleRackIDs.value = []
    rackMap.value = {}
    workingByRack.value = {}
    return
  }
  const r = await dcApi.listRack(roomID.value)
  racks.value = r.list
  // 默认展示前 4 个机柜
  visibleRackIDs.value = r.list.slice(0, 4).map((x) => x.id)
  await onVisibleRacksChange()
  await loadPool()
}

async function onVisibleRacksChange() {
  loading.value = true
  try {
    for (const id of visibleRackIDs.value) {
      if (!rackMap.value[id]) {
        const d = await dcApi.rackDetail(id)
        rackMap.value[id] = d
        workingByRack.value[id] = (d.servers || []).map((s) => ({ ...s }))
      }
    }
  } finally {
    loading.value = false
  }
}

async function loadAll() {
  for (const id of visibleRackIDs.value) {
    const d = await dcApi.rackDetail(id)
    rackMap.value[id] = d
    workingByRack.value[id] = (d.servers || []).map((s) => ({ ...s }))
  }
  await loadPool()
  dirty.value = false
}

async function loadPool() {
  const r = await dcApi.unassigned(poolKeyword.value)
  pool.value = r.list.map((s) => ({ ...s, u_height: s.u_height || 1 }))
}

interface UCell {
  u: number
  server: ServerInRack | null
  isStart: boolean
  span: number
}
function displayUnits(rk: Rack): UCell[] {
  const total = rk.unit_count
  const cells: UCell[] = []
  for (let u = total; u >= 1; u--) {
    cells.push({ u, server: null, isStart: false, span: 1 })
  }
  const servers = workingByRack.value[rk.id] || []
  servers.forEach((s) => {
    if (!s.u_start || s.u_start < 1) return
    const h = s.u_height || 1
    for (let u = s.u_start; u < s.u_start + h; u++) {
      const idx = cells.findIndex((c) => c.u === u)
      if (idx >= 0) {
        cells[idx].server = s
        cells[idx].isStart = u === s.u_start
        cells[idx].span = h
      }
    }
  })
  return cells
}

// 点击选择（Ctrl 多选，Shift 范围选）
function onItemClick(id: number, e: MouseEvent, _source: 'pool' | 'rack', _rid?: number) {
  if (e.ctrlKey || e.metaKey) {
    toggle(id)
  } else {
    selectedIDs.value = [id]
  }
  lastClickID.value = id
}
function onItemShift(id: number, _source: 'pool' | 'rack', _rid?: number) {
  if (!lastClickID.value) {
    selectedIDs.value = [id]
    return
  }
  // 在所有可见服务器中找到 id 与 last 的范围
  const all = [
    ...pool.value.map((s) => s.id),
    ...visibleRackIDs.value.flatMap((rid) => (workingByRack.value[rid] || []).map((s) => s.id))
  ]
  const i = all.indexOf(lastClickID.value)
  const j = all.indexOf(id)
  if (i < 0 || j < 0) {
    selectedIDs.value = [id]
    return
  }
  const [a, b] = i < j ? [i, j] : [j, i]
  selectedIDs.value = all.slice(a, b + 1)
}
function toggle(id: number) {
  if (selectedIDs.value.includes(id)) {
    selectedIDs.value = selectedIDs.value.filter((x) => x !== id)
  } else {
    selectedIDs.value.push(id)
  }
}

function onDragStartFromPool(e: DragEvent, s: UnassignedServer) {
  // 如果当前 s.id 在已选中，就拖整组；否则只拖这一个
  let ids = selectedIDs.value.includes(s.id) ? selectedIDs.value.slice() : [s.id]
  // 只拖未分配池中存在的项
  const poolIDs = new Set(pool.value.map((x) => x.id))
  ids = ids.filter((x) => poolIDs.has(x))
  const heights = ids.map((x) => pool.value.find((y) => y.id === x)?.u_height || 1)
  dragging.value = { source: 'pool', serverIDs: ids, uHeights: heights }
  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
}
function onDragStartFromRack(e: DragEvent, s: ServerInRack, rackID: number) {
  let ids = selectedIDs.value.includes(s.id) ? selectedIDs.value.slice() : [s.id]
  // 只拖在同一机柜内的项（跨机柜放弃，用批量搬迁按钮）
  const rackIDs = new Set((workingByRack.value[rackID] || []).map((x) => x.id))
  ids = ids.filter((x) => rackIDs.has(x))
  const heights = ids.map((x) => (workingByRack.value[rackID] || []).find((y) => y.id === x)?.u_height || 1)
  dragging.value = { source: 'rack', rackID, serverIDs: ids, uHeights: heights }
  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
}
function onDragEnd() {
  dragging.value = null
  hoverU.value = null
}
function onDragOverU(rackID: number, u: number, e: DragEvent) {
  if (!dragging.value) return
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
  hoverU.value = { rackID, u }
}

function onDropU(targetRackID: number, targetU: number) {
  if (!dragging.value) return
  const rk = racks.value.find((x) => x.id === targetRackID)
  if (!rk) return
  const total = rk.unit_count

  // 多个服务器：依次从 targetU 向上堆叠
  const moves: { id: number; uStart: number; uHeight: number; sourceRack?: number }[] = []
  let cur = targetU
  for (let i = 0; i < dragging.value.serverIDs.length; i++) {
    const id = dragging.value.serverIDs[i]
    const h = dragging.value.uHeights[i] || 1
    if (cur + h - 1 > total) {
      ElMessage.warning(`U${cur} 起 ${h}U 超出机柜（${total}U）`)
      return
    }
    moves.push({
      id, uStart: cur, uHeight: h,
      sourceRack: dragging.value.source === 'rack' ? dragging.value.rackID : undefined
    })
    cur += h
  }

  // 冲突检查（排除自己）
  const movingSet = new Set(moves.map((m) => m.id))
  const existing = (workingByRack.value[targetRackID] || []).filter((s) => !movingSet.has(s.id))
  for (const m of moves) {
    const end = m.uStart + m.uHeight - 1
    const conflict = existing.find((s) => {
      const sh = s.u_height || 1
      return s.u_start <= end && s.u_start + sh - 1 >= m.uStart
    })
    if (conflict) {
      ElMessage.warning(`目标 U${m.uStart} 与 ${conflict.hostname || conflict.bmc_ip} 冲突`)
      return
    }
  }

  // 执行
  for (const m of moves) {
    if (dragging.value.source === 'pool') {
      const s = pool.value.find((x) => x.id === m.id)
      if (!s) continue
      const arr = workingByRack.value[targetRackID] || []
      arr.push({
        id: s.id,
        hostname: s.hostname,
        bmc_ip: s.bmc_ip,
        brand: s.brand,
        model: s.model,
        u_start: m.uStart,
        u_height: m.uHeight,
        health: s.health,
        conn_status: ''
      })
      workingByRack.value[targetRackID] = arr
      pool.value = pool.value.filter((x) => x.id !== s.id)
    } else {
      const fromRack = m.sourceRack!
      const fromArr = workingByRack.value[fromRack] || []
      const idx = fromArr.findIndex((x) => x.id === m.id)
      if (idx < 0) continue
      const s = fromArr[idx]
      if (fromRack !== targetRackID) {
        // 跨机柜：从源机柜删除，加入目标机柜
        fromArr.splice(idx, 1)
        workingByRack.value[fromRack] = fromArr
        const arr = workingByRack.value[targetRackID] || []
        arr.push({ ...s, u_start: m.uStart, u_height: m.uHeight })
        workingByRack.value[targetRackID] = arr
      } else {
        s.u_start = m.uStart
        s.u_height = m.uHeight
      }
    }
  }
  dirty.value = true
  selectedIDs.value = []
  onDragEnd()
}

async function onUnassign(rackID: number, s: ServerInRack) {
  await ElMessageBox.confirm(
    `确认将 ${s.hostname || s.bmc_ip} 从机柜移除？`,
    '提示',
    { type: 'warning' }
  )
  workingByRack.value[rackID] = (workingByRack.value[rackID] || []).filter((x) => x.id !== s.id)
  pool.value.push({
    id: s.id,
    hostname: s.hostname,
    bmc_ip: s.bmc_ip,
    brand: s.brand,
    model: s.model,
    health: s.health,
    u_height: s.u_height || 1
  })
  dirty.value = true
}

// 批量搬迁
const moveDlg = ref(false)
const moveTargetRack = ref<number>()
const moveStartU = ref(0)

function onBatchMove() {
  moveTargetRack.value = firstSelectedRackID.value || visibleRackIDs.value[0]
  moveStartU.value = 0
  moveDlg.value = true
}

async function doBatchMove() {
  if (!moveTargetRack.value) {
    ElMessage.warning('请选择目标机柜')
    return
  }
  // 收集 items（沿用各自的 u_height）
  const items = selectedIDs.value.map((id) => {
    // 在 working 或 pool 找 height
    for (const rid of Object.keys(workingByRack.value)) {
      const s = workingByRack.value[+rid].find((x) => x.id === id)
      if (s) return { server_id: id, u_height: s.u_height || 1, u_start: 0 }
    }
    const ps = pool.value.find((x) => x.id === id)
    return { server_id: id, u_height: ps?.u_height || 1, u_start: 0 }
  })
  // 自动分配 u_start
  if (moveStartU.value > 0) {
    let cur = moveStartU.value
    for (const it of items) {
      it.u_start = cur
      cur += it.u_height
    }
  }
  try {
    await dcApi.batchMove(moveTargetRack.value, items)
    ElMessage.success('已搬迁')
    moveDlg.value = false
    selectedIDs.value = []
    // 重新加载所有可见机柜
    await loadAll()
  } catch {
    /* error shown by interceptor */
  }
}

async function onSave() {
  // 对每个可见机柜批量提交
  for (const id of visibleRackIDs.value) {
    const arr = workingByRack.value[id] || []
    const items = arr.map((s) => ({
      server_id: s.id,
      u_start: s.u_start,
      u_height: s.u_height || 1
    }))
    await dcApi.batchAssign(id, items)
  }
  // 处理被移到池里的服务器（原本在机柜里、现在不在任何 working 机柜里）
  const stillIn = new Set<number>()
  Object.values(workingByRack.value).forEach((arr) => {
    arr.forEach((s) => stillIn.add(s.id))
  })
  const originalIDs = visibleRackIDs.value.flatMap(
    (rid) => (rackMap.value[rid]?.servers || []).map((s) => s.id)
  )
  for (const id of originalIDs) {
    if (!stillIn.has(id)) {
      await dcApi.assign({ server_id: id, rack_id: 0, u_start: 0, u_height: 1 })
    }
  }
  ElMessage.success('已保存')
  dirty.value = false
  await loadAll()
}

onMounted(bootstrap)
</script>

<style scoped lang="scss">
.toolbar {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.layout {
  display: flex;
  gap: 16px;
  margin-top: 16px;
  min-height: calc(100vh - 220px);
}
.left-pool {
  width: 260px;
  flex-shrink: 0;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  max-height: calc(100vh - 220px);
}
.panel-header {
  padding: 8px 12px;
  font-weight: 600;
  background: #f5f7fa;
  border-bottom: 1px solid #ebeef5;
  display: flex;
  align-items: center;
}
.pool-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}
.pool-item {
  padding: 8px 10px;
  border: 1px dashed #c0c4cc;
  border-radius: 4px;
  margin-bottom: 8px;
  cursor: grab;
  background: #fff;
  transition: all 0.15s;
  &:hover { border-color: #409eff; background: #ecf5ff; }
  &.dragging { opacity: 0.5; }
  &.selected {
    border-color: #f56c6c;
    background: #fef0f0;
    box-shadow: 0 0 0 2px rgba(245, 108, 108, 0.2);
  }
  .pi-name { font-weight: 500; font-size: 13px; }
  .pi-meta { font-size: 12px; color: #909399; margin-top: 4px; display: flex; gap: 6px; align-items: center; }
  .pi-h { margin-top: 6px; font-size: 12px; display: flex; align-items: center; gap: 6px; }
}

.rack-list {
  flex: 1;
  display: flex;
  gap: 16px;
  overflow-x: auto;
  overflow-y: hidden;
  padding-bottom: 8px;
}
.rack-wrap { flex: 0 0 auto; }
.rack-card {
  border: 1px solid #303133;
  border-radius: 6px;
  background: #1f1f1f;
  color: #fff;
  width: 320px;
  overflow: hidden;
  max-height: calc(100vh - 220px);
  display: flex;
  flex-direction: column;
}
.rack-title {
  background: #303133;
  text-align: center;
  padding: 8px;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-left: 16px;
  padding-right: 16px;
  .rt-count { font-size: 12px; color: #91baf7; font-weight: normal; }
}
.rack-body {
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}
.u-row {
  height: 28px;
  display: flex;
  border-bottom: 1px solid #2c2c2c;
  position: relative;
  flex-shrink: 0;
  &.hover { background: rgba(64, 158, 255, 0.25); }
}
.u-label {
  width: 36px;
  text-align: center;
  font-size: 11px;
  color: #909399;
  border-right: 1px solid #2c2c2c;
  background: #262626;
  line-height: 28px;
}
.u-slot { flex: 1; position: relative; }
.u-server {
  position: absolute;
  left: 4px;
  right: 4px;
  top: 2px;
  bottom: -1px;
  border-radius: 3px;
  padding: 4px 8px;
  cursor: grab;
  display: flex;
  flex-direction: column;
  justify-content: center;
  overflow: hidden;
  border: 2px solid transparent;
  &.health-ok { background: linear-gradient(90deg, #67c23a, #4d9c2a); }
  &.health-warning { background: linear-gradient(90deg, #e6a23c, #c98927); }
  &.health-critical { background: linear-gradient(90deg, #f56c6c, #c64242); }
  &.health-unknown { background: linear-gradient(90deg, #909399, #6d7075); }
  &.selected { border-color: #fff; box-shadow: 0 0 0 2px rgba(255,255,255,0.5); }
  .us-title { font-size: 12px; font-weight: 600; color: #fff; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .us-meta { font-size: 11px; color: rgba(255,255,255,0.85); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .us-unassign { position: absolute; top: 2px; right: 4px; color: #fff !important; --el-color-danger: #fff !important; }
}
</style>
