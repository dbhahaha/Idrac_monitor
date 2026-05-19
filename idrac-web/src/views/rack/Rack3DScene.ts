import * as THREE from 'three'

// 单个机柜在场景中的数据
export interface RackData {
  id: number
  name: string
  unit_count: number
  row_idx: number
  col_idx: number
  /** 门朝向（度），0/90/180/270 */
  rotation?: number
  servers: Array<{
    id: number
    hostname: string
    bmc_ip: string
    brand: string
    u_position?: string
    u_start: number
    u_height: number
    health: string
    conn_status: string
  }>
}

// 装饰物（柱子 / 空调 / PDU / 墙体 / 门 / 标签）
export type DecorationKind = 'pillar' | 'ac' | 'pdu' | 'wall' | 'door' | 'label'
export interface DecorationData {
  id: number
  kind: DecorationKind
  label: string
  row_idx: number
  col_idx: number
  width: number
  height: number
  rotation?: number
  color?: string
}

// 视图常量（单位：unit，对应 Three.js 长度）
const RACK_WIDTH = 0.72
const RACK_DEPTH = 1.1
const U_HEIGHT = 0.05
const RACK_GAP_X_DEFAULT = 0
const RACK_GAP_Z_DEFAULT = 1.1
const FLOOR_PADDING = 2.4

// 健康指示灯
const COLOR_LED: Record<string, number> = {
  ok: 0x52ffb3,
  warning: 0xffb547,
  critical: 0xff4d6d,
  unknown: 0x8a96a8
}

// 主体配色：深空蓝紫科技风
const COLOR_BG_TOP = 0x0a1130
const COLOR_BG_BOT = 0x1c2452
const COLOR_FOG = 0x141a35
const COLOR_FLOOR = 0x0a1126
const COLOR_FLOOR_TILE = 0x121a36
const COLOR_FLOOR_TILE_LIGHT = 0x1a2447
const COLOR_GRID_LINE = 0x3a86ff
const COLOR_RACK_FRAME = 0x2a3149
const COLOR_RACK_FRAME_EDGE = 0x4ec0ff
const COLOR_RACK_TOP = 0x1b2138
const COLOR_RACK_INNER = 0x1a2240
const COLOR_RACK_RAIL = 0xc0d8ff
const COLOR_GLASS_DOOR = 0x0e2447
const COLOR_SERVER_BODY = 0x202735
const COLOR_SERVER_FACE = 0x354159
const COLOR_DRIVE_BAY = 0x141a26
const COLOR_DRIVE_BAY_HL = 0x26344e
const COLOR_BRAND_PLATE = 0x101632

function serverStatus(s: { health: string; conn_status: string }): string {
  if (s.conn_status === 'fail') return 'critical'
  if (s.health === 'critical' || s.health === 'warning' || s.health === 'ok') return s.health
  if (s.conn_status === 'ok') return 'ok'
  return 'unknown'
}

function effectiveUStart(s: { u_start: number; u_position?: string }): number {
  const st = Number(s.u_start)
  if (st >= 1) return st
  const raw = (s.u_position || '').trim()
  if (!raw) return 0
  const m = raw.match(/U?\s*(\d+)/i)
  if (!m) return 0
  const n = parseInt(m[1], 10)
  return n >= 1 ? n : 0
}

export interface ServerPickInfo {
  rackID: number
  rackName: string
  serverID: number
  hostname: string
  bmcIP: string
  brand: string
  health: string
  uStart: number
  uHeight: number
}

interface PickableUserData extends ServerPickInfo {
  hoverGroup: THREE.Object3D[]
}

export class Rack3DScene {
  private container: HTMLElement
  private scene: THREE.Scene
  private camera: THREE.PerspectiveCamera
  private renderer: THREE.WebGLRenderer
  private raycaster = new THREE.Raycaster()
  private mouse = new THREE.Vector2()

  private animationId = 0
  private clock = new THREE.Clock()
  private pickables: THREE.Object3D[] = []
  private hoveredGroup: THREE.Object3D[] | null = null
  private hoveredOrig: Array<{
    mat: THREE.MeshStandardMaterial
    emissive: THREE.Color
    emissiveIntensity: number
  }> = []

  // 装饰动画对象
  private animatedLeds: Array<{ mesh: THREE.Mesh; phase: number; baseIntensity: number }> = []
  private gridLines: THREE.LineSegments | null = null
  private starField: THREE.Points | null = null

  // 机柜布局间距（运行时可调）
  private gapX = RACK_GAP_X_DEFAULT
  private gapZ = RACK_GAP_Z_DEFAULT
  private lastRacks: RackData[] = []
  private lastDecos: DecorationData[] = []

  // 摄像机
  private camRadius = 14
  private camTheta = Math.PI / 4
  private camPhi = Math.PI / 3.2
  private camTarget = new THREE.Vector3(0, 1.2, 0)
  private isDragging = false
  private dragStartX = 0
  private dragStartY = 0

  onServerClick?: (info: ServerPickInfo) => void
  onServerHover?: (info: ServerPickInfo | null) => void

  constructor(container: HTMLElement) {
    this.container = container

    this.scene = new THREE.Scene()
    this.scene.background = this.makeGradientBackground()
    this.scene.fog = new THREE.Fog(COLOR_FOG, 22, 70)

    const aspect = container.clientWidth / container.clientHeight
    this.camera = new THREE.PerspectiveCamera(45, aspect, 0.1, 200)

    this.renderer = new THREE.WebGLRenderer({ antialias: true, alpha: false })
    this.renderer.setPixelRatio(window.devicePixelRatio)
    this.renderer.setSize(container.clientWidth, container.clientHeight)
    this.renderer.shadowMap.enabled = true
    this.renderer.shadowMap.type = THREE.PCFSoftShadowMap
    this.renderer.outputColorSpace = THREE.SRGBColorSpace
    this.renderer.toneMapping = THREE.ACESFilmicToneMapping
    this.renderer.toneMappingExposure = 1.25
    container.appendChild(this.renderer.domElement)

    this.setupLights()
    this.addStarField()
    this.bindEvents()
    this.updateCamera()
    this.startAnimation()
  }

  /** 顶部深蓝 → 中部紫蓝 → 底部稍亮的渐变背景纹理 */
  private makeGradientBackground(): THREE.CanvasTexture {
    const canvas = document.createElement('canvas')
    canvas.width = 16
    canvas.height = 256
    const ctx = canvas.getContext('2d')!
    const grd = ctx.createLinearGradient(0, 0, 0, 256)
    grd.addColorStop(0, '#0a1130')
    grd.addColorStop(0.45, '#16204a')
    grd.addColorStop(0.78, '#1c2452')
    grd.addColorStop(1, '#221b46')
    ctx.fillStyle = grd
    ctx.fillRect(0, 0, 16, 256)
    const tex = new THREE.CanvasTexture(canvas)
    tex.minFilter = THREE.LinearFilter
    tex.magFilter = THREE.LinearFilter
    return tex
  }

  private setupLights() {
    // 环境光：整体提亮，避免机柜内部死黑
    const ambient = new THREE.AmbientLight(0x9eb8ff, 0.95)
    this.scene.add(ambient)

    // 半球光：冷蓝顶 / 紫底，加强用于补天空色
    const hemi = new THREE.HemisphereLight(0xb6d2ff, 0x3a2a5e, 0.9)
    hemi.position.set(0, 20, 0)
    this.scene.add(hemi)

    // 头顶主灯（冷白）
    const key = new THREE.DirectionalLight(0xffffff, 1.05)
    key.position.set(8, 20, 6)
    key.castShadow = true
    key.shadow.mapSize.set(2048, 2048)
    key.shadow.camera.left = -16
    key.shadow.camera.right = 16
    key.shadow.camera.top = 16
    key.shadow.camera.bottom = -16
    key.shadow.bias = -0.0005
    this.scene.add(key)

    // 左前补光（青色辉光）
    const fillCyan = new THREE.PointLight(0x3afff5, 1.3, 22, 2)
    fillCyan.position.set(-6, 4, 8)
    this.scene.add(fillCyan)

    // 右后补光（紫色辉光）
    const fillPurple = new THREE.PointLight(0xb84dff, 1.2, 24, 2)
    fillPurple.position.set(8, 5, -8)
    this.scene.add(fillPurple)

    // 中央天顶射灯（让机柜顶部高光更突出）
    const top = new THREE.SpotLight(0xffffff, 1.5, 30, Math.PI / 4, 0.5, 1.5)
    top.position.set(0, 16, 0)
    top.target.position.set(0, 0, 0)
    this.scene.add(top)
    this.scene.add(top.target)
  }

  /** 远处星点装饰，营造太空/数据中心夜景 */
  private addStarField() {
    const count = 320
    const geo = new THREE.BufferGeometry()
    const pos = new Float32Array(count * 3)
    for (let i = 0; i < count; i++) {
      const r = 35 + Math.random() * 25
      const theta = Math.random() * Math.PI * 2
      const phi = Math.acos(2 * Math.random() - 1)
      pos[i * 3] = r * Math.sin(phi) * Math.cos(theta)
      pos[i * 3 + 1] = Math.abs(r * Math.cos(phi)) + 4
      pos[i * 3 + 2] = r * Math.sin(phi) * Math.sin(theta)
    }
    geo.setAttribute('position', new THREE.BufferAttribute(pos, 3))
    const mat = new THREE.PointsMaterial({
      color: 0x9ec5ff,
      size: 0.06,
      transparent: true,
      opacity: 0.85,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
      sizeAttenuation: true
    })
    this.starField = new THREE.Points(geo, mat)
    this.scene.add(this.starField)
  }

  private bindEvents() {
    const dom = this.renderer.domElement
    dom.addEventListener('mousedown', this.onMouseDown)
    dom.addEventListener('mousemove', this.onMouseMove)
    dom.addEventListener('mouseup', this.onMouseUp)
    dom.addEventListener('mouseleave', this.onMouseUp)
    dom.addEventListener('wheel', this.onWheel, { passive: false })
    dom.addEventListener('click', this.onClick)
    window.addEventListener('resize', this.onResize)
  }

  private onMouseDown = (e: MouseEvent) => {
    this.isDragging = true
    this.dragStartX = e.clientX
    this.dragStartY = e.clientY
  }
  private onMouseUp = () => {
    this.isDragging = false
  }
  private onMouseMove = (e: MouseEvent) => {
    if (this.isDragging) {
      const dx = e.clientX - this.dragStartX
      const dy = e.clientY - this.dragStartY
      this.dragStartX = e.clientX
      this.dragStartY = e.clientY
      this.camTheta -= dx * 0.005
      this.camPhi -= dy * 0.005
      this.camPhi = Math.max(0.15, Math.min(Math.PI / 2 - 0.05, this.camPhi))
      this.updateCamera()
    } else {
      const rect = this.renderer.domElement.getBoundingClientRect()
      this.mouse.x = ((e.clientX - rect.left) / rect.width) * 2 - 1
      this.mouse.y = -((e.clientY - rect.top) / rect.height) * 2 + 1
      this.pickHover()
    }
  }
  private onWheel = (e: WheelEvent) => {
    e.preventDefault()
    this.camRadius += e.deltaY * 0.012
    this.camRadius = Math.max(4, Math.min(50, this.camRadius))
    this.updateCamera()
  }
  private onClick = () => {
    if (this.hoveredGroup && this.hoveredGroup.length > 0) {
      const info = (this.hoveredGroup[0] as any).userData as PickableUserData
      if (info) this.onServerClick?.(info)
    }
  }
  private onResize = () => {
    if (!this.container) return
    const w = this.container.clientWidth
    const h = this.container.clientHeight
    this.camera.aspect = w / h
    this.camera.updateProjectionMatrix()
    this.renderer.setSize(w, h)
  }

  private updateCamera() {
    const x = this.camTarget.x + this.camRadius * Math.sin(this.camPhi) * Math.cos(this.camTheta)
    const y = this.camTarget.y + this.camRadius * Math.cos(this.camPhi)
    const z = this.camTarget.z + this.camRadius * Math.sin(this.camPhi) * Math.sin(this.camTheta)
    this.camera.position.set(x, y, z)
    this.camera.lookAt(this.camTarget)
  }

  private pickHover() {
    this.raycaster.setFromCamera(this.mouse, this.camera)
    const intersects = this.raycaster.intersectObjects(this.pickables, false)
    const newPick = intersects.length > 0 ? intersects[0].object : null
    const newGroup =
      newPick && (newPick as any).userData && (newPick as any).userData.hoverGroup
        ? ((newPick as any).userData as PickableUserData).hoverGroup
        : null

    if (newGroup && this.hoveredGroup && newGroup[0] === this.hoveredGroup[0]) return

    if (this.hoveredOrig.length > 0) {
      for (const r of this.hoveredOrig) {
        r.mat.emissive.copy(r.emissive)
        r.mat.emissiveIntensity = r.emissiveIntensity
      }
      this.hoveredOrig = []
    }

    this.hoveredGroup = newGroup
    if (newGroup) {
      for (const obj of newGroup) {
        const mesh = obj as THREE.Mesh
        const mat = mesh.material as THREE.MeshStandardMaterial
        if (!mat || !mat.emissive) continue
        this.hoveredOrig.push({
          mat,
          emissive: mat.emissive.clone(),
          emissiveIntensity: mat.emissiveIntensity ?? 0
        })
        mat.emissive = new THREE.Color(0x4ec0ff)
        mat.emissiveIntensity = 0.85
      }
      const info = (newGroup[0] as any).userData as PickableUserData
      this.onServerHover?.(info ?? null)
      this.renderer.domElement.style.cursor = 'pointer'
    } else {
      this.onServerHover?.(null)
      this.renderer.domElement.style.cursor = ''
    }
  }

  /** 动态调整机柜列间距 / 行间距并立刻重排 */
  setGap(gapX: number, gapZ: number) {
    const gx = Math.max(0, gapX)
    const gz = Math.max(0, gapZ)
    if (gx === this.gapX && gz === this.gapZ) return
    this.gapX = gx
    this.gapZ = gz
    if (this.lastRacks.length > 0 || this.lastDecos.length > 0) {
      this.render(this.lastRacks, this.lastDecos)
    }
  }

  render(racks: RackData[], decorations: DecorationData[] = []) {
    this.clearScene()
    this.lastRacks = racks || []
    this.lastDecos = decorations || []
    if ((!racks || racks.length === 0) && (!decorations || decorations.length === 0)) {
      this.addFloor(12, 12, RACK_WIDTH, RACK_DEPTH, 0, 0)
      return
    }

    // —— 机柜：处理重复 (row_idx, col_idx)，自动错开 col 避免重叠
    const occupied = new Set<string>()
    const placed: Array<{ rack: RackData; row: number; col: number }> = []
    for (const r of racks || []) {
      let row = Number.isFinite(r.row_idx) ? r.row_idx : 0
      let col = Number.isFinite(r.col_idx) ? r.col_idx : 0
      let key = `${row}_${col}`
      while (occupied.has(key)) {
        col += 1
        key = `${row}_${col}`
      }
      occupied.add(key)
      placed.push({ rack: r, row, col })
    }

    // —— 计算整体包围盒（含装饰物）
    let minRow = Infinity
    let maxRow = -Infinity
    let minCol = Infinity
    let maxCol = -Infinity
    for (const p of placed) {
      if (p.row < minRow) minRow = p.row
      if (p.row > maxRow) maxRow = p.row
      if (p.col < minCol) minCol = p.col
      if (p.col > maxCol) maxCol = p.col
    }
    for (const d of decorations) {
      const r0 = d.row_idx
      const c0 = d.col_idx
      const r1 = d.row_idx + Math.max(1, d.height) - 1
      const c1 = d.col_idx + Math.max(1, d.width) - 1
      if (r0 < minRow) minRow = r0
      if (r1 > maxRow) maxRow = r1
      if (c0 < minCol) minCol = c0
      if (c1 > maxCol) maxCol = c1
    }
    if (!Number.isFinite(minRow)) {
      minRow = 0
      maxRow = 0
      minCol = 0
      maxCol = 0
    }
    const colsCount = maxCol - minCol + 1
    const rowsCount = maxRow - minRow + 1

    const cellW = RACK_WIDTH + this.gapX
    const cellD = RACK_DEPTH + this.gapZ

    const totalW = Math.max(colsCount * cellW + FLOOR_PADDING * 2, 8)
    const totalD = Math.max(rowsCount * cellD + FLOOR_PADDING * 2, 8)
    const originX = -((colsCount - 1) * cellW) / 2
    const originZ = -((rowsCount - 1) * cellD) / 2
    // 地板的"格子"与机柜底座保持一致：让每个机柜刚好落在一格中心
    this.addFloor(totalW, totalD, cellW, cellD, originX, originZ)

    // 机柜（按绝对 row/col 渲染，保留空缺）
    for (const p of placed) {
      const x = originX + (p.col - minCol) * cellW
      const z = originZ + (p.row - minRow) * cellD
      this.addRack(p.rack, x, z)
    }

    // 装饰物（按 row_idx/col_idx 渲染，多格的装饰物以左上为锚点居中）
    for (const d of decorations) {
      const w = Math.max(1, d.width)
      const h = Math.max(1, d.height)
      const cx = d.col_idx + (w - 1) / 2
      const cz = d.row_idx + (h - 1) / 2
      const x = originX + (cx - minCol) * cellW
      const z = originZ + (cz - minRow) * cellD
      this.addDecoration(d, x, z, w * cellW, h * cellD)
    }

    // 自适应相机距离
    const span = Math.max(totalW, totalD)
    this.camRadius = Math.max(8, span * 0.95)
    this.camTarget.set(0, 1.2, 0)
    this.updateCamera()
  }

  /**
   * 地板：深色镜面 + 与机柜横向对齐的正方形瓷砖 + HUD 装饰环
   * 瓷砖采用正方形，边长 = 机柜横向单元格大小 (cellW)，让每个机柜横向刚好占一格。
   * alignX / alignZ 是机柜组中"第一个格子中心"的世界坐标，瓷砖以此为锚点扩展。
   */
  private addFloor(
    w: number,
    d: number,
    cellW: number,
    _cellD: number,
    alignX: number,
    alignZ: number
  ) {
    // 1. 主地板（暗色，有一点反光）
    const geo = new THREE.PlaneGeometry(w, d)
    const mat = new THREE.MeshStandardMaterial({
      color: COLOR_FLOOR,
      roughness: 0.5,
      metalness: 0.5
    })
    const mesh = new THREE.Mesh(geo, mat)
    mesh.rotation.x = -Math.PI / 2
    mesh.receiveShadow = true
    this.scene.add(mesh)

    // 2. 用正方形瓷砖，边长 = cellW，向四周扩展直到覆盖地板
    const tile = cellW
    const xCenters: number[] = []
    {
      let x = alignX
      while (x > -w / 2 - tile / 2) x -= tile
      x += tile
      for (; x <= w / 2 + tile / 2; x += tile) xCenters.push(x)
    }
    const zCenters: number[] = []
    {
      let z = alignZ
      while (z > -d / 2 - tile / 2) z -= tile
      z += tile
      for (; z <= d / 2 + tile / 2; z += tile) zCenters.push(z)
    }

    // 3. 棋盘瓷砖
    const tileGeo = new THREE.PlaneGeometry(tile * 0.95, tile * 0.95)
    const tileMat1 = new THREE.MeshStandardMaterial({
      color: COLOR_FLOOR_TILE,
      roughness: 0.55,
      metalness: 0.4
    })
    const tileMat2 = new THREE.MeshStandardMaterial({
      color: COLOR_FLOOR_TILE_LIGHT,
      roughness: 0.55,
      metalness: 0.4
    })
    for (let r = 0; r < zCenters.length; r++) {
      for (let c = 0; c < xCenters.length; c++) {
        const m = (r + c) % 2 === 0 ? tileMat1 : tileMat2
        const t = new THREE.Mesh(tileGeo, m)
        t.rotation.x = -Math.PI / 2
        t.position.set(xCenters[c], 0.001, zCenters[r])
        t.receiveShadow = true
        this.scene.add(t)
      }
    }

    // 4. 网格线（与瓷砖完全对齐）
    this.addGridLines(w, d, tile, tile, alignX, alignZ)

    // 4. HUD 装饰环（外圈两层柔光圆环）
    const outerR = Math.max(w, d) * 0.55
    const ringGeo1 = new THREE.RingGeometry(outerR, outerR + 0.1, 96)
    const ringMat1 = new THREE.MeshBasicMaterial({
      color: 0x4ec0ff,
      transparent: true,
      opacity: 0.55,
      side: THREE.DoubleSide
    })
    const ring1 = new THREE.Mesh(ringGeo1, ringMat1)
    ring1.rotation.x = -Math.PI / 2
    ring1.position.y = 0.005
    this.scene.add(ring1)

    const ringGeo2 = new THREE.RingGeometry(outerR + 0.5, outerR + 0.55, 96)
    const ringMat2 = new THREE.MeshBasicMaterial({
      color: 0xb84dff,
      transparent: true,
      opacity: 0.35,
      side: THREE.DoubleSide
    })
    const ring2 = new THREE.Mesh(ringGeo2, ringMat2)
    ring2.rotation.x = -Math.PI / 2
    ring2.position.y = 0.006
    this.scene.add(ring2)

    // 5. 四角 HUD 角标
    const cornerR = Math.max(w, d) * 0.45
    for (let i = 0; i < 4; i++) {
      const ang = (Math.PI / 2) * i + Math.PI / 4
      const cx = Math.cos(ang) * cornerR
      const cz = Math.sin(ang) * cornerR
      const arcGeo = new THREE.RingGeometry(cornerR - 0.05, cornerR + 0.05, 8, 1, ang - 0.2, 0.4)
      const arcMat = new THREE.MeshBasicMaterial({
        color: 0x4ec0ff,
        transparent: true,
        opacity: 0.8,
        side: THREE.DoubleSide
      })
      const arc = new THREE.Mesh(arcGeo, arcMat)
      arc.rotation.x = -Math.PI / 2
      arc.position.y = 0.007
      this.scene.add(arc)
      // 角标点（不要让 lint 报 unused）
      void cx
      void cz
    }
  }

  /**
   * 青色发光网格线（与机柜单元格对齐）。
   * 线位于"瓷砖边界"，即每个机柜底座的四条边正好落在线上。
   */
  private addGridLines(
    w: number,
    d: number,
    cellW: number,
    cellD: number,
    alignX: number,
    alignZ: number
  ) {
    const positions: number[] = []
    // 竖线 x 坐标：从 alignX - cellW/2 出发，向左右扩展，直到覆盖 [-w/2, w/2]
    const verts: number[] = []
    {
      let x = alignX - cellW / 2
      while (x > -w / 2 - 1e-6) x -= cellW
      x += cellW
      for (; x <= w / 2 + 1e-6; x += cellW) verts.push(x)
    }
    // 横线 z 坐标
    const horizs: number[] = []
    {
      let z = alignZ - cellD / 2
      while (z > -d / 2 - 1e-6) z -= cellD
      z += cellD
      for (; z <= d / 2 + 1e-6; z += cellD) horizs.push(z)
    }
    const xMin = verts[0] ?? -w / 2
    const xMax = verts[verts.length - 1] ?? w / 2
    const zMin = horizs[0] ?? -d / 2
    const zMax = horizs[horizs.length - 1] ?? d / 2
    // 横线
    for (const z of horizs) {
      positions.push(xMin, 0.005, z, xMax, 0.005, z)
    }
    // 竖线
    for (const x of verts) {
      positions.push(x, 0.005, zMin, x, 0.005, zMax)
    }
    const geo = new THREE.BufferGeometry()
    geo.setAttribute('position', new THREE.BufferAttribute(new Float32Array(positions), 3))
    const mat = new THREE.LineBasicMaterial({
      color: COLOR_GRID_LINE,
      transparent: true,
      opacity: 0.32
    })
    this.gridLines = new THREE.LineSegments(geo, mat)
    this.scene.add(this.gridLines)
  }

  /** 单台机柜：金属机架 + 玻璃门 + LED 顶饰 */
  private addRack(rack: RackData, x: number, z: number) {
    const u = rack.unit_count || 42
    const baseH = 0.07
    const topH = 0.1
    const innerH = u * U_HEIGHT
    const rackH = innerH + baseH + topH

    const group = new THREE.Group()
    group.position.set(x, rackH / 2, z)
    const rot = rack.rotation ?? 0
    if (rot) {
      group.rotation.y = (rot * Math.PI) / 180
    }

    // —— 1. 四根立柱
    const postW = 0.045
    const postGeo = new THREE.BoxGeometry(postW, rackH, postW)
    const frameMat = new THREE.MeshStandardMaterial({
      color: COLOR_RACK_FRAME,
      roughness: 0.35,
      metalness: 0.85
    })
    const posts: Array<[number, number]> = [
      [-RACK_WIDTH / 2 + postW / 2, -RACK_DEPTH / 2 + postW / 2],
      [RACK_WIDTH / 2 - postW / 2, -RACK_DEPTH / 2 + postW / 2],
      [-RACK_WIDTH / 2 + postW / 2, RACK_DEPTH / 2 - postW / 2],
      [RACK_WIDTH / 2 - postW / 2, RACK_DEPTH / 2 - postW / 2]
    ]
    for (const [px, pz] of posts) {
      const post = new THREE.Mesh(postGeo, frameMat)
      post.position.set(px, 0, pz)
      post.castShadow = true
      group.add(post)
    }

    // —— 2. 顶 / 底盖
    const topMat = new THREE.MeshStandardMaterial({
      color: COLOR_RACK_TOP,
      roughness: 0.3,
      metalness: 0.85,
      emissive: 0x101a40,
      emissiveIntensity: 0.4
    })
    const capGeo = new THREE.BoxGeometry(RACK_WIDTH, topH, RACK_DEPTH)
    const topCap = new THREE.Mesh(capGeo, topMat)
    topCap.position.set(0, rackH / 2 - topH / 2, 0)
    topCap.castShadow = true
    group.add(topCap)

    const botCap = new THREE.Mesh(
      new THREE.BoxGeometry(RACK_WIDTH, baseH, RACK_DEPTH),
      new THREE.MeshStandardMaterial({
        color: COLOR_RACK_TOP,
        roughness: 0.4,
        metalness: 0.75
      })
    )
    botCap.position.set(0, -rackH / 2 + baseH / 2, 0)
    botCap.castShadow = true
    group.add(botCap)

    // —— 3. 机柜顶部 LED 灯条（动画呼吸）
    const ledStripGeo = new THREE.BoxGeometry(RACK_WIDTH * 0.65, 0.014, 0.022)
    const ledStripMat = new THREE.MeshStandardMaterial({
      color: 0x4ec0ff,
      emissive: 0x4ec0ff,
      emissiveIntensity: 1.8,
      roughness: 0.2
    })
    const ledStrip = new THREE.Mesh(ledStripGeo, ledStripMat)
    ledStrip.position.set(0, rackH / 2 + 0.005, 0)
    group.add(ledStrip)
    this.animatedLeds.push({ mesh: ledStrip, phase: Math.random() * Math.PI * 2, baseIntensity: 1.8 })

    // —— 4. 顶部品牌徽章（圆形发光 dot）
    const badgeGeo = new THREE.CircleGeometry(0.04, 24)
    const badgeMat = new THREE.MeshStandardMaterial({
      color: 0xb84dff,
      emissive: 0xb84dff,
      emissiveIntensity: 1.5,
      roughness: 0.2,
      side: THREE.DoubleSide
    })
    const badge = new THREE.Mesh(badgeGeo, badgeMat)
    badge.position.set(0, rackH / 2 + 0.001, RACK_DEPTH / 2 - 0.08)
    badge.rotation.x = -Math.PI / 2
    group.add(badge)
    this.animatedLeds.push({ mesh: badge, phase: Math.random() * Math.PI * 2, baseIntensity: 1.5 })

    // —— 5. 内部侧板/顶底板：不做完整实体盒子，否则从背面会遮住服务器后面板。
    const innerPanelMat = new THREE.MeshStandardMaterial({
      color: COLOR_RACK_INNER,
      roughness: 0.8,
      metalness: 0.35,
      emissive: 0x18234a,
      emissiveIntensity: 0.5,
      transparent: true,
      opacity: 0.72,
      depthWrite: false
    })
    const sidePanelGeo = new THREE.BoxGeometry(0.012, innerH, RACK_DEPTH - 0.1)
    const leftInner = new THREE.Mesh(sidePanelGeo, innerPanelMat)
    leftInner.position.set(-RACK_WIDTH / 2 + 0.055, 0, 0)
    group.add(leftInner)
    const rightInner = new THREE.Mesh(sidePanelGeo, innerPanelMat)
    rightInner.position.set(RACK_WIDTH / 2 - 0.055, 0, 0)
    group.add(rightInner)
    const shelfGeo = new THREE.BoxGeometry(RACK_WIDTH - 0.12, 0.012, RACK_DEPTH - 0.1)
    const topInner = new THREE.Mesh(shelfGeo, innerPanelMat)
    topInner.position.set(0, innerH / 2 - 0.006, 0)
    group.add(topInner)
    const bottomInner = new THREE.Mesh(shelfGeo, innerPanelMat)
    bottomInner.position.set(0, -innerH / 2 + 0.006, 0)
    group.add(bottomInner)
    const rearGlowGeo = new THREE.PlaneGeometry(RACK_WIDTH - 0.14, innerH)
    const innerMat = new THREE.MeshStandardMaterial({
      color: COLOR_RACK_INNER,
      roughness: 0.85,
      emissive: 0x18234a,
      emissiveIntensity: 0.35,
      transparent: true,
      opacity: 0.08,
      depthWrite: false,
      side: THREE.DoubleSide
    })
    const rearGlow = new THREE.Mesh(rearGlowGeo, innerMat)
    rearGlow.position.set(0, 0, -RACK_DEPTH / 2 + 0.04)
    group.add(rearGlow)

    // —— 6. 两侧 U 位导轨（金属）
    this.addRailLabels(group, innerH)
    this.addRackPowerBus(group, innerH)

    // —— 7. 机柜名字铭牌（顶部漂浮，glow 描边）
    this.addSpriteLabel(
      group,
      rack.name,
      0,
      rackH / 2 + 0.28,
      0,
      'rgba(13, 22, 50, 0.92)',
      '#79e8ff',
      '#4ec0ff'
    )

    // —— 8. 服务器
    const innerD = RACK_DEPTH - 0.08
    const serverD = RACK_DEPTH - 0.12
    const serverZFront = innerD / 2 - serverD / 2 + 0.005
    const innerYBottom = -innerH / 2

    const sortedServers = [...(rack.servers || [])].sort(
      (a, b) => effectiveUStart(b) - effectiveUStart(a)
    )

    for (const s of sortedServers) {
      const u0 = effectiveUStart(s)
      if (!u0 || u0 < 1) continue
      const uH = Math.max(1, s.u_height || 1)
      this.addServer(group, s, innerYBottom, u0, uH, serverZFront, serverD, rack)
    }

    // —— 9. 机柜内部柔光：顶部 + 中部 + 底部，避免空 U 位漆黑一片
    const innerTopLight = new THREE.PointLight(0xbfdcff, 0.9, 2.0, 1.2)
    innerTopLight.position.set(0, innerH / 2 - 0.08, 0.18)
    group.add(innerTopLight)
    const innerBotLight = new THREE.PointLight(0xb0d0ff, 0.7, 1.8, 1.4)
    innerBotLight.position.set(0, -innerH / 2 + 0.08, 0.18)
    group.add(innerBotLight)

    // —— 10. 前玻璃门（极轻反光膜 + 金属边框，能看清内部）
    this.addGlassDoor(group, RACK_WIDTH, innerH + 0.01, RACK_DEPTH / 2 - 0.005)

    // —— 10. 底座装饰条
    const baseStripeGeo = new THREE.BoxGeometry(RACK_WIDTH * 0.85, 0.008, 0.016)
    const baseStripeMat = new THREE.MeshStandardMaterial({
      color: 0x4ec0ff,
      emissive: 0x4ec0ff,
      emissiveIntensity: 1.4,
      roughness: 0.3
    })
    const baseStripe = new THREE.Mesh(baseStripeGeo, baseStripeMat)
    baseStripe.position.set(0, -rackH / 2 + baseH + 0.004, RACK_DEPTH / 2 - 0.01)
    group.add(baseStripe)

    this.scene.add(group)
  }

  /**
   * 玻璃前门：只画"门框 + 把手"，门玻璃几乎完全透明，
   * 这样既保留机柜质感，又能清楚看到内部服务器面板。
   */
  private addGlassDoor(parent: THREE.Group, w: number, h: number, z: number) {
    // 极轻的反光玻璃膜（仅暗示玻璃存在；opacity 0.06）
    const doorGeo = new THREE.PlaneGeometry(w - 0.06, h - 0.01)
    const doorMat = new THREE.MeshBasicMaterial({
      color: 0x9ed4ff,
      transparent: true,
      opacity: 0.06,
      side: THREE.FrontSide,
      depthWrite: false
    })
    const door = new THREE.Mesh(doorGeo, doorMat)
    door.position.set(0, 0, z)
    parent.add(door)

    // 玻璃门金属边框（描边）
    const frameTH = 0.006
    const frameMat = new THREE.MeshStandardMaterial({
      color: COLOR_RACK_FRAME_EDGE,
      emissive: 0x4ec0ff,
      emissiveIntensity: 0.6,
      roughness: 0.3,
      metalness: 0.7
    })
    const fW = w - 0.04
    const fH = h
    const topBar = new THREE.Mesh(new THREE.BoxGeometry(fW, frameTH, 0.012), frameMat)
    topBar.position.set(0, fH / 2 - frameTH / 2, z + 0.005)
    parent.add(topBar)
    const botBar = new THREE.Mesh(new THREE.BoxGeometry(fW, frameTH, 0.012), frameMat)
    botBar.position.set(0, -fH / 2 + frameTH / 2, z + 0.005)
    parent.add(botBar)
    const leftBar = new THREE.Mesh(new THREE.BoxGeometry(frameTH, fH, 0.012), frameMat)
    leftBar.position.set(-fW / 2 + frameTH / 2, 0, z + 0.005)
    parent.add(leftBar)
    const rightBar = new THREE.Mesh(new THREE.BoxGeometry(frameTH, fH, 0.012), frameMat)
    rightBar.position.set(fW / 2 - frameTH / 2, 0, z + 0.005)
    parent.add(rightBar)

    // 门把手（右侧）
    const handleGeo = new THREE.BoxGeometry(0.008, h * 0.18, 0.016)
    const handleMat = new THREE.MeshStandardMaterial({
      color: 0x8aafd6,
      roughness: 0.25,
      metalness: 0.9
    })
    const handle = new THREE.Mesh(handleGeo, handleMat)
    handle.position.set(fW / 2 - 0.05, 0, z + 0.012)
    parent.add(handle)
  }

  private addServer(
    rackGroup: THREE.Group,
    s: RackData['servers'][number],
    innerYBottom: number,
    u0: number,
    uH: number,
    serverZFront: number,
    serverD: number,
    rack: RackData
  ) {
    const totalH = uH * U_HEIGHT - 0.004
    const yBase = innerYBottom + (u0 - 1) * U_HEIGHT
    const yCenter = yBase + (uH * U_HEIGHT) / 2

    const sg = new THREE.Group()
    sg.position.set(0, yCenter, serverZFront)
    rackGroup.add(sg)

    const sw = RACK_WIDTH - 0.13
    const sd = serverD

    // 服务器主壳体：深色金属机箱，前后面板单独建模，避免像平面贴片。
    const bodyMat = new THREE.MeshStandardMaterial({
      color: COLOR_SERVER_BODY,
      roughness: 0.38,
      metalness: 0.68,
      emissive: 0x0b1220,
      emissiveIntensity: 0.18
    })
    const body = new THREE.Mesh(new THREE.BoxGeometry(sw, totalH, sd), bodyMat)
    body.castShadow = true
    body.receiveShadow = true
    sg.add(body)

    // 正面面板
    const faceMat = new THREE.MeshStandardMaterial({
      color: COLOR_SERVER_FACE,
      roughness: 0.32,
      metalness: 0.72,
      emissive: 0x111b2f,
      emissiveIntensity: 0.28
    })
    const faceT = 0.012
    const face = new THREE.Mesh(
      new THREE.BoxGeometry(sw - 0.01, totalH - 0.004, faceT),
      faceMat
    )
    face.position.set(0, 0, sd / 2 - faceT / 2)
    sg.add(face)

    // 背面面板：端口、电源、风扇区域都贴在这里，旋转视角时能看到设备背部。
    const rear = new THREE.Mesh(
      new THREE.BoxGeometry(sw - 0.014, totalH - 0.006, faceT),
      new THREE.MeshStandardMaterial({
        color: 0x222b3b,
        roughness: 0.36,
        metalness: 0.78,
        emissive: 0x0b1322,
        emissiveIntensity: 0.2
      })
    )
    rear.position.set(0, 0, -sd / 2 + faceT / 2)
    sg.add(rear)

    // 顶/底金属细条
    const trimMat = new THREE.MeshStandardMaterial({
      color: 0x9ba8bd,
      roughness: 0.25,
      metalness: 0.9
    })
    const trimGeo = new THREE.BoxGeometry(sw - 0.01, 0.004, faceT + 0.004)
    const trimTop = new THREE.Mesh(trimGeo, trimMat)
    trimTop.position.set(0, totalH / 2 - 0.002, sd / 2 - faceT / 2 + 0.002)
    sg.add(trimTop)
    const trimBot = new THREE.Mesh(trimGeo, trimMat)
    trimBot.position.set(0, -totalH / 2 + 0.002, sd / 2 - faceT / 2 + 0.002)
    sg.add(trimBot)

    // 左右机耳/拉手
    const earW = 0.045
    const earGeo = new THREE.BoxGeometry(earW, totalH - 0.008, faceT + 0.006)
    const brandMat = new THREE.MeshStandardMaterial({
      color: COLOR_BRAND_PLATE,
      roughness: 0.42,
      metalness: 0.72,
      emissive: 0x0a0e1f,
      emissiveIntensity: 0.6
    })
    const brand = new THREE.Mesh(earGeo, brandMat)
    brand.position.set(-sw / 2 + earW / 2 + 0.005, 0, sd / 2 + 0.002)
    sg.add(brand)
    const rightEar = new THREE.Mesh(earGeo, brandMat)
    rightEar.position.set(sw / 2 - earW / 2 - 0.005, 0, sd / 2 + 0.002)
    sg.add(rightEar)

    const status = serverStatus(s)
    const ledColor = COLOR_LED[status] ?? COLOR_LED.unknown
    const abnormal = status === 'warning' || status === 'critical'
    const ledRadius = Math.min(0.011, totalH * 0.2)
    this.addStatusLed(
      sg,
      -sw / 2 + earW / 2 + 0.005,
      -totalH / 2 + Math.max(0.012, totalH * 0.32),
      sd / 2 + 0.01,
      ledRadius,
      ledColor,
      abnormal ? 3.3 : 1.9
    )
    this.addStatusLed(
      sg,
      -sw / 2 + earW / 2 + 0.005,
      -totalH / 2 + Math.max(0.027, totalH * 0.62),
      sd / 2 + 0.01,
      ledRadius * 0.75,
      0x4ec0ff,
      1.35
    )
    if (abnormal) {
      this.addAlarmPip(sg, sw / 2 - earW / 2 - 0.005, totalH / 2 - Math.max(0.012, totalH * 0.25), sd / 2 + 0.011, ledColor)
    }

    // 中间硬盘托架、通风孔和控制面板
    const frontGroup = new THREE.Group()
    frontGroup.position.set(0, 0, sd / 2 + 0.004)
    sg.add(frontGroup)
    const bayAreaW = sw - earW * 2 - 0.035
    const bayAreaH = totalH * 0.78
    const bayX = earW * 0.18
    const cols = uH <= 1 ? 6 : 8
    const rows = uH <= 2 ? Math.max(1, uH) : 2
    this.addDriveBays(frontGroup, bayAreaW * 0.68, bayAreaH, cols, rows, bayX - bayAreaW * 0.12)
    this.addFrontVent(frontGroup, bayAreaW * 0.24, bayAreaH, bayX + bayAreaW * 0.36, 0)
    this.addControlPanel(frontGroup, bayAreaW * 0.18, totalH * 0.52, -sw / 2 + earW + 0.065, 0, ledColor, abnormal)

    // 背面风扇、网口和电源模块
    const rearGroup = new THREE.Group()
    rearGroup.position.set(0, 0, -sd / 2 - 0.004)
    rearGroup.rotation.y = Math.PI
    sg.add(rearGroup)
    this.addRearPanel(rearGroup, sw - earW * 2 - 0.035, totalH * 0.8, 0, 0, ledColor, abnormal)
    this.addPowerCables(sg, sw, totalH, sd, serverZFront, abnormal)

    // 主机名贴纸
    if (uH >= 1) {
      const label = (s.hostname || s.bmc_ip || '').slice(0, 22)
      if (label && totalH > 0.04) {
        this.addServerLabel(sg, label, sw, totalH, sd, faceT)
      }
    }

    // 高亮目标
    const info: PickableUserData = {
      rackID: rack.id,
      rackName: rack.name,
      serverID: s.id,
      hostname: s.hostname || s.bmc_ip,
      bmcIP: s.bmc_ip,
      brand: s.brand,
      health: s.health,
      uStart: u0,
      uHeight: uH,
      hoverGroup: []
    }
    const highlightTargets: THREE.Object3D[] = [body, face, rear, brand, rightEar]
    info.hoverGroup = highlightTargets
    body.userData = info
    face.userData = info
    rear.userData = info
    brand.userData = info
    rightEar.userData = info
    this.pickables.push(body, face, rear, brand, rightEar)
  }

  private addDriveBays(
    parent: THREE.Group,
    areaW: number,
    areaH: number,
    cols: number,
    rows: number,
    offsetX = 0
  ) {
    const gap = 0.004
    const slotW = (areaW - gap * (cols + 1)) / cols
    const slotH = (areaH - gap * (rows + 1)) / rows
    if (slotW <= 0.002 || slotH <= 0.003) return
    const slotGeo = new THREE.BoxGeometry(slotW, slotH, 0.006)
    const slotMat = new THREE.MeshStandardMaterial({
      color: COLOR_DRIVE_BAY,
      roughness: 0.48,
      metalness: 0.62,
      emissive: 0x0c1428,
      emissiveIntensity: 0.35
    })
    const slotMatHl = new THREE.MeshStandardMaterial({
      color: COLOR_DRIVE_BAY_HL,
      roughness: 0.36,
      metalness: 0.72,
      emissive: 0x1d2c50,
      emissiveIntensity: 0.62
    })
    const latchGeo = new THREE.BoxGeometry(Math.max(0.003, slotW * 0.08), Math.max(0.003, slotH * 0.28), 0.003)
    const latchMat = new THREE.MeshStandardMaterial({
      color: 0xcfd8e8,
      roughness: 0.25,
      metalness: 0.9,
      emissive: 0x4d668a,
      emissiveIntensity: 0.35
    })
    const startX = offsetX - areaW / 2 + gap + slotW / 2
    const startY = -areaH / 2 + gap + slotH / 2
    for (let r = 0; r < rows; r++) {
      for (let c = 0; c < cols; c++) {
        const mat = (c + r) % 3 === 0 ? slotMatHl : slotMat
        const s = new THREE.Mesh(slotGeo, mat)
        s.position.set(startX + c * (slotW + gap), startY + r * (slotH + gap), 0.001)
        parent.add(s)
        if (slotW > 0.018) {
          const latch = new THREE.Mesh(latchGeo, latchMat)
          latch.position.set(s.position.x - slotW / 2 + slotW * 0.12, s.position.y, 0.006)
          parent.add(latch)
        }
      }
    }
  }

  private addStatusLed(
    parent: THREE.Group,
    x: number,
    y: number,
    z: number,
    radius: number,
    color: number,
    intensity: number
  ) {
    const mat = new THREE.MeshStandardMaterial({
      color,
      emissive: color,
      emissiveIntensity: intensity,
      roughness: 0.18,
      metalness: 0.25
    })
    const led = new THREE.Mesh(new THREE.SphereGeometry(radius, 14, 14), mat)
    led.position.set(x, y, z)
    parent.add(led)
    this.animatedLeds.push({
      mesh: led,
      phase: Math.random() * Math.PI * 2,
      baseIntensity: intensity
    })

    const glow = new THREE.Mesh(
      new THREE.CircleGeometry(radius * 2.8, 24),
      new THREE.MeshBasicMaterial({
        color,
        transparent: true,
        opacity: Math.min(0.45, intensity * 0.12),
        depthWrite: false,
        side: THREE.DoubleSide
      })
    )
    glow.position.set(x, y, z - 0.001)
    parent.add(glow)
  }

  private addAlarmPip(parent: THREE.Group, x: number, y: number, z: number, color: number) {
    const mat = new THREE.MeshStandardMaterial({
      color,
      emissive: color,
      emissiveIntensity: 3.2,
      roughness: 0.22
    })
    const pip = new THREE.Mesh(new THREE.BoxGeometry(0.04, 0.006, 0.008), mat)
    pip.position.set(x, y, z)
    parent.add(pip)
    this.animatedLeds.push({
      mesh: pip,
      phase: Math.random() * Math.PI * 2,
      baseIntensity: 3.2
    })
  }

  private addFrontVent(parent: THREE.Group, areaW: number, areaH: number, x: number, y: number) {
    const rows = 5
    const lineH = Math.max(0.0025, areaH / (rows * 3.2))
    const lineGeo = new THREE.BoxGeometry(areaW, lineH, 0.004)
    const lineMat = new THREE.MeshStandardMaterial({
      color: 0x0a101c,
      roughness: 0.55,
      metalness: 0.65,
      emissive: 0x0a1a2e,
      emissiveIntensity: 0.45
    })
    for (let i = 0; i < rows; i++) {
      const line = new THREE.Mesh(lineGeo, lineMat)
      line.position.set(x, y - areaH * 0.35 + i * (areaH * 0.7) / Math.max(1, rows - 1), 0.006)
      parent.add(line)
    }
  }

  private addControlPanel(
    parent: THREE.Group,
    w: number,
    h: number,
    x: number,
    y: number,
    statusColor: number,
    abnormal: boolean
  ) {
    const panel = new THREE.Mesh(
      new THREE.BoxGeometry(w, h, 0.005),
      new THREE.MeshStandardMaterial({
        color: 0x111827,
        roughness: 0.42,
        metalness: 0.7,
        emissive: 0x0b1426,
        emissiveIntensity: 0.35
      })
    )
    panel.position.set(x, y, 0.006)
    parent.add(panel)
    this.addStatusLed(parent, x - w * 0.28, y + h * 0.22, 0.012, Math.min(0.006, h * 0.12), statusColor, abnormal ? 3.5 : 1.8)
    this.addStatusLed(parent, x + w * 0.05, y + h * 0.22, 0.012, Math.min(0.0045, h * 0.1), 0x4ec0ff, 1.15)

    const btnGeo = new THREE.BoxGeometry(w * 0.28, Math.max(0.004, h * 0.12), 0.003)
    const btnMat = new THREE.MeshStandardMaterial({
      color: 0x6b7280,
      roughness: 0.3,
      metalness: 0.8
    })
    const btn = new THREE.Mesh(btnGeo, btnMat)
    btn.position.set(x + w * 0.18, y - h * 0.18, 0.011)
    parent.add(btn)
  }

  private addRearPanel(
    parent: THREE.Group,
    areaW: number,
    areaH: number,
    x: number,
    y: number,
    statusColor: number,
    abnormal: boolean
  ) {
    const psuW = areaW * 0.24
    const fanW = areaW * 0.3
    const ioW = areaW * 0.32
    const leftX = x - areaW / 2 + psuW / 2
    const midX = leftX + psuW / 2 + fanW / 2 + 0.018
    const rightX = x + areaW / 2 - ioW / 2

    const moduleMat = new THREE.MeshStandardMaterial({
      color: 0x182132,
      roughness: 0.38,
      metalness: 0.78,
      emissive: 0x0b1220,
      emissiveIntensity: 0.28
    })
    const psuGeo = new THREE.BoxGeometry(psuW, areaH * 0.34, 0.008)
    const socketGeo = new THREE.BoxGeometry(psuW * 0.36, areaH * 0.11, 0.004)
    const socketMat = new THREE.MeshStandardMaterial({
      color: 0x05070c,
      roughness: 0.5,
      metalness: 0.45,
      emissive: 0x06131f,
      emissiveIntensity: 0.35
    })
    const handleGeo = new THREE.BoxGeometry(psuW * 0.12, areaH * 0.24, 0.004)
    const handleMat = new THREE.MeshStandardMaterial({
      color: 0xa9b6c8,
      roughness: 0.28,
      metalness: 0.9
    })
    for (const yy of [-areaH * 0.22, areaH * 0.22]) {
      const psu = new THREE.Mesh(psuGeo, moduleMat)
      psu.position.set(leftX, y + yy, 0.006)
      parent.add(psu)
      this.addFrontVent(parent, psuW * 0.45, areaH * 0.16, leftX - psuW * 0.18, y + yy)
      const socket = new THREE.Mesh(socketGeo, socketMat)
      socket.position.set(leftX + psuW * 0.18, y + yy, 0.012)
      parent.add(socket)
      const handle = new THREE.Mesh(handleGeo, handleMat)
      handle.position.set(leftX + psuW * 0.38, y + yy, 0.013)
      parent.add(handle)
      this.addStatusLed(
        parent,
        leftX - psuW * 0.4,
        y + yy + areaH * 0.095,
        0.014,
        Math.min(0.0045, areaH * 0.06),
        statusColor,
        abnormal ? 2.9 : 1.45
      )
    }

    const fanMat = new THREE.MeshStandardMaterial({
      color: 0x0b101a,
      roughness: 0.45,
      metalness: 0.75,
      emissive: 0x10243b,
      emissiveIntensity: 0.35
    })
    for (let i = 0; i < 2; i++) {
      const fan = new THREE.Mesh(new THREE.CircleGeometry(Math.min(areaH * 0.18, fanW * 0.22), 28), fanMat)
      fan.position.set(midX + (i - 0.5) * fanW * 0.46, y + areaH * 0.05, 0.008)
      parent.add(fan)
      const hub = new THREE.Mesh(
        new THREE.CircleGeometry(Math.min(areaH * 0.06, fanW * 0.07), 18),
        new THREE.MeshStandardMaterial({ color: 0x34445f, roughness: 0.35, metalness: 0.75 })
      )
      hub.position.copy(fan.position)
      hub.position.z += 0.002
      parent.add(hub)
    }

    const portMat = new THREE.MeshStandardMaterial({
      color: 0x050a12,
      roughness: 0.5,
      metalness: 0.5,
      emissive: 0x071d2a,
      emissiveIntensity: 0.35
    })
    const portGeo = new THREE.BoxGeometry(ioW * 0.2, areaH * 0.12, 0.006)
    for (let r = 0; r < 2; r++) {
      for (let c = 0; c < 3; c++) {
        const port = new THREE.Mesh(portGeo, portMat)
        port.position.set(rightX - ioW * 0.24 + c * ioW * 0.24, y - areaH * 0.16 + r * areaH * 0.24, 0.007)
        parent.add(port)
      }
    }
    this.addStatusLed(parent, rightX + ioW * 0.32, y + areaH * 0.28, 0.013, Math.min(0.007, areaH * 0.08), statusColor, abnormal ? 3.4 : 1.7)
  }

  private addRackPowerBus(group: THREE.Group, innerH: number) {
    const busH = innerH * 0.88
    const busW = 0.028
    const busD = 0.028
    const z = -RACK_DEPTH / 2 + 0.08
    const y = 0
    const busMat = new THREE.MeshStandardMaterial({
      color: 0x151b26,
      roughness: 0.36,
      metalness: 0.78,
      emissive: 0x07111f,
      emissiveIntensity: 0.35
    })
    const outletMat = new THREE.MeshStandardMaterial({
      color: 0x0b0f17,
      roughness: 0.45,
      metalness: 0.65,
      emissive: 0x0d2436,
      emissiveIntensity: 0.45
    })
    for (const side of [-1, 1]) {
      const x = side * (RACK_WIDTH / 2 - 0.085)
      const bus = new THREE.Mesh(new THREE.BoxGeometry(busW, busH, busD), busMat)
      bus.position.set(x, y, z)
      group.add(bus)

      const outletCount = 12
      for (let i = 0; i < outletCount; i++) {
        const oy = -busH / 2 + (i + 0.5) * (busH / outletCount)
        const outlet = new THREE.Mesh(new THREE.BoxGeometry(busW * 0.82, busH / outletCount * 0.42, 0.006), outletMat)
        outlet.position.set(x, oy, z - busD / 2 - 0.004)
        group.add(outlet)
        if (i % 3 === 0) {
          this.addStatusLed(
            group,
            x,
            oy + busH / outletCount * 0.28,
            z - busD / 2 - 0.008,
            0.004,
            0x52ffb3,
            1.1
          )
        }
      }

    }
  }

  private addPowerCables(
    serverGroup: THREE.Group,
    sw: number,
    totalH: number,
    sd: number,
    serverZFront: number,
    abnormal: boolean
  ) {
    const rearZ = -sd / 2 - 0.012
    const pduZ = -RACK_DEPTH / 2 + 0.06 - serverZFront
    const psuX = -sw * 0.36
    const yBase = totalH * 0.18
    const cableMatA = new THREE.MeshStandardMaterial({
      color: abnormal ? 0xff4d6d : 0x151923,
      roughness: 0.62,
      metalness: 0.25,
      emissive: abnormal ? 0x55111e : 0x05080d,
      emissiveIntensity: abnormal ? 0.45 : 0.15
    })
    const cableMatB = new THREE.MeshStandardMaterial({
      color: 0x20283a,
      roughness: 0.58,
      metalness: 0.25,
      emissive: 0x07111f,
      emissiveIntensity: 0.2
    })
    const cableTargets = [
      { startX: psuX, endX: -RACK_WIDTH / 2 + 0.085, y: yBase, mat: cableMatA },
      { startX: psuX, endX: RACK_WIDTH / 2 - 0.085, y: -yBase, mat: cableMatB }
    ]
    for (const c of cableTargets) {
      const curve = new THREE.CatmullRomCurve3([
        new THREE.Vector3(c.startX, c.y, rearZ),
        new THREE.Vector3(c.startX - 0.03, c.y, rearZ - 0.04),
        new THREE.Vector3((c.startX + c.endX) / 2, c.y + Math.sign(c.y || 1) * totalH * 0.22, pduZ),
        new THREE.Vector3(c.endX, c.y, pduZ)
      ])
      const tube = new THREE.Mesh(new THREE.TubeGeometry(curve, 14, 0.0045, 8, false), c.mat)
      serverGroup.add(tube)

      const plug = new THREE.Mesh(
        new THREE.BoxGeometry(0.026, Math.max(0.008, totalH * 0.16), 0.012),
        new THREE.MeshStandardMaterial({
          color: 0x0c111a,
          roughness: 0.4,
          metalness: 0.7,
          emissive: 0x0a1522,
          emissiveIntensity: 0.25
        })
      )
      plug.position.set(c.startX, c.y, rearZ + 0.004)
      serverGroup.add(plug)
    }
  }

  private addRailLabels(group: THREE.Group, innerH: number) {
    const railW = 0.02
    const railGeo = new THREE.BoxGeometry(railW, innerH, 0.014)
    const railMat = new THREE.MeshStandardMaterial({
      color: COLOR_RACK_RAIL,
      roughness: 0.3,
      metalness: 0.85,
      transparent: true,
      opacity: 0.7
    })
    const leftRail = new THREE.Mesh(railGeo, railMat)
    leftRail.position.set(-RACK_WIDTH / 2 + 0.06, 0, RACK_DEPTH / 2 - 0.05)
    group.add(leftRail)
    const rightRail = new THREE.Mesh(railGeo, railMat)
    rightRail.position.set(RACK_WIDTH / 2 - 0.06, 0, RACK_DEPTH / 2 - 0.05)
    group.add(rightRail)
  }

  private addServerLabel(
    sg: THREE.Group,
    text: string,
    sw: number,
    totalH: number,
    sd: number,
    faceT: number
  ) {
    const canvas = document.createElement('canvas')
    const cw = 320
    const ch = Math.max(48, Math.round((48 * totalH) / U_HEIGHT))
    canvas.width = cw
    canvas.height = ch
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    ctx.clearRect(0, 0, cw, ch)
    ctx.fillStyle = 'rgba(200, 230, 255, 0.96)'
    ctx.font = `bold ${Math.round(ch * 0.5)}px -apple-system, "Segoe UI", sans-serif`
    ctx.textBaseline = 'middle'
    ctx.textAlign = 'left'
    ctx.fillText(text, 8, ch / 2)
    const tex = new THREE.CanvasTexture(canvas)
    tex.minFilter = THREE.LinearFilter
    tex.needsUpdate = true
    const mat = new THREE.MeshBasicMaterial({
      map: tex,
      transparent: true,
      depthWrite: false
    })
    const labelW = sw * 0.55
    const labelH = totalH * 0.55
    const geo = new THREE.PlaneGeometry(labelW, labelH)
    const plane = new THREE.Mesh(geo, mat)
    plane.position.set(sw * 0.05, 0, sd / 2 + 0.003)
    sg.add(plane)
  }

  /** 名牌 sprite：背景色 + 文字色 + 描边色 */
  private addSpriteLabel(
    group: THREE.Group,
    text: string,
    x: number,
    y: number,
    z: number,
    bg: string,
    fg: string,
    stroke?: string
  ) {
    const canvas = document.createElement('canvas')
    canvas.width = 320
    canvas.height = 84
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    const r = 16
    // 描边外发光
    if (stroke) {
      ctx.fillStyle = stroke
      this.roundRect(ctx, 0, 0, 320, 84, r + 2)
      ctx.fill()
    }
    // 背景
    ctx.fillStyle = bg
    this.roundRect(ctx, 3, 3, 314, 78, r)
    ctx.fill()
    // 顶部细条
    ctx.fillStyle = fg
    this.roundRect(ctx, 12, 8, 296, 3, 2)
    ctx.fill()
    // 文字
    ctx.fillStyle = fg
    ctx.font = 'bold 30px sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(text || '', 160, 48)
    const tex = new THREE.CanvasTexture(canvas)
    tex.minFilter = THREE.LinearFilter
    const mat = new THREE.SpriteMaterial({ map: tex, depthTest: false })
    const sprite = new THREE.Sprite(mat)
    sprite.scale.set(1.0, 0.26, 1)
    sprite.position.set(x, y, z)
    group.add(sprite)
  }

  private roundRect(
    ctx: CanvasRenderingContext2D,
    x: number,
    y: number,
    w: number,
    h: number,
    r: number
  ) {
    ctx.beginPath()
    ctx.moveTo(x + r, y)
    ctx.lineTo(x + w - r, y)
    ctx.quadraticCurveTo(x + w, y, x + w, y + r)
    ctx.lineTo(x + w, y + h - r)
    ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
    ctx.lineTo(x + r, y + h)
    ctx.quadraticCurveTo(x, y + h, x, y + h - r)
    ctx.lineTo(x, y + r)
    ctx.quadraticCurveTo(x, y, x + r, y)
    ctx.closePath()
  }

  // ===================== 装饰物 =====================
  /** 渲染一个装饰物 */
  private addDecoration(d: DecorationData, x: number, z: number, w: number, depth: number) {
    switch (d.kind) {
      case 'pillar':
        this.addPillar(d, x, z, w, depth)
        break
      case 'ac':
        this.addAC(d, x, z, w, depth)
        break
      case 'pdu':
        this.addPDU(d, x, z, w, depth)
        break
      case 'wall':
        this.addWall(d, x, z, w, depth)
        break
      case 'door':
        this.addDoor(d, x, z, w, depth)
        break
      case 'label':
        this.addLabel(d, x, z, w, depth)
        break
    }
  }

  /** 柱子：从地板到天花板的深灰高柱（带边缘描边发光） */
  private addPillar(d: DecorationData, x: number, z: number, w: number, depth: number) {
    const h = 2.6
    const grp = new THREE.Group()
    grp.position.set(x, h / 2, z)
    // 占满整个格子的 86%，留点缝
    const sw = Math.min(w, depth) * 0.86
    const body = new THREE.Mesh(
      new THREE.BoxGeometry(sw, h, sw),
      new THREE.MeshStandardMaterial({
        color: d.color ? new THREE.Color(d.color) : new THREE.Color(0x9aa3b5),
        roughness: 0.7,
        metalness: 0.35,
        emissive: 0x1a2438,
        emissiveIntensity: 0.25
      })
    )
    body.castShadow = true
    body.receiveShadow = true
    grp.add(body)
    // 顶端金属箍
    const cap = new THREE.Mesh(
      new THREE.BoxGeometry(sw * 1.06, 0.05, sw * 1.06),
      new THREE.MeshStandardMaterial({
        color: 0xc6d3e6,
        roughness: 0.2,
        metalness: 0.95
      })
    )
    cap.position.y = h / 2 - 0.03
    grp.add(cap)
    // 标签
    if (d.label) {
      this.addSpriteLabel(grp, d.label, 0, h / 2 + 0.22, 0, 'rgba(40,46,68,0.92)', '#cfd6e6')
    }
    this.scene.add(grp)
  }

  /** 空调机组 CRAC：浅绿色带格栅的方盒 */
  private addAC(d: DecorationData, x: number, z: number, w: number, depth: number) {
    const h = 1.7
    const grp = new THREE.Group()
    grp.position.set(x, h / 2, z)
    const bw = w * 0.9
    const bd = depth * 0.9
    const body = new THREE.Mesh(
      new THREE.BoxGeometry(bw, h, bd),
      new THREE.MeshStandardMaterial({
        color: d.color ? new THREE.Color(d.color) : new THREE.Color(0x4a8966),
        roughness: 0.55,
        metalness: 0.5,
        emissive: 0x0c2418,
        emissiveIntensity: 0.4
      })
    )
    body.castShadow = true
    grp.add(body)
    // 顶盖
    const top = new THREE.Mesh(
      new THREE.BoxGeometry(bw * 1.03, 0.06, bd * 1.03),
      new THREE.MeshStandardMaterial({ color: 0x6a7895, roughness: 0.3, metalness: 0.85 })
    )
    top.position.y = h / 2 + 0.03
    grp.add(top)
    // 前面板格栅（横条灯）
    const grillW = bw * 0.78
    const grillH = h * 0.6
    const grillGroup = new THREE.Group()
    grillGroup.position.set(0, 0, bd / 2 + 0.002)
    const rows = 8
    const lineGeo = new THREE.PlaneGeometry(grillW, grillH / (rows * 2))
    const lineMat = new THREE.MeshBasicMaterial({ color: 0x9fffd1, transparent: true, opacity: 0.5 })
    for (let i = 0; i < rows; i++) {
      const line = new THREE.Mesh(lineGeo, lineMat)
      const t = (i + 0.5) / rows
      line.position.set(0, grillH * (0.5 - t), 0)
      grillGroup.add(line)
    }
    grp.add(grillGroup)
    if (d.label) {
      this.addSpriteLabel(grp, d.label, 0, h / 2 + 0.28, 0, 'rgba(28,56,38,0.92)', '#9fffd1')
    }
    this.scene.add(grp)
  }

  /** 配电柜 PDU：橙色窄高柱（前面板有发光按钮） */
  private addPDU(d: DecorationData, x: number, z: number, w: number, depth: number) {
    const h = 2.0
    const grp = new THREE.Group()
    grp.position.set(x, h / 2, z)
    const bw = Math.min(w, depth) * 0.62
    const bd = depth * 0.88
    const body = new THREE.Mesh(
      new THREE.BoxGeometry(bw, h, bd),
      new THREE.MeshStandardMaterial({
        color: d.color ? new THREE.Color(d.color) : new THREE.Color(0xd99a37),
        roughness: 0.5,
        metalness: 0.55,
        emissive: 0x2a1908,
        emissiveIntensity: 0.4
      })
    )
    body.castShadow = true
    grp.add(body)
    // 前面板按钮 LED（橙色发光圆点）
    const ledMat = new THREE.MeshStandardMaterial({
      color: 0xffa940,
      emissive: 0xffa940,
      emissiveIntensity: 1.6,
      roughness: 0.3
    })
    const ledGeo = new THREE.SphereGeometry(0.018, 10, 10)
    for (let i = 0; i < 4; i++) {
      const led = new THREE.Mesh(ledGeo, ledMat)
      led.position.set(0, h * 0.3 - i * 0.12, bd / 2 + 0.005)
      grp.add(led)
      this.animatedLeds.push({ mesh: led, phase: Math.random() * Math.PI * 2, baseIntensity: 1.6 })
    }
    if (d.label) {
      this.addSpriteLabel(grp, d.label, 0, h / 2 + 0.24, 0, 'rgba(70,42,16,0.92)', '#ffd594')
    }
    this.scene.add(grp)
  }

  /** 墙体：矮长方体，斜线纹理感（用 emissive 让其在暗场景里清晰） */
  private addWall(d: DecorationData, x: number, z: number, w: number, depth: number) {
    const h = 1.1
    const grp = new THREE.Group()
    grp.position.set(x, h / 2, z)
    const body = new THREE.Mesh(
      new THREE.BoxGeometry(w * 0.96, h, depth * 0.18),
      new THREE.MeshStandardMaterial({
        color: d.color ? new THREE.Color(d.color) : new THREE.Color(0xbac1cd),
        roughness: 0.85,
        metalness: 0.15,
        emissive: 0x1d2238,
        emissiveIntensity: 0.15
      })
    )
    body.castShadow = true
    body.receiveShadow = true
    grp.add(body)
    // 顶/底金属饰条
    const trimGeo = new THREE.BoxGeometry(w * 0.97, 0.04, depth * 0.2)
    const trimMat = new THREE.MeshStandardMaterial({ color: 0x8aafd6, roughness: 0.3, metalness: 0.85 })
    const top = new THREE.Mesh(trimGeo, trimMat)
    top.position.y = h / 2 - 0.02
    grp.add(top)
    const bot = new THREE.Mesh(trimGeo, trimMat)
    bot.position.y = -h / 2 + 0.02
    grp.add(bot)
    if (d.rotation) grp.rotation.y = (d.rotation * Math.PI) / 180
    if (d.label) {
      this.addSpriteLabel(grp, d.label, 0, h / 2 + 0.18, 0, 'rgba(20,28,52,0.92)', '#e8eef8')
    }
    this.scene.add(grp)
  }

  /** 门 / 通道：地板上的方向箭头标识 + 显著的描边发光 */
  private addDoor(d: DecorationData, x: number, z: number, w: number, depth: number) {
    const grp = new THREE.Group()
    grp.position.set(x, 0.02, z)
    // 用 canvas 画一个箭头标识，贴到地面
    const size = 256
    const canvas = document.createElement('canvas')
    canvas.width = size
    canvas.height = size
    const ctx = canvas.getContext('2d')
    if (ctx) {
      ctx.clearRect(0, 0, size, size)
      // 圆角边框
      ctx.strokeStyle = '#79e8ff'
      ctx.lineWidth = 6
      ctx.fillStyle = 'rgba(20, 34, 70, 0.6)'
      const r = 28
      this.roundRect(ctx, 8, 8, size - 16, size - 16, r)
      ctx.fill()
      ctx.stroke()
      // 中央箭头（向上）
      ctx.fillStyle = '#79e8ff'
      ctx.beginPath()
      ctx.moveTo(size / 2, 60)
      ctx.lineTo(size / 2 + 60, 160)
      ctx.lineTo(size / 2 + 22, 160)
      ctx.lineTo(size / 2 + 22, 210)
      ctx.lineTo(size / 2 - 22, 210)
      ctx.lineTo(size / 2 - 22, 160)
      ctx.lineTo(size / 2 - 60, 160)
      ctx.closePath()
      ctx.fill()
    }
    const tex = new THREE.CanvasTexture(canvas)
    tex.minFilter = THREE.LinearFilter
    const mat = new THREE.MeshBasicMaterial({ map: tex, transparent: true })
    const plane = new THREE.Mesh(new THREE.PlaneGeometry(w * 0.86, depth * 0.86), mat)
    plane.rotation.x = -Math.PI / 2
    if (d.rotation) plane.rotation.z = -(d.rotation * Math.PI) / 180
    grp.add(plane)
    if (d.label) {
      this.addSpriteLabel(grp, d.label, 0, 0.32, 0, 'rgba(13,22,50,0.92)', '#79e8ff', '#4ec0ff')
    }
    this.scene.add(grp)
  }

  /** 文字标签：地板上漂浮的 sprite 标签 */
  private addLabel(d: DecorationData, x: number, z: number, _w: number, _depth: number) {
    const grp = new THREE.Group()
    grp.position.set(x, 0.5, z)
    const text = d.label || '标签'
    this.addSpriteLabel(grp, text, 0, 0, 0, 'rgba(13,22,50,0.85)', '#cfe6ff', '#4ec0ff')
    this.scene.add(grp)
  }

  private clearScene() {
    this.pickables = []
    this.hoveredGroup = null
    this.hoveredOrig = []
    this.animatedLeds = []
    this.gridLines = null
    const toRemove: THREE.Object3D[] = []
    this.scene.traverse((obj) => {
      if (obj instanceof THREE.Light) return
      if (obj === this.scene) return
      if (obj === this.starField) return
      if (obj.parent === this.scene) toRemove.push(obj)
    })
    for (const o of toRemove) {
      this.disposeObject(o)
      this.scene.remove(o)
    }
  }

  private disposeObject(obj: THREE.Object3D) {
    obj.traverse((c) => {
      const mesh = c as THREE.Mesh
      if (mesh.geometry) mesh.geometry.dispose()
      const m = mesh.material as any
      if (Array.isArray(m)) {
        m.forEach((mat) => mat.dispose?.())
      } else if (m && m.dispose) {
        m.dispose()
      }
    })
  }

  private startAnimation() {
    const loop = () => {
      this.animationId = requestAnimationFrame(loop)
      const t = this.clock.getElapsedTime()
      // LED 呼吸：用 sin 波让 emissiveIntensity 在 base ± 0.4 范围内呼吸
      for (const led of this.animatedLeds) {
        const m = led.mesh.material as THREE.MeshStandardMaterial
        if (m && m.emissive) {
          m.emissiveIntensity = led.baseIntensity + Math.sin(t * 2.2 + led.phase) * 0.4
        }
      }
      // 星点缓慢旋转
      if (this.starField) {
        this.starField.rotation.y = t * 0.015
      }
      this.renderer.render(this.scene, this.camera)
    }
    loop()
  }

  dispose() {
    cancelAnimationFrame(this.animationId)
    window.removeEventListener('resize', this.onResize)
    const dom = this.renderer.domElement
    dom.removeEventListener('mousedown', this.onMouseDown)
    dom.removeEventListener('mousemove', this.onMouseMove)
    dom.removeEventListener('mouseup', this.onMouseUp)
    dom.removeEventListener('mouseleave', this.onMouseUp)
    dom.removeEventListener('wheel', this.onWheel)
    dom.removeEventListener('click', this.onClick)
    this.clearScene()
    if (this.starField) {
      this.disposeObject(this.starField)
      this.scene.remove(this.starField)
      this.starField = null
    }
    this.renderer.dispose()
    if (dom.parentElement) dom.parentElement.removeChild(dom)
  }
}
