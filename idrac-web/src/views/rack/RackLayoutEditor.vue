<template>
  <el-dialog
    :model-value="modelValue"
    :title="title"
    width="1080"
    top="6vh"
    @update:model-value="(v: boolean) => emit('update:modelValue', v)"
    @open="loadAll"
  >
    <div class="tip">
      <el-icon><Operation /></el-icon>
      默认「拖动布局」拖动机柜改位置；切换「批量选择」后点击多选，或在空白处框选；可批量改门朝向、用方向键整组平移。
    </div>

    <div class="editor-wrap">
      <!-- 左侧工具箱 -->
      <div class="toolbox">
        <div class="toolbox-title">添加元素</div>
        <div
          v-for="t in toolboxItems"
          :key="t.kind"
          class="tool-card"
          :class="'tool-' + t.kind"
          @click="addDecoration(t.kind)"
        >
          <div class="tool-preview" :class="'preview-' + t.kind"></div>
          <div class="tool-name">{{ t.name }}</div>
          <div class="tool-hint">{{ t.hint }}</div>
        </div>
      </div>

      <!-- 右侧画布 -->
      <div class="canvas-wrap">
        <div v-if="hasAny" class="batch-bar">
          <el-switch
            v-model="batchMode"
            inline-prompt
            active-text="批量选择"
            inactive-text="拖动布局"
          />
          <template v-if="batchMode">
            <span class="batch-count">已选 {{ selectedCount }} / {{ rackBlocks.length }}</span>
            <el-button size="small" @click="selectAllRacks">全选</el-button>
            <el-button size="small" @click="clearRackSelection">清空</el-button>
            <span class="batch-label">门朝向</span>
            <el-button-group>
              <el-button size="small" @click="batchSetRotation(0)">0°</el-button>
              <el-button size="small" @click="batchSetRotation(90)">90°</el-button>
              <el-button size="small" @click="batchSetRotation(180)">180°</el-button>
              <el-button size="small" @click="batchSetRotation(270)">270°</el-button>
            </el-button-group>
            <el-button size="small" :icon="RefreshRight" @click="batchRotate90">+90°</el-button>
            <el-divider direction="vertical" />
            <span class="batch-label">位置</span>
            <el-button-group>
              <el-button size="small" :icon="ArrowUp" title="上移 1 行" @click="batchMove(-1, 0)" />
              <el-button size="small" :icon="ArrowDown" title="下移 1 行" @click="batchMove(1, 0)" />
              <el-button size="small" :icon="ArrowLeft" title="左移 1 列" @click="batchMove(0, -1)" />
              <el-button size="small" :icon="ArrowRight" title="右移 1 列" @click="batchMove(0, 1)" />
            </el-button-group>
          </template>
        </div>
        <div v-if="!hasAny" class="empty">
          当前机房暂无机柜，请先到「机房机柜管理」中添加；或者点击左侧添加柱子等装饰物。
        </div>
        <div
          v-else
          ref="canvasEl"
          class="layout-canvas"
          :style="canvasStyle"
          @mousedown="onCanvasMouseDown"
          @mousemove="onCanvasMouseMove"
          @mouseup="onCanvasMouseUp"
          @mouseleave="onCanvasMouseUp"
        >
          <!-- 框选区域 -->
          <div
            v-if="marquee.active"
            class="marquee-rect"
            :style="{
              left: marquee.left + 'px',
              top: marquee.top + 'px',
              width: marquee.width + 'px',
              height: marquee.height + 'px'
            }"
          />
          <!-- 行/列坐标标签 -->
          <div
            v-for="c in colHeaders"
            :key="'col-' + c"
            class="axis-label axis-col"
            :style="{ left: PADDING + c * CELL + 'px', width: CELL + 'px' }"
          >
            C{{ c }}
          </div>
          <div
            v-for="r in rowHeaders"
            :key="'row-' + r"
            class="axis-label axis-row"
            :style="{ top: PADDING + r * CELL + 'px', height: CELL + 'px' }"
          >
            R{{ r }}
          </div>

          <!-- 装饰物（在机柜之下渲染） -->
          <div
            v-for="b in decoBlocks"
            :key="'deco-' + b.deco.id"
            class="deco-block"
            :class="['kind-' + b.deco.kind, { dragging: dragging?.id === itemKey(b) }]"
            :style="{
              left: b.x + 'px',
              top: b.y + 'px',
              width: b.deco.width * CELL - 8 + 'px',
              height: b.deco.height * CELL - 8 + 'px'
            }"
            @mousedown="onMouseDown(b, 'deco', $event)"
          >
            <div class="deco-icon">
              <component :is="kindIconMap[b.deco.kind]" />
            </div>
            <div class="deco-label" v-if="b.deco.label">{{ b.deco.label }}</div>
            <div class="deco-actions">
              <el-button
                size="small"
                circle
                :icon="Edit"
                class="act-btn"
                @click.stop="onRename(b)"
                title="改文字"
              />
              <el-button
                size="small"
                circle
                :icon="Close"
                type="danger"
                class="act-btn"
                @click.stop="onDeleteDeco(b)"
                title="删除"
              />
            </div>
          </div>

          <!-- 机柜方块 -->
          <div
            v-for="b in rackBlocks"
            :key="'rack-' + b.rack.id"
            class="rack-block"
            :class="{
              dragging: !batchMode && dragging?.id === itemKey(b),
              selected: batchMode && isRackSelected(b.rack.id),
              'batch-select-mode': batchMode
            }"
            :style="{
              left: b.x + 'px',
              top: b.y + 'px',
              width: CELL - 8 + 'px',
              height: CELL - 8 + 'px'
            }"
            @mouseenter="!batchMode && (hoverRackId = b.rack.id)"
            @mouseleave="!batchMode && (hoverRackId = null)"
            @mousedown="onRackMouseDown(b, $event)"
          >
            <div
              class="door-mark"
              :style="{ transform: `rotate(${b.rack.rotation ?? 0}deg)` }"
              title="门朝向"
            />
            <div class="rack-actions" v-show="!batchMode && hoverRackId === b.rack.id">
              <el-button
                size="small"
                circle
                :icon="RefreshRight"
                class="act-btn"
                @click.stop="onRotateRack(b)"
                title="旋转门朝向 (90°)"
              />
            </div>
            <div class="rack-name">{{ b.rack.name }}</div>
            <div class="rack-rc">
              R{{ b.row }} / C{{ b.col }}
              <span v-if="b.rack.rotation"> · {{ b.rack.rotation }}°</span>
            </div>
            <div class="rack-u">{{ b.rack.unit_count }}U</div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <span class="footer-tip" v-if="savedCount > 0">已保存 {{ savedCount }} 次变更</span>
      <el-button @click="emit('update:modelValue', false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, h, type Component } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Operation,
  Edit,
  Close,
  RefreshRight,
  ArrowUp,
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  Box,
  CoffeeCup,
  Lightning,
  Grid as GridIcon,
  Right
} from '@element-plus/icons-vue'
import {
  dcApi,
  type Rack,
  type RoomDecoration,
  type DecorationKind
} from '@/api/dc'

const props = defineProps<{
  modelValue: boolean
  roomID?: number
  roomName?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'changed'): void
}>()

const title = computed(
  () => `编辑机房布局${props.roomName ? '（' + props.roomName + '）' : ''}`
)

const CELL = 80
const COLS_DEFAULT = 10
const ROWS_DEFAULT = 6
const PADDING = 32

interface RackBlock {
  type: 'rack'
  rack: Rack
  col: number
  row: number
  x: number
  y: number
}
interface DecoBlock {
  type: 'deco'
  deco: RoomDecoration
  x: number
  y: number
}

type Block = RackBlock | DecoBlock

function itemKey(b: Block) {
  return b.type === 'rack' ? `rack-${b.rack.id}` : `deco-${b.deco.id}`
}

// 文字标签简单用大写 T 字
const LabelIcon: Component = {
  render: () =>
    h(
      'svg',
      { viewBox: '0 0 24 24', width: '1em', height: '1em', fill: 'currentColor' },
      [
        h('path', {
          d: 'M5 4h14v3h-5v13h-4V7H5z'
        })
      ]
    )
}

const kindIconMap: Record<DecorationKind, Component> = {
  pillar: Box,
  ac: CoffeeCup,
  pdu: Lightning,
  wall: GridIcon,
  door: Right,
  label: LabelIcon
}

interface ToolboxItem {
  kind: DecorationKind
  name: string
  hint: string
}
const toolboxItems: ToolboxItem[] = [
  { kind: 'pillar', name: '柱子', hint: '建筑承重' },
  { kind: 'ac', name: '空调机组', hint: 'CRAC / CRAH' },
  { kind: 'pdu', name: '配电柜', hint: 'PDU' },
  { kind: 'wall', name: '墙体', hint: '可拉伸 ↔' },
  { kind: 'door', name: '门 / 通道', hint: '入口标识' },
  { kind: 'label', name: '文字标签', hint: '任意标注' }
]

const rackBlocks = ref<RackBlock[]>([])
const decoBlocks = ref<DecoBlock[]>([])
const dragging = ref<{ id: string } | null>(null)
const dragOffset = ref({ x: 0, y: 0 })
const dragStart = ref({ col: 0, row: 0, x: 0, y: 0 })
const canvasEl = ref<HTMLElement>()
const savedCount = ref(0)
const hoverRackId = ref<number | null>(null)
const batchMode = ref(false)
const selectedRackIds = ref<Set<number>>(new Set())
const marquee = ref({
  active: false,
  startX: 0,
  startY: 0,
  left: 0,
  top: 0,
  width: 0,
  height: 0
})

const selectedCount = computed(() => selectedRackIds.value.size)
const hasAny = computed(() => rackBlocks.value.length > 0 || decoBlocks.value.length > 0)

watch(batchMode, (on) => {
  if (!on) clearRackSelection()
})

function isRackSelected(id: number) {
  return selectedRackIds.value.has(id)
}

function selectAllRacks() {
  selectedRackIds.value = new Set(rackBlocks.value.map((b) => b.rack.id))
}

function clearRackSelection() {
  selectedRackIds.value = new Set()
}

function toggleRackSelect(id: number) {
  const next = new Set(selectedRackIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedRackIds.value = next
}

function getSelectedRackBlocks(): RackBlock[] {
  return rackBlocks.value.filter((b) => selectedRackIds.value.has(b.rack.id))
}

async function batchSetRotation(deg: number) {
  const blocks = getSelectedRackBlocks()
  if (blocks.length === 0) {
    ElMessage.warning('请先选择机柜')
    return
  }
  try {
    await Promise.all(
      blocks.map(async (b) => {
        await dcApi.updateRack(b.rack.id, { ...b.rack, rotation: deg })
        b.rack.rotation = deg
      })
    )
    savedCount.value++
    emit('changed')
    ElMessage.success(`已将 ${blocks.length} 个机柜门朝向设为 ${deg}°`)
  } catch (e: any) {
    ElMessage.error('批量设置失败：' + (e?.message || ''))
  }
}

async function batchRotate90() {
  const blocks = getSelectedRackBlocks()
  if (blocks.length === 0) {
    ElMessage.warning('请先选择机柜')
    return
  }
  try {
    await Promise.all(
      blocks.map(async (b) => {
        const next = ((b.rack.rotation ?? 0) + 90) % 360
        await dcApi.updateRack(b.rack.id, { ...b.rack, rotation: next })
        b.rack.rotation = next
      })
    )
    savedCount.value++
    emit('changed')
    ElMessage.success(`已旋转 ${blocks.length} 个机柜门朝向 (+90°)`)
  } catch (e: any) {
    ElMessage.error('批量旋转失败：' + (e?.message || ''))
  }
}

/** 校验批量平移后是否越界、选中项互撞、与非选中机柜/装饰物冲突 */
function canBatchMove(
  blocks: RackBlock[],
  dRow: number,
  dCol: number
): { ok: boolean; reason?: string } {
  const selectedIds = new Set(blocks.map((b) => b.rack.id))
  const targets = blocks.map((b) => ({
    id: b.rack.id,
    name: b.rack.name,
    col: b.col + dCol,
    row: b.row + dRow
  }))

  const occupied = new Set<string>()
  for (const t of targets) {
    if (t.col < 0 || t.row < 0) {
      return { ok: false, reason: '移动后将超出画布边界' }
    }
    const key = `${t.row}_${t.col}`
    if (occupied.has(key)) {
      return { ok: false, reason: '移动后选中机柜会互相重叠' }
    }
    occupied.add(key)
  }

  for (const t of targets) {
    for (const other of rackBlocks.value) {
      if (selectedIds.has(other.rack.id)) continue
      if (other.col === t.col && other.row === t.row) {
        return { ok: false, reason: `与机柜「${other.rack.name}」位置冲突` }
      }
    }
    for (const deco of decoBlocks.value) {
      const { col_idx, row_idx, width, height } = deco.deco
      if (
        t.col >= col_idx &&
        t.col < col_idx + width &&
        t.row >= row_idx &&
        t.row < row_idx + height
      ) {
        return { ok: false, reason: '与装饰物区域冲突' }
      }
    }
  }
  return { ok: true }
}

async function batchMove(dRow: number, dCol: number) {
  const blocks = getSelectedRackBlocks()
  if (blocks.length === 0) {
    ElMessage.warning('请先选择机柜')
    return
  }
  if (dRow === 0 && dCol === 0) return

  const unchanged = blocks.every((b) => b.col + dCol === b.col && b.row + dRow === b.row)
  if (unchanged) return

  const check = canBatchMove(blocks, dRow, dCol)
  if (!check.ok) {
    ElMessage.warning(check.reason || '无法移动')
    return
  }

  try {
    await Promise.all(
      blocks.map(async (b) => {
        const col = b.col + dCol
        const row = b.row + dRow
        await dcApi.updateRack(b.rack.id, {
          ...b.rack,
          row_idx: row,
          col_idx: col
        })
        b.col = col
        b.row = row
        b.rack.col_idx = col
        b.rack.row_idx = row
        const p = rackPos(col, row)
        b.x = p.x
        b.y = p.y
      })
    )
    savedCount.value++
    emit('changed')
    const parts: string[] = []
    if (dRow < 0) parts.push(`上移 ${-dRow} 行`)
    else if (dRow > 0) parts.push(`下移 ${dRow} 行`)
    if (dCol < 0) parts.push(`左移 ${-dCol} 列`)
    else if (dCol > 0) parts.push(`右移 ${dCol} 列`)
    ElMessage.success(`已批量移动 ${blocks.length} 个机柜（${parts.join('、')}）`)
  } catch (e: any) {
    ElMessage.error('批量移动失败：' + (e?.message || ''))
  }
}

function onRackMouseDown(b: RackBlock, e: MouseEvent) {
  if (batchMode.value) {
    e.preventDefault()
    e.stopPropagation()
    toggleRackSelect(b.rack.id)
    return
  }
  onMouseDown(b, 'rack', e)
}

const gridCols = computed(() => {
  let maxCol = COLS_DEFAULT - 1
  rackBlocks.value.forEach((b) => {
    if (b.col + 1 > maxCol) maxCol = b.col + 1
  })
  decoBlocks.value.forEach((b) => {
    const c = b.deco.col_idx + b.deco.width
    if (c > maxCol) maxCol = c
  })
  return maxCol + 2
})
const gridRows = computed(() => {
  let maxRow = ROWS_DEFAULT - 1
  rackBlocks.value.forEach((b) => {
    if (b.row + 1 > maxRow) maxRow = b.row + 1
  })
  decoBlocks.value.forEach((b) => {
    const r = b.deco.row_idx + b.deco.height
    if (r > maxRow) maxRow = r
  })
  return maxRow + 2
})

const colHeaders = computed(() =>
  Array.from({ length: gridCols.value }, (_, i) => i)
)
const rowHeaders = computed(() =>
  Array.from({ length: gridRows.value }, (_, i) => i)
)

const canvasStyle = computed(() => ({
  width: PADDING + gridCols.value * CELL + 'px',
  height: PADDING + gridRows.value * CELL + 'px',
  backgroundSize: `${CELL}px ${CELL}px`,
  backgroundPosition: `${PADDING}px ${PADDING}px`
}))

function rackPos(col: number, row: number) {
  return { x: PADDING + col * CELL + 4, y: PADDING + row * CELL + 4 }
}
function decoPos(col: number, row: number) {
  return { x: PADDING + col * CELL + 4, y: PADDING + row * CELL + 4 }
}

async function loadAll() {
  if (!props.roomID) {
    rackBlocks.value = []
    decoBlocks.value = []
    clearRackSelection()
    return
  }
  savedCount.value = 0
  clearRackSelection()
  try {
    const [racks, decos] = await Promise.all([
      dcApi.listRack(props.roomID),
      dcApi.listDecoration(props.roomID)
    ])
    rackBlocks.value = racks.list.map((rack) => {
      const c = rack.col_idx ?? 0
      const ro = rack.row_idx ?? 0
      const p = rackPos(c, ro)
      return { type: 'rack' as const, rack, col: c, row: ro, x: p.x, y: p.y }
    })
    decoBlocks.value = decos.list.map((deco) => {
      const p = decoPos(deco.col_idx, deco.row_idx)
      return { type: 'deco' as const, deco, x: p.x, y: p.y }
    })
  } catch (e: any) {
    ElMessage.error('加载机房布局失败：' + (e?.message || ''))
  }
}

// ============ 添加装饰物 ============

function findEmptyCell(): { row: number; col: number } {
  // 从 (0,0) 向右下扫描，找第一个没有机柜/装饰物占用的格子
  for (let row = 0; row < 20; row++) {
    for (let col = 0; col < 20; col++) {
      if (isCellFree(col, row)) return { row, col }
    }
  }
  return { row: 0, col: 0 }
}

function isCellFree(col: number, row: number, exceptDecoID = -1): boolean {
  for (const b of rackBlocks.value) {
    if (b.col === col && b.row === row) return false
  }
  for (const b of decoBlocks.value) {
    if (b.deco.id === exceptDecoID) continue
    if (
      col >= b.deco.col_idx &&
      col < b.deco.col_idx + b.deco.width &&
      row >= b.deco.row_idx &&
      row < b.deco.row_idx + b.deco.height
    ) {
      return false
    }
  }
  return true
}

async function addDecoration(kind: DecorationKind) {
  if (!props.roomID) {
    ElMessage.warning('请先选择机房')
    return
  }
  const pos = findEmptyCell()
  const defaultLabel: Record<DecorationKind, string> = {
    pillar: '',
    ac: 'AC',
    pdu: 'PDU',
    wall: '',
    door: '入口',
    label: '标签'
  }
  // 墙体默认 1×3（横向 3 格）显得更像墙
  const defaultW = kind === 'wall' ? 3 : 1
  const defaultH = 1
  const draft: Partial<RoomDecoration> = {
    room_id: props.roomID,
    kind,
    label: defaultLabel[kind],
    row_idx: pos.row,
    col_idx: pos.col,
    width: defaultW,
    height: defaultH,
    rotation: 0,
    color: '',
    remark: ''
  }
  try {
    const r = await dcApi.createDecoration(draft)
    const deco: RoomDecoration = {
      id: r.id,
      room_id: props.roomID,
      kind,
      label: draft.label || '',
      row_idx: pos.row,
      col_idx: pos.col,
      width: defaultW,
      height: defaultH,
      rotation: 0,
      color: '',
      remark: ''
    }
    const p = decoPos(pos.col, pos.row)
    decoBlocks.value.push({ type: 'deco', deco, x: p.x, y: p.y })
    savedCount.value++
    emit('changed')
  } catch (e: any) {
    ElMessage.error('添加失败：' + (e?.message || ''))
  }
}

// ============ 拖拽 ============

function onMouseDown(b: Block, _kind: 'rack' | 'deco', e: MouseEvent) {
  if (!canvasEl.value) return
  e.preventDefault()
  const rect = canvasEl.value.getBoundingClientRect()
  dragging.value = { id: itemKey(b) }
  if (b.type === 'rack') {
    dragStart.value = { col: b.col, row: b.row, x: b.x, y: b.y }
  } else {
    dragStart.value = {
      col: b.deco.col_idx,
      row: b.deco.row_idx,
      x: b.x,
      y: b.y
    }
  }
  dragOffset.value = {
    x: e.clientX - rect.left - b.x,
    y: e.clientY - rect.top - b.y
  }
}

function getDraggingBlock(): Block | null {
  if (!dragging.value) return null
  for (const b of rackBlocks.value) {
    if (itemKey(b) === dragging.value.id) return b
  }
  for (const b of decoBlocks.value) {
    if (itemKey(b) === dragging.value.id) return b
  }
  return null
}

function canvasPoint(e: MouseEvent) {
  const rect = canvasEl.value!.getBoundingClientRect()
  return { x: e.clientX - rect.left, y: e.clientY - rect.top }
}

function onCanvasMouseDown(e: MouseEvent) {
  if (batchMode.value && (e.target as HTMLElement).classList.contains('layout-canvas')) {
    const p = canvasPoint(e)
    marquee.value = {
      active: true,
      startX: p.x,
      startY: p.y,
      left: p.x,
      top: p.y,
      width: 0,
      height: 0
    }
    return
  }
}

function onCanvasMouseMove(e: MouseEvent) {
  if (marquee.value.active && canvasEl.value) {
    const p = canvasPoint(e)
    const x1 = Math.min(marquee.value.startX, p.x)
    const y1 = Math.min(marquee.value.startY, p.y)
    const x2 = Math.max(marquee.value.startX, p.x)
    const y2 = Math.max(marquee.value.startY, p.y)
    marquee.value.left = x1
    marquee.value.top = y1
    marquee.value.width = x2 - x1
    marquee.value.height = y2 - y1
    return
  }

  const b = getDraggingBlock()
  if (!b || !canvasEl.value) return
  const rect = canvasEl.value.getBoundingClientRect()
  let nx = e.clientX - rect.left - dragOffset.value.x
  let ny = e.clientY - rect.top - dragOffset.value.y
  if (nx < PADDING) nx = PADDING
  if (ny < PADDING) ny = PADDING
  b.x = nx
  b.y = ny
}

function applyMarqueeSelection(additive: boolean) {
  const m = marquee.value
  if (m.width < 4 && m.height < 4) return

  const x1 = m.left
  const y1 = m.top
  const x2 = m.left + m.width
  const y2 = m.top + m.height

  const hit = new Set<number>()
  for (const b of rackBlocks.value) {
    const cx = b.x + (CELL - 8) / 2
    const cy = b.y + (CELL - 8) / 2
    if (cx >= x1 && cx <= x2 && cy >= y1 && cy <= y2) {
      hit.add(b.rack.id)
    }
  }
  if (hit.size === 0) return

  if (additive) {
    const next = new Set(selectedRackIds.value)
    hit.forEach((id) => next.add(id))
    selectedRackIds.value = next
  } else {
    selectedRackIds.value = hit
  }
}

async function onCanvasMouseUp(e: MouseEvent) {
  if (marquee.value.active) {
    const additive = e.shiftKey
    applyMarqueeSelection(additive)
    marquee.value.active = false
    return
  }

  const b = getDraggingBlock()
  if (!b) return
  dragging.value = null

  const col = Math.max(0, Math.round((b.x - PADDING) / CELL))
  const row = Math.max(0, Math.round((b.y - PADDING) / CELL))

  if (b.type === 'rack') {
    await handleRackDrop(b, col, row)
  } else {
    await handleDecoDrop(b, col, row)
  }
}

async function handleRackDrop(b: RackBlock, col: number, row: number) {
  // 冲突检测：目标格子已被别的机柜占用
  const conflict = rackBlocks.value.find(
    (x) => x.rack.id !== b.rack.id && x.col === col && x.row === row
  )
  if (conflict) {
    const p = rackPos(dragStart.value.col, dragStart.value.row)
    b.x = p.x
    b.y = p.y
    ElMessage.warning(
      `位置 R${row} / C${col} 已被机柜「${conflict.rack.name}」占用`
    )
    return
  }
  // 位置没变
  if (col === (b.rack.col_idx ?? 0) && row === (b.rack.row_idx ?? 0)) {
    const p = rackPos(col, row)
    b.x = p.x
    b.y = p.y
    return
  }
  b.col = col
  b.row = row
  const p = rackPos(col, row)
  b.x = p.x
  b.y = p.y
  try {
    await dcApi.updateRack(b.rack.id, {
      ...b.rack,
      row_idx: row,
      col_idx: col
    })
    b.rack.row_idx = row
    b.rack.col_idx = col
    savedCount.value++
    ElMessage.success(`已移动「${b.rack.name}」到 R${row} / C${col}`)
    emit('changed')
  } catch (e: any) {
    const back = rackPos(dragStart.value.col, dragStart.value.row)
    b.col = dragStart.value.col
    b.row = dragStart.value.row
    b.x = back.x
    b.y = back.y
    ElMessage.error('保存失败：' + (e?.message || ''))
  }
}

async function handleDecoDrop(b: DecoBlock, col: number, row: number) {
  // 位置没变
  if (col === b.deco.col_idx && row === b.deco.row_idx) {
    const p = decoPos(col, row)
    b.x = p.x
    b.y = p.y
    return
  }
  // 装饰物占据多格的话，需要检查整片区域
  for (let dc = 0; dc < b.deco.width; dc++) {
    for (let dr = 0; dr < b.deco.height; dr++) {
      if (!isCellFree(col + dc, row + dr, b.deco.id)) {
        const p = decoPos(dragStart.value.col, dragStart.value.row)
        b.x = p.x
        b.y = p.y
        ElMessage.warning(`位置 R${row + dr} / C${col + dc} 已被占用`)
        return
      }
    }
  }
  b.deco.col_idx = col
  b.deco.row_idx = row
  const p = decoPos(col, row)
  b.x = p.x
  b.y = p.y
  try {
    await dcApi.updateDecoration(b.deco.id, { ...b.deco })
    savedCount.value++
    emit('changed')
  } catch (e: any) {
    const back = decoPos(dragStart.value.col, dragStart.value.row)
    b.deco.col_idx = dragStart.value.col
    b.deco.row_idx = dragStart.value.row
    b.x = back.x
    b.y = back.y
    ElMessage.error('保存失败：' + (e?.message || ''))
  }
}

// ============ 机柜旋转 ============

async function onRotateRack(b: RackBlock) {
  const next = ((b.rack.rotation ?? 0) + 90) % 360
  try {
    await dcApi.updateRack(b.rack.id, { ...b.rack, rotation: next })
    b.rack.rotation = next
    savedCount.value++
    emit('changed')
    ElMessage.success(`「${b.rack.name}」门朝向已设为 ${next}°`)
  } catch (e: any) {
    ElMessage.error('旋转失败：' + (e?.message || ''))
  }
}

// ============ 装饰物菜单 ============

async function onRename(b: DecoBlock) {
  try {
    const { value } = await ElMessageBox.prompt('请输入显示文字', '编辑标签', {
      inputValue: b.deco.label,
      confirmButtonText: '保存',
      cancelButtonText: '取消'
    })
    const newLabel = (value || '').trim()
    if (newLabel === b.deco.label) return
    await dcApi.updateDecoration(b.deco.id, { ...b.deco, label: newLabel })
    b.deco.label = newLabel
    savedCount.value++
    emit('changed')
  } catch {
    // cancel
  }
}

async function onDeleteDeco(b: DecoBlock) {
  try {
    await ElMessageBox.confirm(
      `确认删除${kindNameOf(b.deco.kind)}${b.deco.label ? '「' + b.deco.label + '」' : ''}？`,
      '提示',
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await dcApi.deleteDecoration(b.deco.id)
    decoBlocks.value = decoBlocks.value.filter((x) => x.deco.id !== b.deco.id)
    savedCount.value++
    emit('changed')
  } catch (e: any) {
    ElMessage.error('删除失败：' + (e?.message || ''))
  }
}

function kindNameOf(k: DecorationKind): string {
  const m = toolboxItems.find((t) => t.kind === k)
  return m?.name || k
}
</script>

<style scoped lang="scss">
.tip {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #606266;
  font-size: 12px;
  margin-bottom: 10px;
  padding: 8px 12px;
  background: #ecf5ff;
  border: 1px solid #d9ecff;
  border-radius: 4px;
  .el-icon {
    font-size: 14px;
    color: #409eff;
  }
}
.editor-wrap {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}
.toolbox {
  width: 168px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.toolbox-title {
  font-size: 12px;
  color: #909399;
  margin-bottom: 2px;
}
.tool-card {
  display: grid;
  grid-template-columns: 36px 1fr;
  grid-template-rows: auto auto;
  column-gap: 8px;
  align-items: center;
  padding: 8px 10px;
  background: #fafbfd;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  &:hover {
    border-color: #409eff;
    box-shadow: 0 2px 8px rgba(64, 158, 255, 0.18);
    transform: translateY(-1px);
  }
  .tool-preview {
    grid-row: 1 / 3;
    width: 36px;
    height: 36px;
    border-radius: 4px;
  }
  .tool-name {
    font-size: 13px;
    color: #303133;
    font-weight: 600;
  }
  .tool-hint {
    font-size: 11px;
    color: #909399;
  }
}
.preview-pillar {
  background: linear-gradient(135deg, #909399, #606266);
}
.preview-ac {
  background: linear-gradient(135deg, #67c23a, #5dbe33);
  position: relative;
  &::after {
    content: '';
    position: absolute;
    top: 8px;
    left: 6px;
    right: 6px;
    bottom: 8px;
    background-image: repeating-linear-gradient(
      to bottom,
      rgba(255, 255, 255, 0.4) 0,
      rgba(255, 255, 255, 0.4) 2px,
      transparent 2px,
      transparent 4px
    );
  }
}
.preview-pdu {
  background: linear-gradient(135deg, #e6a23c, #d99a37);
}
.preview-wall {
  background: linear-gradient(135deg, #c0c4cc, #909399);
}
.preview-door {
  background: linear-gradient(135deg, #409eff, #4ec0ff);
}
.preview-label {
  background: linear-gradient(135deg, #f0f2f5, #d6dee8);
  color: #303133;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 18px;
  &::after {
    content: 'T';
  }
}

.batch-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  padding: 8px 10px;
  border-bottom: 1px solid #ebeef5;
  background: #f5f7fa;
}
.batch-count {
  font-size: 12px;
  color: #606266;
  min-width: 72px;
}
.batch-label {
  font-size: 12px;
  color: #909399;
  margin-left: 4px;
}
.canvas-wrap {
  flex: 1;
  max-height: 64vh;
  overflow: auto;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  background: #fafbfd;
  display: flex;
  flex-direction: column;
}
.empty {
  text-align: center;
  color: #909399;
  padding: 60px 0;
  background: #fafbfd;
  border-radius: 4px;
}
.layout-canvas {
  position: relative;
  background-color: #fafbfd;
  background-image: linear-gradient(to right, #e4e7ed 1px, transparent 1px),
    linear-gradient(to bottom, #e4e7ed 1px, transparent 1px);
  user-select: none;
}
.marquee-rect {
  position: absolute;
  border: 1px dashed #409eff;
  background: rgba(64, 158, 255, 0.12);
  pointer-events: none;
  z-index: 20;
}
.axis-label {
  position: absolute;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  color: #909399;
  font-family: 'JetBrains Mono', Consolas, monospace;
  pointer-events: none;
}
.axis-col {
  top: 0;
  height: 32px;
}
.axis-row {
  left: 0;
  width: 32px;
}

.rack-block {
  position: absolute;
  background: linear-gradient(135deg, #409eff 0%, #4ec0ff 100%);
  color: #fff;
  border-radius: 6px;
  cursor: grab;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 4px;
  box-shadow: 0 2px 6px rgba(64, 158, 255, 0.35);
  transition: box-shadow 0.15s, transform 0.15s;
  text-align: center;
  z-index: 2;
  &:hover {
    box-shadow: 0 4px 12px rgba(64, 158, 255, 0.5);
    transform: translateY(-1px);
  }
  &.batch-select-mode {
    cursor: pointer;
  }
  &.selected {
    outline: 3px solid #ffd04b;
    outline-offset: 2px;
    box-shadow:
      0 0 0 2px rgba(255, 208, 75, 0.45),
      0 4px 12px rgba(64, 158, 255, 0.5);
  }
  &.dragging {
    cursor: grabbing;
    opacity: 0.92;
    box-shadow: 0 6px 16px rgba(64, 158, 255, 0.6);
    z-index: 10;
    transition: none;
  }
  .rack-name {
    font-weight: 700;
    font-size: 14px;
    line-height: 1.1;
  }
  .rack-rc {
    font-size: 11px;
    opacity: 0.85;
    margin-top: 2px;
    font-family: 'JetBrains Mono', Consolas, monospace;
  }
  .door-mark {
    position: absolute;
    left: 50%;
    bottom: 3px;
    width: 0;
    height: 0;
    margin-left: -5px;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-bottom: 8px solid rgba(255, 255, 255, 0.95);
    transform-origin: center 10px;
    pointer-events: none;
    filter: drop-shadow(0 1px 1px rgba(0, 0, 0, 0.25));
  }
  .rack-actions {
    position: absolute;
    top: 2px;
    right: 2px;
    display: flex;
    gap: 2px;
    z-index: 3;
  }
  .act-btn {
    width: 22px;
    height: 22px;
    padding: 0;
    min-height: 0;
  }
  .rack-u {
    font-size: 10px;
    opacity: 0.85;
    margin-top: 1px;
  }
}

.deco-block {
  position: absolute;
  border-radius: 6px;
  cursor: grab;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 4px;
  color: #fff;
  font-size: 12px;
  font-weight: 600;
  text-align: center;
  z-index: 1;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.18);
  transition: box-shadow 0.15s;
  &.dragging {
    cursor: grabbing;
    opacity: 0.92;
    z-index: 10;
    transition: none;
  }
  .deco-icon {
    font-size: 22px;
    line-height: 1;
    opacity: 0.95;
  }
  .deco-label {
    margin-top: 4px;
    line-height: 1.1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }
  .deco-actions {
    position: absolute;
    top: 2px;
    right: 2px;
    display: none;
    gap: 2px;
  }
  &:hover .deco-actions {
    display: flex;
  }
  .act-btn {
    width: 22px;
    height: 22px;
    padding: 0;
    min-height: 0;
  }
}
.kind-pillar {
  background: linear-gradient(135deg, #909399 0%, #606266 100%);
}
.kind-ac {
  background: linear-gradient(135deg, #67c23a 0%, #529b29 100%);
}
.kind-pdu {
  background: linear-gradient(135deg, #e6a23c 0%, #cf7e0f 100%);
}
.kind-wall {
  background: repeating-linear-gradient(
    45deg,
    #c0c4cc 0,
    #c0c4cc 6px,
    #a8acb4 6px,
    #a8acb4 12px
  );
  color: #303133;
  text-shadow: 0 1px 0 rgba(255, 255, 255, 0.5);
  .deco-icon {
    color: #606266;
  }
}
.kind-door {
  background: linear-gradient(135deg, #6cb6ff 0%, #409eff 100%);
}
.kind-label {
  background: rgba(255, 255, 255, 0.92);
  color: #303133;
  border: 1px solid #dcdfe6;
}

.footer-tip {
  margin-right: auto;
  color: #67c23a;
  font-size: 12px;
}
</style>
