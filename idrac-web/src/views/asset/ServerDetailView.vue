<template>
  <div v-loading="loading">
    <el-page-header :icon="ArrowLeft" @back="$router.back()">
      <template #content>
        <span style="font-size:16px;">{{ detail?.server.hostname || detail?.server.bmc_ip }}</span>
      </template>
    </el-page-header>

    <el-row :gutter="16" style="margin-top: 12px">
      <el-col :span="14">
        <el-card>
          <template #header>
            <div style="display:flex;align-items:center;justify-content:space-between">
              <span>基础信息</span>
              <div style="display:flex;gap:6px">
                <el-button size="small" :loading="collecting" @click="onCollect">立即采集</el-button>
                <el-button size="small" :icon="Link" @click="onOpenBMC">BMC</el-button>
                <el-dropdown trigger="click" @command="onPower">
                  <el-button size="small" type="warning">
                    电源 <el-icon><ArrowDown /></el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item command="on">开机</el-dropdown-item>
                      <el-dropdown-item command="graceful_off">优雅关机</el-dropdown-item>
                      <el-dropdown-item command="off">强制关机</el-dropdown-item>
                      <el-dropdown-item command="reboot">重启</el-dropdown-item>
                      <el-dropdown-item command="force_restart">强制重启</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </div>
          </template>
          <el-descriptions :column="2" border v-if="detail">
            <el-descriptions-item label="主机名">{{ detail.server.hostname || '-' }}</el-descriptions-item>
            <el-descriptions-item label="BMC">{{ detail.server.bmc_ip }}:{{ detail.server.bmc_port }}</el-descriptions-item>
            <el-descriptions-item label="品牌/型号">
              {{ detail.server.brand || '-' }} / {{ detail.server.model || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="序列号">{{ detail.server.sn || '-' }}</el-descriptions-item>
            <el-descriptions-item label="协议">{{ detail.server.bmc_protocol }}</el-descriptions-item>
            <el-descriptions-item label="连通性">
              <el-tag :type="connStatusTag(detail.server.conn_status)">
                {{ connStatusLabel(detail.server.conn_status) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="健康">
              <el-tag :type="healthTag(detail.server.health)">
                {{ healthLabel(detail.server.health) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="电源">
              <el-tag v-if="detail.server.power_state === 'on'" type="success" size="small">运行中</el-tag>
              <el-tag v-else-if="detail.server.power_state === 'off'" type="info" size="small">已关机</el-tag>
              <span v-else style="color:#909399">-</span>
            </el-descriptions-item>
            <el-descriptions-item label="BIOS 版本">{{ detail.server.bios_version || '-' }}</el-descriptions-item>
            <el-descriptions-item label="BMC 版本">{{ detail.server.bmc_version || '-' }}</el-descriptions-item>
            <el-descriptions-item label="UUID" :span="2">
              <span style="font-family:monospace;font-size:12px">{{ detail.server.uuid || '-' }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="最近采集">{{ fmtTime(detail.server.last_collect_at) }}</el-descriptions-item>
            <el-descriptions-item label="资产标签">{{ detail.server.asset_tag || '-' }}</el-descriptions-item>
            <el-descriptions-item label="数据中心/机房/机柜" :span="2">
              {{ detail.server.datacenter || '-' }} / {{ detail.server.room || '-' }} / {{ detail.server.rack || '-' }}{{ detail.server.u_position ? ' · ' + detail.server.u_position : '' }}
            </el-descriptions-item>
            <el-descriptions-item label="维保到期" :span="2">
              <span v-if="detail.server.warranty_end" :style="{ color: warrantyExpired ? '#f56c6c' : (warrantyNearby ? '#e6a23c' : undefined) }">
                {{ fmtDate(detail.server.warranty_end) }}
                <span v-if="detail.server.warranty_level"> · {{ detail.server.warranty_level }}</span>
                <span v-if="detail.server.vendor"> · {{ detail.server.vendor }}</span>
                <el-tag v-if="warrantyExpired" type="danger" size="small" style="margin-left:8px">已过保</el-tag>
                <el-tag v-else-if="warrantyNearby" type="warning" size="small" style="margin-left:8px">{{ warrantyDaysLeft }} 天内到期</el-tag>
              </span>
              <span v-else style="color:#909399">
                暂无维保信息
                <el-link type="primary" :underline="false" style="margin-left:8px" @click="$router.push('/maint')">
                  去录入
                </el-link>
              </span>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
      <el-col :span="10">
        <el-card>
          <template #header>
            <div style="display:flex;align-items:center;justify-content:space-between">
              <span>配置概览</span>
              <el-button text type="primary" size="small" @click="tab = 'inventory'">查看明细</el-button>
            </div>
          </template>
          <div class="overview-grid">
            <div class="ov-item">
              <div class="ov-icon" style="background:#ecf5ff;color:#409eff"><el-icon><Cpu /></el-icon></div>
              <div class="ov-text">
                <div class="ov-num">{{ detail?.processors?.length || 0 }}</div>
                <div class="ov-lbl">CPU · {{ cpuModelShort }}</div>
              </div>
            </div>
            <div class="ov-item">
              <div class="ov-icon" style="background:#f0f9eb;color:#67c23a"><el-icon><Box /></el-icon></div>
              <div class="ov-text">
                <div class="ov-num">{{ memTotalGB ? memTotalGB + ' GB' : '0' }}</div>
                <div class="ov-lbl">内存 · {{ detail?.memory?.length || 0 }} 条</div>
              </div>
            </div>
            <div class="ov-item">
              <div class="ov-icon" style="background:#fdf6ec;color:#e6a23c"><el-icon><Coin /></el-icon></div>
              <div class="ov-text">
                <div class="ov-num">{{ diskTotalReadable }}</div>
                <div class="ov-lbl">磁盘 · {{ detail?.storage?.length || 0 }} 块</div>
              </div>
            </div>
            <div class="ov-item">
              <div class="ov-icon" style="background:#fef0f0;color:#f56c6c"><el-icon><Connection /></el-icon></div>
              <div class="ov-text">
                <div class="ov-num">{{ detail?.networks?.length || 0 }}</div>
                <div class="ov-lbl">网卡端口</div>
              </div>
            </div>
          </div>

          <el-divider style="margin: 12px 0" />
          <div style="display:flex;align-items:center;justify-content:space-between">
            <span style="font-weight:500">电源 PSU</span>
            <span style="color:#909399;font-size:12px">{{ detail?.supplies?.length || 0 }} 路</span>
          </div>
          <el-empty v-if="!detail?.supplies?.length" description="暂无数据" :image-size="60" />
          <el-table v-else :data="detail.supplies" size="small" stripe style="margin-top:8px">
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="model" label="型号" />
            <el-table-column label="状态" width="80">
              <template #default="{ row }">
                <el-tag size="small" :type="healthTag(row.status)">
                  {{ healthLabel(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="输出 (W)" width="100">
              <template #default="{ row }">{{ row.power_watts?.toFixed?.(0) ?? row.power_watts }}</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <el-tabs v-model="tab" style="margin-top: 16px">
      <el-tab-pane label="硬件配置" name="inventory">
        <el-card>
          <div v-if="!hasInventory" style="text-align:center;padding:24px 0">
            <el-empty description="尚未采集到硬件配置，请点击右上角「立即采集」">
              <el-button type="primary" :loading="collecting" @click="onCollect">立即采集</el-button>
            </el-empty>
          </div>
          <template v-else>
            <el-divider content-position="left">CPU</el-divider>
            <el-table :data="detail?.processors || []" stripe>
              <el-table-column prop="socket" label="插槽" width="120" />
              <el-table-column prop="manufacturer" label="制造商" width="120" />
              <el-table-column prop="model" label="型号" />
              <el-table-column label="核数 / 线程" width="140">
                <template #default="{ row }">{{ row.cores || '-' }} C / {{ row.threads || '-' }} T</template>
              </el-table-column>
              <el-table-column label="主频" width="120">
                <template #default="{ row }">{{ row.max_speed_mhz ? (row.max_speed_mhz / 1000).toFixed(2) + ' GHz' : '-' }}</template>
              </el-table-column>
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="healthTag(row.status)" size="small">{{ healthLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
            </el-table>

            <el-divider content-position="left">内存（{{ detail?.memory?.length || 0 }} 条，共 {{ memTotalGB }} GB）</el-divider>
            <el-table :data="detail?.memory || []" stripe>
              <el-table-column prop="slot" label="槽位" min-width="160" />
              <el-table-column prop="manufacturer" label="制造商" width="120" />
              <el-table-column prop="part_number" label="PN" />
              <el-table-column label="容量" width="100">
                <template #default="{ row }">{{ row.capacity_mib ? (row.capacity_mib / 1024).toFixed(0) + ' GB' : '-' }}</template>
              </el-table-column>
              <el-table-column label="频率" width="100">
                <template #default="{ row }">{{ row.speed_mhz ? row.speed_mhz + ' MHz' : '-' }}</template>
              </el-table-column>
              <el-table-column prop="type" label="类型" width="100" />
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="healthTag(row.status)" size="small">{{ healthLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
            </el-table>

            <el-divider content-position="left">
              RAID / HBA 控制器
              <span v-if="detail?.controllers?.length" style="color:#909399;font-size:12px;margin-left:6px">
                共 {{ detail.controllers.length }} 个
              </span>
            </el-divider>
            <el-empty
              v-if="!detail?.controllers?.length"
              description="未检测到 RAID/HBA 控制器"
              :image-size="60"
            />
            <el-table v-else :data="detail.controllers" stripe>
              <el-table-column prop="name" label="名称" min-width="180" />
              <el-table-column prop="manufacturer" label="制造商" width="120" />
              <el-table-column prop="model" label="型号" min-width="160" />
              <el-table-column prop="firmware_version" label="固件版本" width="140" />
              <el-table-column label="缓存" width="100">
                <template #default="{ row }">{{ row.cache_mib ? row.cache_mib + ' MiB' : '-' }}</template>
              </el-table-column>
              <el-table-column label="支持的 RAID" min-width="160">
                <template #default="{ row }">{{ row.supported_raid_types || '-' }}</template>
              </el-table-column>
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="healthTag(row.status)" size="small">{{ healthLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
            </el-table>

            <el-divider content-position="left">
              虚拟卷 / RAID 阵列
              <span v-if="detail?.volumes?.length" style="color:#909399;font-size:12px;margin-left:6px">
                共 {{ detail.volumes.length }} 个
              </span>
            </el-divider>
            <el-empty
              v-if="!detail?.volumes?.length"
              description="未配置 RAID 阵列 / 虚拟卷"
              :image-size="60"
            />
            <el-table v-else :data="detail.volumes" stripe>
              <el-table-column prop="name" label="名称" min-width="160" />
              <el-table-column prop="raid_type" label="RAID 类型" width="120" />
              <el-table-column label="容量" width="120">
                <template #default="{ row }">{{ humanSize(row.capacity_bytes) }}</template>
              </el-table-column>
              <el-table-column label="块大小" width="100">
                <template #default="{ row }">{{ row.block_size_bytes ? row.block_size_bytes + ' B' : '-' }}</template>
              </el-table-column>
              <el-table-column prop="controller_name" label="所属控制器" min-width="160" />
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="healthTag(row.status)" size="small">{{ healthLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
            </el-table>

            <el-divider content-position="left">物理磁盘</el-divider>
            <el-table :data="detail?.storage || []" stripe>
              <el-table-column prop="name" label="名称" min-width="160" />
              <el-table-column prop="manufacturer" label="制造商" width="120" />
              <el-table-column prop="model" label="型号" min-width="160" />
              <el-table-column prop="serial_number" label="SN" width="180" />
              <el-table-column label="容量" width="100">
                <template #default="{ row }">{{ humanSize(row.capacity_bytes) }}</template>
              </el-table-column>
              <el-table-column prop="media_type" label="介质" width="90" />
              <el-table-column prop="protocol" label="协议" width="90" />
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="healthTag(row.status)" size="small">{{ healthLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
            </el-table>

            <el-divider content-position="left">网卡 / 端口</el-divider>
            <el-table :data="detail?.networks || []" stripe>
              <el-table-column prop="name" label="名称" min-width="160" />
              <el-table-column prop="manufacturer" label="制造商" width="120" />
              <el-table-column prop="model" label="型号" />
              <el-table-column prop="mac" label="MAC" width="180" />
              <el-table-column label="速率" width="120">
                <template #default="{ row }">{{ row.speed_mbps ? (row.speed_mbps >= 1000 ? (row.speed_mbps / 1000).toFixed(0) + ' Gbps' : row.speed_mbps + ' Mbps') : '-' }}</template>
              </el-table-column>
              <el-table-column label="链路" width="100">
                <template #default="{ row }">
                  <el-tag v-if="row.link_status" :type="row.link_status === 'LinkUp' ? 'success' : 'info'" size="small">
                    {{ row.link_status === 'LinkUp' ? '已连接' : row.link_status === 'LinkDown' ? '未连接' : row.link_status }}
                  </el-tag>
                  <span v-else>-</span>
                </template>
              </el-table-column>
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="healthTag(row.status)" size="small">{{ healthLabel(row.status) }}</el-tag>
                </template>
              </el-table-column>
            </el-table>
          </template>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="温度/风扇" name="sensors">
        <el-card>
          <el-table :data="detail?.sensors || []" stripe>
            <el-table-column prop="name" label="名称" min-width="180" />
            <el-table-column prop="type" label="类型" width="120" />
            <el-table-column label="读数" width="120">
              <template #default="{ row }">{{ row.reading }} {{ row.unit }}</template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="healthTag(row.status)">
                  {{ healthLabel(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="更新时间" width="180">
              <template #default="{ row }">{{ fmtTime(row.update_at) }}</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="事件日志" name="events">
        <el-card>
          <template #header>
            <div style="display:flex;align-items:center;justify-content:space-between">
              <span>事件日志（来自 BMC SEL / Lifecycle Log）</span>
              <div>
                <el-button size="small" :loading="loadingEvents" @click="loadEvents">刷新</el-button>
                <el-button size="small" type="primary" :loading="collecting" @click="onCollect">
                  立即采集
                </el-button>
              </div>
            </div>
          </template>
          <el-empty
            v-if="!loadingEvents && events.length === 0"
            description="暂无事件日志（可能 BMC SEL 为空，或者还未触发过采集）"
          >
            <el-button type="primary" :loading="collecting" @click="onCollect">立即采集</el-button>
          </el-empty>
          <template v-else>
            <el-table :data="events" stripe v-loading="loadingEvents">
              <el-table-column label="级别" width="100">
                <template #default="{ row }">
                  <el-tag :type="severityTag(row.severity)">{{ severityLabel(row.severity) }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="source" label="来源" width="120" />
              <el-table-column prop="message" label="内容" />
              <el-table-column label="发生时间" width="180">
                <template #default="{ row }">{{ fmtTime(row.occur_at) }}</template>
              </el-table-column>
            </el-table>
            <el-pagination
              style="margin-top: 12px; justify-content: flex-end; display: flex"
              :current-page="evtPage"
              :page-size="evtSize"
              :total="evtTotal"
              layout="total, prev, pager, next"
              @current-change="(v: number) => { evtPage = v; loadEvents() }"
            />
          </template>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="监控趋势" name="trend">
        <el-card>
          <template #header>
            <div style="display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px">
              <div style="display:flex;align-items:center;gap:12px">
                <span>历史趋势</span>
                <el-radio-group v-model="trendRange" size="small" @change="loadMetric">
                  <el-radio-button :value="6">6 小时</el-radio-button>
                  <el-radio-button :value="24">24 小时</el-radio-button>
                  <el-radio-button :value="168">7 天</el-radio-button>
                </el-radio-group>
                <span style="color:#909399;font-size:12px">
                  数据点数：<b>{{ trendPointCount }}</b>
                  <span v-if="trendCoverageHint" style="margin-left:6px;color:#e6a23c">
                    （{{ trendCoverageHint }}）
                  </span>
                </span>
              </div>
              <el-select v-model="metric" placeholder="选择指标" size="small" style="width: 280px" @change="loadMetric">
                <el-option
                  v-for="m in metricOptions"
                  :key="m.value"
                  :label="m.label"
                  :value="m.value"
                />
              </el-select>
            </div>
          </template>
          <el-empty
            v-if="trendEmpty"
            :description="
              collecting
                ? '正在后台采集，预计 10~30 秒…'
                : '该时间段内尚无采样点；可点击下方按钮立即采集，或切换更大的时间范围。后端开启内嵌采集（config.collect_interval）后会自动持续填充数据。'
            "
          >
            <el-button :loading="collecting" type="primary" @click="onCollect">立即采集</el-button>
          </el-empty>
          <div v-show="!trendEmpty" ref="chartDom" style="width: 100%; height: 360px"></div>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="维保记录" name="maints">
        <el-card>
          <template #header>
            <div style="display:flex;align-items:center;justify-content:space-between">
              <span>维保合同列表</span>
              <el-button type="primary" size="small" @click="$router.push('/maint')">前往维保中心</el-button>
            </div>
          </template>
          <el-empty v-if="!detail?.maints?.length" description="暂无维保记录" />
          <el-table v-else :data="detail.maints" stripe>
            <el-table-column prop="vendor" label="供应商" min-width="140" />
            <el-table-column prop="level" label="等级" width="120" />
            <el-table-column prop="contract" label="合同号" width="180" />
            <el-table-column label="起始日期" width="140">
              <template #default="{ row }">{{ fmtDate(row.start_at) }}</template>
            </el-table-column>
            <el-table-column label="到期日期" width="140">
              <template #default="{ row }">
                <span :style="{ color: rowExpiredColor(row) }">{{ fmtDate(row.end_at) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="120">
              <template #default="{ row }">
                <el-tag v-if="rowMaintStatus(row) === 'expired'" type="danger" size="small">已过保</el-tag>
                <el-tag v-else-if="rowMaintStatus(row) === 'near'" type="warning" size="small">即将到期</el-tag>
                <el-tag v-else type="success" size="small">在保</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="cost" label="金额" width="100">
              <template #default="{ row }">{{ row.cost ? row.cost.toFixed(2) : '-' }}</template>
            </el-table-column>
            <el-table-column prop="remark" label="备注" />
          </el-table>
        </el-card>
      </el-tab-pane>
      <el-tab-pane label="当前告警" name="alerts">
        <el-card>
          <el-table :data="detail?.alerts || []" stripe>
            <el-table-column label="级别" width="90">
              <template #default="{ row }">
                <el-tag :type="severityTag(row.severity)">{{ severityLabel(row.severity) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="标题" min-width="200">
              <template #default="{ row }">{{ row.title }}</template>
            </el-table-column>
            <el-table-column prop="message" label="内容" />
            <el-table-column label="最近时间" width="180">
              <template #default="{ row }">{{ fmtTime(row.last_at) }}</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>
    </el-tabs>

  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, computed, h, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, ArrowDown, Cpu, Box, Coin, Connection, Link } from '@element-plus/icons-vue'
import * as echarts from 'echarts'
import {
  getServerDetail,
  collectNow,
  listServerEvents,
  queryMetric,
  type ServerDetail,
  type EventRow,
  type MaintRow
} from '@/api/server'
import { powerControl } from '@/api/server'
import {
  fmtTime,
  severityLabel,
  severityTag,
  connStatusLabel,
  connStatusTag,
  healthLabel,
  healthTag,
  bmcWebUrl
} from '@/utils/format'

const route = useRoute()
const id = computed(() => Number(route.params.id))

const detail = ref<ServerDetail | null>(null)
const loading = ref(false)
const collecting = ref(false)
const tab = ref('inventory')

const events = ref<EventRow[]>([])
const evtPage = ref(1)
const evtSize = ref(20)
const evtTotal = ref(0)
const loadingEvents = ref(false)

const chartDom = ref<HTMLElement>()
let chart: echarts.ECharts | null = null
const metric = ref('')
const trendEmpty = ref(true)
const trendRange = ref(24) // 默认查询窗口：24 小时
const trendPointCount = ref(0)
const trendCoverageHint = ref('') // 当数据覆盖明显小于查询窗口时给出提示
const metricOptions = computed(() => {
  const arr: Array<{ label: string; value: string }> = [
    { label: '整机功耗 (W)', value: 'power.total_watts' }
  ]
  detail.value?.sensors.forEach((s) => {
    if (s.type === 'Temperature') {
      arr.push({ label: `${s.name} (${s.unit})`, value: `${s.type}.${s.name}` })
    }
  })
  return arr
})

const hasInventory = computed(() => {
  const d = detail.value
  if (!d) return false
  return (
    (d.processors?.length || 0) +
      (d.memory?.length || 0) +
      (d.storage?.length || 0) +
      (d.networks?.length || 0) >
    0
  )
})

const cpuModelShort = computed(() => {
  const cpus = detail.value?.processors || []
  if (cpus.length === 0) return '-'
  const m = (cpus[0].model || '').trim()
  if (!m) return cpus[0].manufacturer || '-'
  return m.length > 28 ? m.slice(0, 28) + '…' : m
})

const memTotalGB = computed(() => {
  const total = (detail.value?.memory || []).reduce((acc, m) => acc + (m.capacity_mib || 0), 0)
  return total ? Math.round(total / 1024) : 0
})

const diskTotalReadable = computed(() => {
  const total = (detail.value?.storage || []).reduce(
    (acc, d) => acc + (d.capacity_bytes || 0),
    0
  )
  return humanSize(total)
})

const warrantyExpired = computed(() => {
  const t = detail.value?.server.warranty_end
  if (!t) return false
  return new Date(t).getTime() < Date.now()
})

const warrantyDaysLeft = computed(() => {
  const t = detail.value?.server.warranty_end
  if (!t) return 0
  return Math.ceil((new Date(t).getTime() - Date.now()) / 86400000)
})

const warrantyNearby = computed(
  () => !warrantyExpired.value && warrantyDaysLeft.value > 0 && warrantyDaysLeft.value <= 30
)

function fmtDate(s?: string | null) {
  if (!s) return '-'
  const d = new Date(s)
  if (isNaN(d.getTime())) return s
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function humanSize(bytes?: number): string {
  if (!bytes || bytes <= 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  let i = 0
  let v = bytes
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(v >= 100 ? 0 : v >= 10 ? 1 : 2)} ${units[i]}`
}

function rowMaintStatus(r: MaintRow): 'expired' | 'near' | 'ok' {
  if (!r.end_at) return 'ok'
  const t = new Date(r.end_at).getTime()
  if (t < Date.now()) return 'expired'
  if (t - Date.now() <= 30 * 86400000) return 'near'
  return 'ok'
}

function rowExpiredColor(r: MaintRow) {
  const s = rowMaintStatus(r)
  if (s === 'expired') return '#f56c6c'
  if (s === 'near') return '#e6a23c'
  return undefined
}

async function load() {
  loading.value = true
  try {
    detail.value = await getServerDetail(id.value)
    if (!metric.value && metricOptions.value.length > 0) {
      metric.value = metricOptions.value[0].value
    }
  } finally {
    loading.value = false
  }
}

async function loadEvents() {
  loadingEvents.value = true
  try {
    const res = await listServerEvents(id.value, evtPage.value, evtSize.value)
    events.value = res.list
    evtTotal.value = res.total
  } finally {
    loadingEvents.value = false
  }
}

async function loadMetric() {
  if (!metric.value) {
    trendEmpty.value = true
    trendPointCount.value = 0
    trendCoverageHint.value = ''
    return
  }
  const to = Date.now()
  const from = to - trendRange.value * 60 * 60 * 1000

  // 不同时间窗口下数据点上限：按 1 分钟一个点估算并留 2 倍冗余，
  // 后端 limit 最大 50000，足够覆盖 1 分钟采集间隔下的 7 天数据。
  const limit =
    trendRange.value <= 6 ? 1000 : trendRange.value <= 24 ? 4000 : 25000

  const res = await queryMetric(id.value, metric.value, from, to, limit)
  trendPointCount.value = res.points?.length || 0
  trendCoverageHint.value = ''

  if (!res.points || res.points.length === 0) {
    trendEmpty.value = true
    chart?.clear()
    return
  }

  // 若数据覆盖明显短于查询窗口（< 1/3），告诉用户为何 X 轴上有大段空白
  const earliest = res.points[0].t
  const coverageMs = to - earliest
  if (coverageMs < (to - from) / 3) {
    const coverHours = Math.max(1, Math.round(coverageMs / 3600000))
    trendCoverageHint.value = `仅最近 ~${coverHours}h 有采样数据`
  }

  trendEmpty.value = false
  await nextTick()
  if (!chart && chartDom.value) {
    chart = echarts.init(chartDom.value)
  }
  chart?.setOption(
    {
      grid: { left: 50, right: 16, top: 30, bottom: 40 },
      tooltip: { trigger: 'axis' },
      // 固定 X 轴范围为查询窗口，避免「24 小时只画 12 小时」这种情况
      xAxis: {
        type: 'time',
        min: from,
        max: to
      },
      yAxis: { type: 'value', scale: true },
      series: [
        {
          type: 'line',
          smooth: true,
          showSymbol: false,
          connectNulls: false,
          areaStyle: { opacity: 0.15 },
          data: res.points.map((p) => [p.t, p.v])
        }
      ]
    },
    true
  )
}

async function onCollect() {
  collecting.value = true
  try {
    const res = await collectNow(id.value)
    if (res.event_count > 0) {
      ElMessage.success(`采集完成，新增事件 ${res.event_count} 条`)
    } else {
      ElMessage.success('采集完成（无新增事件）')
    }
    await load()
    await loadEvents()
    if (tab.value === 'trend') {
      await loadMetric()
    }
  } catch (e: any) {
    ElMessage.error(`采集失败：${e?.message || e}`)
  } finally {
    collecting.value = false
  }
}

// 首次进入详情页：DB 中无事件 + 服务器从未采集（或超过 1 天没采集），则后台自动跑一次。
// 失败不打扰用户，保留主动「立即采集」入口。
async function maybeAutoCollect() {
  if (!detail.value) return
  if (collecting.value) return
  const lastAt = detail.value.server.last_collect_at
  const lastTs = lastAt ? new Date(lastAt).getTime() : 0
  const stale = !lastTs || Date.now() - lastTs > 24 * 60 * 60 * 1000
  const noEvents = events.value.length === 0
  if (!stale && !noEvents) return
  collecting.value = true
  ElMessage.info('正在后台采集硬件信息 / 事件日志，约需 10~30 秒…')
  try {
    await collectNow(id.value)
    await load()
    await loadEvents()
  } catch {
    // 静默：用户可以手动点「立即采集」
  } finally {
    collecting.value = false
  }
}

function onOpenBMC() {
  if (!detail.value) return
  const url = bmcWebUrl(detail.value.server.bmc_ip)
  if (!url) {
    ElMessage.warning('未配置 BMC IP')
    return
  }
  window.open(url, '_blank', 'noopener,noreferrer')
}

async function onPower(action: string) {
  const labels: Record<string, string> = {
    on: '开机', off: '强制关机', graceful_off: '优雅关机',
    reboot: '重启', force_restart: '强制重启'
  }
  await ElMessageBox.confirm(
    h('div', null, [
      h('p', null, `确认对该服务器执行【${labels[action] || action}】？`),
      h('p', { style: 'color:#f56c6c' }, '该操作不可撤销。')
    ]),
    '电源操作确认',
    { type: 'warning' }
  )
  await powerControl(id.value, action)
  ElMessage.success('已下发')
}

watch(tab, async (v) => {
  if (v === 'trend') {
    await loadMetric()
  }
})

onMounted(async () => {
  await load()
  await loadEvents()
  maybeAutoCollect()
})
onBeforeUnmount(() => {
  chart?.dispose()
  chart = null
})
</script>

<style scoped lang="scss">
.overview-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}
.ov-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
}
.ov-icon {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
}
.ov-text {
  flex: 1;
  min-width: 0;
}
.ov-num {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}
.ov-lbl {
  font-size: 12px;
  color: #909399;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
