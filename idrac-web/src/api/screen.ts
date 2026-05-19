import { get } from '@/utils/request'
import type { Topology } from './dc'
import type { ServerStats } from './server'
import type { AlertItem, AlertStats } from './alert'

export interface ScreenOverview {
  server_stats: ServerStats
  alert_stats: AlertStats
  topology: Topology
  firing_top: AlertItem[]
}

export const screenApi = {
  overview: () => get<ScreenOverview>('/screen/overview')
}
