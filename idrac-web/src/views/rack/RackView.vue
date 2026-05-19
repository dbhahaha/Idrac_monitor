<template>
  <el-card>
    <div class="toolbar">
      <el-select v-model="dcID" placeholder="数据中心" style="width: 200px" @change="onDCChange">
        <el-option v-for="d in dcs" :key="d.id" :label="d.name" :value="d.id" />
      </el-select>
      <el-select v-model="roomID" placeholder="机房" style="width: 200px" @change="onRoomChange">
        <el-option v-for="r in rooms" :key="r.id" :label="r.name" :value="r.id" />
      </el-select>
      <el-select
        v-model="rowFilter"
        placeholder="机柜排过滤"
        clearable
        style="width: 160px"
        :disabled="!rowOptions.length"
        @change="reload"
      >
        <el-option
          v-for="row in rowOptions"
          :key="row"
          :label="`${row} 排`"
          :value="row"
        />
      </el-select>
      <div style="flex: 1"></div>
      <span class="legend">
        <i class="dot ok"></i> 正常
        <i class="dot warning"></i> 警告
        <i class="dot critical"></i> 严重
        <i class="dot unknown"></i> 未知
      </span>
      <el-popover placement="bottom" :width="280" trigger="click">
        <template #reference>
          <el-button>布局</el-button>
        </template>
        <div class="gap-panel">
          <div class="gap-row">
            <span class="gap-label">列间距</span>
            <el-slider
              v-model="gapX"
              :min="0"
              :max="1.5"
              :step="0.05"
              :format-tooltip="(v: number) => v.toFixed(2)"
              size="small"
              style="flex: 1; margin: 0 8px"
              @input="onGapChange"
            />
            <span class="gap-val">{{ gapX.toFixed(2) }}</span>
          </div>
          <div class="gap-row">
            <span class="gap-label">行间距</span>
            <el-slider
              v-model="gapZ"
              :min="0"
              :max="2.5"
              :step="0.1"
              :format-tooltip="(v: number) => v.toFixed(2)"
              size="small"
              style="flex: 1; margin: 0 8px"
              @input="onGapChange"
            />
            <span class="gap-val">{{ gapZ.toFixed(2) }}</span>
          </div>
          <div class="gap-actions">
            <el-button size="small" link @click="resetGap">恢复默认</el-button>
          </div>
        </div>
      </el-popover>
      <el-button :disabled="!roomID" @click="layoutVisible = true">编辑布局</el-button>
      <el-button @click="onMgr">机房机柜管理</el-button>
      <el-button type="primary" @click="$router.push('/rack-assign')">U 位分配</el-button>
      <el-button @click="reload">刷新</el-button>
    </div>

    <div class="scene-wrap">
      <div ref="sceneDom" class="scene" v-loading="loading"></div>

      <div v-if="hover" class="tooltip">
        <div class="t-title">{{ hover.hostname }}</div>
        <div class="t-line">机柜：{{ hover.rackName }}</div>
        <div class="t-line">BMC：{{ hover.bmcIP }}</div>
        <div class="t-line">品牌：{{ hover.brand || '-' }}</div>
        <div class="t-line">U 位：U{{ hover.uStart }} ~ U{{ hover.uStart + hover.uHeight - 1 }}</div>
        <div class="t-line">健康：{{ healthLabel(hover.health) }}</div>
        <div class="t-tip">点击查看详情</div>
      </div>

      <div v-if="!loading && !hasRacks" class="empty-tip">
        当前机房暂无机柜，请到「机房机柜管理」中添加。
      </div>
    </div>
  </el-card>

  <DCAdminDialog v-model="mgrVisible" @changed="bootstrap" />

  <RackLayoutEditor
    v-model="layoutVisible"
    :room-i-d="roomID"
    :room-name="currentRoomName"
    @changed="reload"
  />

  <el-dialog v-model="actVisible" :title="actInfo?.hostname || '服务器操作'" width="420">
    <div v-if="actInfo" style="line-height:2">
      <div><b>机柜：</b>{{ actInfo.rackName }}</div>
      <div><b>U 位：</b>U{{ actInfo.uStart }} ~ U{{ actInfo.uStart + actInfo.uHeight - 1 }}</div>
      <div><b>BMC：</b>{{ actInfo.bmcIP }}</div>
      <div><b>健康：</b>{{ healthLabel(actInfo.health) }}</div>
    </div>
    <template #footer>
      <el-button @click="actVisible = false">取消</el-button>
      <el-button @click="onActDetail">查看详情</el-button>
      <el-button type="warning" @click="onActUnassign">从机柜移出</el-button>
      <el-button type="primary" @click="onActAssign">分配到 U 位…</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { dcApi, type DC, type Room } from '@/api/dc'
import { Rack3DScene, type RackData, type ServerPickInfo, type DecorationData } from './Rack3DScene'
import { healthLabel } from '@/utils/format'
import DCAdminDialog from './DCAdminDialog.vue'
import RackLayoutEditor from './RackLayoutEditor.vue'

const router = useRouter()
const sceneDom = ref<HTMLElement>()
let scene: Rack3DScene | null = null

const dcs = ref<DC[]>([])
const rooms = ref<Room[]>([])
const dcID = ref<number>()
const roomID = ref<number>()
const rowFilter = ref<string | undefined>()
const rowOptions = ref<string[]>([])
const loading = ref(false)
const hover = ref<ServerPickInfo | null>(null)
const hasRacks = ref(false)
const mgrVisible = ref(false)
const layoutVisible = ref(false)
const actVisible = ref(false)
const actInfo = ref<ServerPickInfo | null>(null)
const currentRoomName = computed(
  () => rooms.value.find((r) => r.id === roomID.value)?.name || ''
)

// 机柜布局间距（持久化在 localStorage）
const GAP_DEFAULT_X = 0
const GAP_DEFAULT_Z = 1.1
const GAP_STORAGE_KEY = 'rack3d:gap'
const gapX = ref(GAP_DEFAULT_X)
const gapZ = ref(GAP_DEFAULT_Z)

try {
  const raw = localStorage.getItem(GAP_STORAGE_KEY)
  if (raw) {
    const obj = JSON.parse(raw)
    if (typeof obj?.x === 'number') gapX.value = obj.x
    if (typeof obj?.z === 'number') gapZ.value = obj.z
  }
} catch {
  /* ignore */
}

function persistGap() {
  try {
    localStorage.setItem(
      GAP_STORAGE_KEY,
      JSON.stringify({ x: gapX.value, z: gapZ.value })
    )
  } catch {
    /* ignore */
  }
}

function onGapChange() {
  if (!scene) return
  scene.setGap(gapX.value, gapZ.value)
  persistGap()
}

function resetGap() {
  gapX.value = GAP_DEFAULT_X
  gapZ.value = GAP_DEFAULT_Z
  onGapChange()
}

async function bootstrap() {
  const dcRes = await dcApi.listDC()
  dcs.value = dcRes.list
  if (dcs.value.length > 0 && !dcID.value) {
    dcID.value = dcs.value[0].id
    await onDCChange()
  } else {
    reload()
  }
}

async function onDCChange() {
  if (!dcID.value) return
  const r = await dcApi.listRoom(dcID.value)
  rooms.value = r.list
  roomID.value = r.list[0]?.id
  rowFilter.value = undefined
  reload()
}

function onRoomChange() {
  rowFilter.value = undefined
  reload()
}

function rackMarker(rack: { name?: string; code?: string }) {
  return (rack.code || rack.name || '').trim()
}

function rackRowKey(rack: { name?: string; code?: string }) {
  const marker = rackMarker(rack).replace(/\s+/g, '')
  if (!marker) return ''
  const prefix = marker.match(/^([A-Za-z\u4e00-\u9fa5]+)(?=[-_]?\d)/)
  if (prefix?.[1]) return prefix[1]
  return marker
}

async function reload() {
  if (!scene) return
  hover.value = null
  actInfo.value = null
  if (!roomID.value) {
    hasRacks.value = false
    rowOptions.value = []
    rowFilter.value = undefined
    scene.render([], [])
    return
  }
  loading.value = true
  try {
    const [rRes, decoRes] = await Promise.all([
      dcApi.listRack(roomID.value),
      dcApi.listDecoration(roomID.value)
    ])
    const racks = rRes.list
    rowOptions.value = Array.from(new Set(racks.map(rackRowKey).filter(Boolean))).sort((a, b) =>
      a.localeCompare(b, 'zh-Hans-CN', { numeric: true })
    )
    if (rowFilter.value !== undefined && !rowOptions.value.includes(rowFilter.value)) {
      rowFilter.value = undefined
    }
    const visibleRacks =
      rowFilter.value === undefined
        ? racks
        : racks.filter((rack) => rackRowKey(rack) === rowFilter.value)
    const decos: DecorationData[] = decoRes.list.map((d) => ({
      id: d.id,
      kind: d.kind,
      label: d.label,
      row_idx: d.row_idx,
      col_idx: d.col_idx,
      width: d.width,
      height: d.height,
      rotation: d.rotation,
      color: d.color
    }))
    const visibleDecos = rowFilter.value === undefined ? decos : []
    if (!visibleRacks.length && !visibleDecos.length) {
      hasRacks.value = false
      scene.render([], [])
      return
    }
    // 拉取每个机柜的服务器明细
    const details = await Promise.all(visibleRacks.map((rack) => dcApi.rackDetail(rack.id)))
    const data: RackData[] = details.map((d) => ({
      id: d.id,
      name: d.name,
      unit_count: d.unit_count,
      row_idx: d.row_idx,
      col_idx: d.col_idx,
      rotation: d.rotation ?? 0,
      servers: d.servers || []
    }))
    hasRacks.value = data.length > 0 || visibleDecos.length > 0
    scene.render(data, visibleDecos)
  } finally {
    loading.value = false
  }
}

function onMgr() {
  mgrVisible.value = true
}

onMounted(async () => {
  if (sceneDom.value) {
    scene = new Rack3DScene(sceneDom.value)
    scene.setGap(gapX.value, gapZ.value)
    scene.onServerHover = (info) => {
      hover.value = info
    }
    scene.onServerClick = (info) => {
      actInfo.value = info
      actVisible.value = true
    }
  }
  await bootstrap()
})

onBeforeUnmount(() => {
  scene?.dispose()
  scene = null
})

watch(() => roomID.value, () => {})

function onActDetail() {
  if (!actInfo.value) return
  actVisible.value = false
  router.push(`/servers/${actInfo.value.serverID}`)
}

async function onActUnassign() {
  if (!actInfo.value) return
  await ElMessageBox.confirm(
    `确认将 ${actInfo.value.hostname} 从机柜 ${actInfo.value.rackName} 移出？`,
    '提示',
    { type: 'warning' }
  )
  await dcApi.assign({
    server_id: actInfo.value.serverID,
    rack_id: 0,
    u_start: 0,
    u_height: 1
  })
  ElMessage.success('已移出')
  actVisible.value = false
  reload()
}

async function onActAssign() {
  if (!actInfo.value) return
  try {
    const { value } = await ElMessageBox.prompt(
      `请输入新的 U 位（机柜 ${actInfo.value.rackName}，留空则跳到分配视图详细编辑）`,
      '调整 U 位',
      {
        inputPattern: /^\d*$/,
        inputErrorMessage: '请输入数字',
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputValue: String(actInfo.value.uStart)
      }
    )
    if (!value) {
      router.push('/rack-assign')
      return
    }
    await dcApi.assign({
      server_id: actInfo.value.serverID,
      rack_id: actInfo.value.rackID,
      u_start: Number(value),
      u_height: actInfo.value.uHeight
    })
    ElMessage.success('已更新')
    actVisible.value = false
    reload()
  } catch {
    /* cancel */
  }
}
</script>

<style scoped lang="scss">
.toolbar {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.gap-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 4px 2px;
}
.gap-row {
  display: flex;
  align-items: center;
}
.gap-label {
  width: 48px;
  font-size: 12px;
  color: #606266;
  flex-shrink: 0;
}
.gap-val {
  width: 40px;
  text-align: right;
  font-size: 12px;
  color: #303133;
  font-family: 'JetBrains Mono', Consolas, monospace;
}
.gap-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 2px;
}
.legend {
  font-size: 13px;
  color: #606266;
  display: inline-flex;
  align-items: center;
  gap: 12px;
  .dot {
    display: inline-block;
    width: 10px;
    height: 10px;
    border-radius: 2px;
    margin-right: 4px;
    vertical-align: middle;
    &.ok { background: #67c23a; }
    &.warning { background: #e6a23c; }
    &.critical { background: #f56c6c; }
    &.unknown { background: #909399; }
  }
}
.scene-wrap {
  position: relative;
  margin-top: 12px;
  width: 100%;
  height: calc(100vh - 220px);
  min-height: 480px;
  border-radius: 8px;
  overflow: hidden;
  background: radial-gradient(ellipse at top, #1a2452 0%, #0a1130 70%, #050817 100%);
  /* 边框做得很弱，几乎只剩一根细线分隔白色 main 背景 */
  border: 1px solid rgba(78, 192, 255, 0.08);
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.18);
}
.scene {
  width: 100%;
  height: 100%;
}
.tooltip {
  position: absolute;
  top: 24px;
  right: 24px;
  background: linear-gradient(135deg, rgba(13, 22, 50, 0.92), rgba(20, 16, 50, 0.92));
  color: #d8eaff;
  padding: 14px 18px;
  border-radius: 8px;
  font-size: 13px;
  line-height: 1.7;
  pointer-events: none;
  border: 1px solid rgba(78, 192, 255, 0.4);
  box-shadow: 0 0 20px rgba(78, 192, 255, 0.18), 0 4px 16px rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(6px);
  z-index: 5;
  .t-title {
    font-weight: 700;
    font-size: 14px;
    margin-bottom: 8px;
    color: #79e8ff;
    letter-spacing: 0.6px;
    border-bottom: 1px dashed rgba(78, 192, 255, 0.3);
    padding-bottom: 6px;
  }
  .t-line { color: #b0c4e6; }
  .t-tip {
    margin-top: 8px;
    color: #ffd04b;
    font-size: 12px;
  }
}
.empty-tip {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: #b0c4e6;
  background: rgba(13, 22, 50, 0.86);
  border: 1px solid rgba(78, 192, 255, 0.35);
  padding: 18px 28px;
  border-radius: 8px;
  font-size: 13px;
  box-shadow: 0 0 16px rgba(78, 192, 255, 0.15);
}
</style>
