import { get, post, put, del } from '@/utils/request'

export interface ChannelItem {
  id: number
  name: string
  type: string
  enabled: boolean
  min_severity: string
  config: string
  remark: string
  created_at: string
}

export interface ChannelListResp {
  list: ChannelItem[]
  total: number
}

export function listChannels(params: { page: number; size: number }) {
  return get<ChannelListResp>('/notify-channels', params)
}

export function createChannel(data: {
  name: string
  type: string
  enabled: boolean
  min_severity: string
  config: string
  remark?: string
}) {
  return post<{ id: number }>('/notify-channels', data)
}

export function updateChannel(
  id: number,
  data: {
    name?: string
    enabled?: boolean
    min_severity?: string
    config?: string
    remark?: string
  }
) {
  return put(`/notify-channels/${id}`, data)
}

export function deleteChannel(id: number) {
  return del(`/notify-channels/${id}`)
}

export function testChannel(id: number) {
  return post(`/notify-channels/${id}/test`)
}

export interface NotifyRecord {
  id: number
  alert_id: number
  channel_id: number
  channel: string
  type: string
  status: string
  error: string
  payload: string
  sent_at: string
}

export function listRecords(params: { page: number; size: number; alert_id?: number }) {
  return get<{ list: NotifyRecord[]; total: number }>('/notify-records', params)
}
