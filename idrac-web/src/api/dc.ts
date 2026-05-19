import { get, post, put, del } from '@/utils/request'

export interface DC {
  id: number
  name: string
  code: string
  region: string
  remark: string
}

export interface Room {
  id: number
  dc_id: number
  name: string
  code: string
  remark: string
}

export interface Rack {
  id: number
  room_id: number
  name: string
  code: string
  unit_count: number
  row_idx: number
  col_idx: number
  /** 门朝向（度），0/90/180/270 */
  rotation?: number
  remark: string
}

export type DecorationKind = 'pillar' | 'ac' | 'pdu' | 'wall' | 'door' | 'label'

export interface RoomDecoration {
  id: number
  room_id: number
  kind: DecorationKind
  label: string
  row_idx: number
  col_idx: number
  width: number
  height: number
  rotation: number
  color: string
  remark: string
}

export interface ServerInRack {
  id: number
  hostname: string
  bmc_ip: string
  brand: string
  model: string
  /** 文本 U 位；仅填 u_position 未写 u_start 时 3D 可解析 */
  u_position?: string
  u_start: number
  u_height: number
  health: string
  conn_status: string
}

export interface RackDetail extends Rack {
  servers: ServerInRack[]
}

export interface TopologyDC {
  id: number
  name: string
  region: string
  rooms: TopologyRoom[]
}
export interface TopologyRoom {
  id: number
  name: string
  racks: TopologyRack[]
}
export interface TopologyRack {
  id: number
  name: string
  unit_count: number
  row_idx: number
  col_idx: number
  server_count: number
  health: {
    ok: number
    warning: number
    critical: number
    unknown: number
  }
}

export interface Topology {
  datacenters: TopologyDC[]
}

export interface UnassignedServer {
  id: number
  hostname: string
  bmc_ip: string
  brand: string
  model: string
  health: string
  u_height: number
}

export interface AssignInput {
  server_id: number
  rack_id: number
  u_start: number
  u_height: number
}

export interface BatchAssignItem {
  server_id: number
  u_start: number
  u_height: number
}

export const dcApi = {
  topology: () => get<Topology>('/topology'),
  assign: (d: AssignInput) => post('/servers/assign', d),
  unassigned: (keyword?: string, limit = 200) =>
    get<{ list: UnassignedServer[] }>('/servers/unassigned', { keyword, limit }),
  batchAssign: (rackID: number, items: BatchAssignItem[]) =>
    post(`/racks/${rackID}/batch-assign`, { items }),
  batchMove: (targetRackID: number, items: BatchAssignItem[]) =>
    post(`/servers-move`, { target_rack_id: targetRackID, items }),
  importTopology: (data: any) => post('/topology-import', data),

  listDC: () => get<{ list: DC[] }>('/datacenters'),
  createDC: (d: Partial<DC>) => post<{ id: number }>('/datacenters', d),
  updateDC: (id: number, d: Partial<DC>) => put(`/datacenters/${id}`, d),
  deleteDC: (id: number) => del(`/datacenters/${id}`),

  listRoom: (dc_id?: number) => get<{ list: Room[] }>('/rooms', dc_id ? { dc_id } : undefined),
  createRoom: (d: Partial<Room>) => post<{ id: number }>('/rooms', d),
  updateRoom: (id: number, d: Partial<Room>) => put(`/rooms/${id}`, d),
  deleteRoom: (id: number) => del(`/rooms/${id}`),

  listRack: (room_id?: number) =>
    get<{ list: Rack[] }>('/racks', room_id ? { room_id } : undefined),
  rackDetail: (id: number) => get<RackDetail>(`/racks/${id}`),
  createRack: (d: Partial<Rack>) => post<{ id: number }>('/racks', d),
  updateRack: (id: number, d: Partial<Rack>) => put(`/racks/${id}`, d),
  deleteRack: (id: number) => del(`/racks/${id}`),

  listDecoration: (room_id?: number) =>
    get<{ list: RoomDecoration[] }>(
      '/room-decorations',
      room_id ? { room_id } : undefined
    ),
  createDecoration: (d: Partial<RoomDecoration>) =>
    post<{ id: number }>('/room-decorations', d),
  updateDecoration: (id: number, d: Partial<RoomDecoration>) =>
    put(`/room-decorations/${id}`, d),
  deleteDecoration: (id: number) => del(`/room-decorations/${id}`)
}
