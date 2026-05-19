import { get, put } from '@/utils/request'

export interface CollectSetting {
  collect_interval_minutes: number
}

export function getCollect() {
  return get<CollectSetting>('/settings/collect')
}

export function updateCollect(intervalMinutes: number) {
  return put<CollectSetting>('/settings/collect', {
    collect_interval_minutes: intervalMinutes
  })
}
