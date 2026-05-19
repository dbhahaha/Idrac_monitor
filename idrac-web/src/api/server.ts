import { get, post, put, del } from '@/utils/request'

export interface ServerItem {
  id: number
  hostname: string
  sn: string
  asset_tag: string
  brand: string
  model: string
  bmc_ip: string
  bmc_port: number
  bmc_protocol: string
  bmc_username: string
  datacenter: string
  room: string
  rack: string
  u_position: string
  tags: string
  warranty_start: string | null
  warranty_end: string | null
  warranty_level: string
  vendor: string
  conn_status: string
  conn_error: string
  conn_checked_at: string | null
  health: string
  last_collect_at: string | null
  uuid?: string
  bios_version?: string
  bmc_version?: string
  power_state?: string
  remark: string
  created_at: string
  updated_at: string
}

export interface ServerListResp {
  list: ServerItem[]
  total: number
}

export interface ServerStats {
  total: number
  online: number
  offline: number
  warning: number
  critical: number
}

export interface ConnCheckResult {
  reachable: boolean
  authed: boolean
  protocol: string
  health: string
  manufacturer: string
  model: string
  serial_number: string
  hostname: string
  bios_version: string
  bmc_version: string
  power: string
  error: string
}

export interface ImportResult {
  total: number
  success: number
  failed: number
  created_ids: number[]
  failures: Array<{
    row: number
    bmc_ip: string
    hostname: string
    error: string
  }>
}

export function listServers(params: {
  page: number
  size: number
  keyword?: string
  brand?: string
  health?: string
  conn_status?: string
}) {
  return get<ServerListResp>('/servers', params)
}

export function getServer(id: number) {
  return get<ServerItem>(`/servers/${id}`)
}

export function statsServer() {
  return get<ServerStats>('/servers/stats')
}

export function createServer(data: {
  hostname?: string
  bmc_ip: string
  bmc_port?: number
  bmc_protocol?: string
  username: string
  password: string
  brand?: string
  model?: string
  datacenter?: string
  room?: string
  rack?: string
  u_position?: string
  tags?: string
  remark?: string
}) {
  return post<{ id: number }>('/servers', data, { timeout: 60000 })
}

export function updateServer(id: number, data: Record<string, any>) {
  return put(`/servers/${id}`, data)
}

export function deleteServer(id: number) {
  return del(`/servers/${id}`)
}

export function checkConn(id: number) {
  return post<ConnCheckResult>(`/servers/${id}/check`, undefined, { timeout: 60000 })
}

export function recheckConn(id: number) {
  return post(`/servers/${id}/recheck`)
}

export function powerControl(id: number, action: string) {
  return post(`/servers/${id}/power?action=${encodeURIComponent(action)}`)
}

export function importServers(file: File) {
  const fd = new FormData()
  fd.append('file', file)
  // 不要手动设置 Content-Type：FormData 需带 boundary，由 axios 自动设置
  return post<ImportResult>('/servers/import', fd)
}

export interface SensorRow {
  id: number
  server_id: number
  name: string
  type: string
  reading: number
  unit: string
  status: string
  update_at: string
}

export interface PSURow {
  id: number
  server_id: number
  name: string
  manufacturer: string
  model: string
  serial_number: string
  status: string
  power_watts: number
}

export interface EventRow {
  id: number
  server_id: number
  event_id: string
  severity: string
  source: string
  message: string
  occur_at: string
}

export interface ProcessorRow {
  id: number
  server_id: number
  socket: string
  model: string
  manufacturer: string
  cores: number
  threads: number
  max_speed_mhz: number
  status: string
}

export interface MemoryRow {
  id: number
  server_id: number
  slot: string
  manufacturer: string
  part_number: string
  serial_number: string
  capacity_mib: number
  speed_mhz: number
  type: string
  status: string
}

export interface StorageRow {
  id: number
  server_id: number
  name: string
  manufacturer: string
  model: string
  serial_number: string
  media_type: string
  protocol: string
  capacity_bytes: number
  status: string
}

export interface NetworkRow {
  id: number
  server_id: number
  name: string
  manufacturer: string
  model: string
  mac: string
  speed_mbps: number
  link_status: string
  status: string
}

export interface MaintRow {
  id: number
  server_id: number
  vendor: string
  level: string
  contract: string
  start_at: string | null
  end_at: string | null
  cost: number
  attachments: string
  remark: string
}

export interface ControllerRow {
  id: number
  server_id: number
  name: string
  manufacturer: string
  model: string
  firmware_version: string
  serial_number: string
  supported_raid_types: string
  cache_mib: number
  bbu_status: string
  status: string
}

export interface VolumeRow {
  id: number
  server_id: number
  name: string
  raid_type: string
  capacity_bytes: number
  block_size_bytes: number
  status: string
  controller_name: string
}

export interface ServerDetail {
  server: ServerItem
  sensors: SensorRow[]
  supplies: PSURow[]
  processors: ProcessorRow[]
  memory: MemoryRow[]
  storage: StorageRow[]
  networks: NetworkRow[]
  controllers: ControllerRow[]
  volumes: VolumeRow[]
  alerts: any[]
  maints: MaintRow[] | null
}

export function getServerDetail(id: number) {
  return get<ServerDetail>(`/servers/${id}/detail`)
}

export interface CollectResult {
  server_id: number
  protocol: string
  sensor_count: number
  event_count: number
  power_watts: number
  cpu_count: number
  memory_count: number
  storage_count: number
  network_count: number
  controller_count: number
  volume_count: number
  error?: string
}

export function collectNow(id: number) {
  return post<CollectResult>(`/servers/${id}/collect`)
}

export function listServerEvents(id: number, page = 1, size = 20) {
  return get<{ list: EventRow[]; total: number }>(`/servers/${id}/events`, { page, size })
}

export function queryMetric(
  id: number,
  metric: string,
  fromMs: number,
  toMs: number,
  limit?: number
) {
  return get<{ points: Array<{ t: number; v: number }> }>(`/servers/${id}/metrics`, {
    metric,
    from: fromMs,
    to: toMs,
    ...(limit ? { limit } : {})
  })
}
