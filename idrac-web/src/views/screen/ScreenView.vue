<template>
  <div class="screen-page">
    <!-- 全屏装饰背景层：网格 + 扫光 + 角标 -->
    <div class="bg-grid"></div>
    <div class="bg-glow"></div>
    <div class="corner tl"></div>
    <div class="corner tr"></div>
    <div class="corner bl"></div>
    <div class="corner br"></div>

    <!-- 顶部标题栏 -->
    <header class="screen-header">
      <div class="title-wrap">
        <LogoMark :size="44" />
        <div class="title-text">
          <div class="t-main">
            iDRAC <span>统一监控大屏</span>
          </div>
          <div class="t-sub">DATA CENTER OPERATIONS DASHBOARD</div>
        </div>
      </div>
      <div class="clock-wrap">
        <div class="clock-time">{{ nowTime }}</div>
        <div class="clock-date">{{ nowDate }} · {{ nowWeekday }}</div>
      </div>
      <div class="header-actions">
        <div class="ind-row">
          <span class="ind-dot live"></span>
          <span class="ind-text">SYSTEM ONLINE</span>
        </div>
        <el-button class="back-btn" plain @click="$router.push('/dashboard')">
          <el-icon><ArrowLeft /></el-icon> 返回控制台
        </el-button>
      </div>
    </header>

    <!-- 主网格 -->
    <div class="screen-grid">
      <!-- 1. 左上：4 张 KPI -->
      <section class="cell stats" data-corner>
        <div class="cell-title">
          <span class="dot-led g"></span>
          资产汇总
          <span class="title-tag">REAL-TIME</span>
        </div>
        <div class="kpi-grid">
          <div class="kpi blue">
            <div class="kpi-icon"><el-icon><Cpu /></el-icon></div>
            <div class="kpi-body">
              <div class="k-value">{{ overview?.server_stats?.total ?? 0 }}</div>
              <div class="k-label">服务器总数</div>
            </div>
          </div>
          <div class="kpi green">
            <div class="kpi-icon"><el-icon><CircleCheck /></el-icon></div>
            <div class="kpi-body">
              <div class="k-value">{{ overview?.server_stats?.online ?? 0 }}</div>
              <div class="k-label">在线</div>
            </div>
          </div>
          <div class="kpi red">
            <div class="kpi-icon"><el-icon><CircleClose /></el-icon></div>
            <div class="kpi-body">
              <div class="k-value">{{ overview?.server_stats?.offline ?? 0 }}</div>
              <div class="k-label">离线</div>
            </div>
          </div>
          <div class="kpi orange">
            <div class="kpi-icon"><el-icon><Warning /></el-icon></div>
            <div class="kpi-body">
              <div class="k-value">{{ overview?.server_stats?.warning ?? 0 }}</div>
              <div class="k-label">告警中</div>
            </div>
          </div>
        </div>
      </section>

      <!-- 2. 中上：健康分布饼图 -->
      <section class="cell chart" data-corner>
        <div class="cell-title">
          <span class="dot-led c"></span>
          机房健康分布
        </div>
        <div ref="pieDom" class="chart-box"></div>
      </section>

      <!-- 3. 右上：告警级别柱图 -->
      <section class="cell chart" data-corner>
        <div class="cell-title">
          <span class="dot-led r"></span>
          告警按级别
        </div>
        <div ref="barDom" class="chart-box"></div>
      </section>

      <!-- 4. 左下：数据中心/机房健康热力（占两列） -->
      <section class="cell heatmap" style="grid-column: span 2" data-corner>
        <div class="cell-title">
          <span class="dot-led c"></span>
          数据中心 / 机房健康热力
          <span class="title-tag">{{ totalRacks }} RACKS · {{ totalServers }} SERVERS</span>
        </div>
        <div class="dc-list">
          <div v-for="dc in overview?.topology?.datacenters || []" :key="dc.id" class="dc-block">
            <div class="dc-name">
              <el-icon><OfficeBuilding /></el-icon>
              {{ dc.name }}<span class="dc-region">{{ dc.region || '-' }}</span>
            </div>
            <div class="rooms">
              <div v-for="room in dc.rooms" :key="room.id" class="room-block">
                <div class="room-name">
                  <el-icon><HomeFilled /></el-icon>
                  {{ room.name }}
                </div>
                <div class="rack-grid">
                  <div
                    v-for="rk in room.racks"
                    :key="rk.id"
                    class="rack-cell"
                    :class="rackHealthClass(rk)"
                    :title="`${rk.name}：${rk.server_count} 台（OK ${rk.health.ok} / 警 ${rk.health.warning} / 危 ${rk.health.critical}）`"
                  >
                    <div class="rc-name">{{ rk.name }}</div>
                    <div class="rc-count">{{ rk.server_count }}</div>
                  </div>
                </div>
                <el-empty v-if="!room.racks?.length" description="" :image-size="40" />
              </div>
            </div>
          </div>
          <el-empty v-if="!overview?.topology?.datacenters?.length" description="未配置数据中心" :image-size="60" />
        </div>
      </section>

      <!-- 5. 右下：活跃告警 Top -->
      <section class="cell alert-list" data-corner>
        <div class="cell-title">
          <span class="dot-led r"></span>
          活跃告警 Top 20
          <span v-if="overview?.firing_top?.length" class="title-tag warn">
            {{ overview.firing_top.length }} ACTIVE
          </span>
        </div>
        <div class="alerts">
          <div
            v-for="a in overview?.firing_top || []"
            :key="a.id"
            class="alert-row"
            :class="`sev-${a.severity}`"
          >
            <span class="al-sev">{{ severityLabel(a.severity) }}</span>
            <div class="al-body">
              <div class="al-title">{{ a.title }}</div>
              <div class="al-meta">
                <el-icon size="10"><Cpu /></el-icon>
                {{ a.hostname || a.bmc_ip }}
                <span class="al-dot">·</span>
                {{ fmtTime(a.last_at) }}
              </div>
            </div>
          </div>
          <el-empty v-if="!overview?.firing_top?.length" description="当前无活跃告警" :image-size="60" />
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick, computed } from 'vue'
import * as echarts from 'echarts'
import { screenApi, type ScreenOverview } from '@/api/screen'
import type { TopologyRack } from '@/api/dc'
import { severityLabel, fmtTime } from '@/utils/format'
import {
  ArrowLeft,
  Cpu,
  CircleCheck,
  CircleClose,
  Warning,
  OfficeBuilding,
  HomeFilled
} from '@element-plus/icons-vue'
import LogoMark from '@/layouts/LogoMark.vue'

const overview = ref<ScreenOverview | null>(null)
const pieDom = ref<HTMLElement>()
const barDom = ref<HTMLElement>()
let pie: echarts.ECharts | null = null
let bar: echarts.ECharts | null = null
const nowTime = ref('')
const nowDate = ref('')
const nowWeekday = ref('')
let timer: number | null = null
let pollTimer: number | null = null

const totalRacks = computed(() => {
  let c = 0
  overview.value?.topology?.datacenters?.forEach((dc) => {
    dc.rooms.forEach((r) => (c += r.racks.length))
  })
  return c
})
const totalServers = computed(() => {
  let c = 0
  overview.value?.topology?.datacenters?.forEach((dc) => {
    dc.rooms.forEach((r) => r.racks.forEach((rk) => (c += rk.server_count)))
  })
  return c
})

async function load() {
  overview.value = await screenApi.overview()
  renderCharts()
}

function renderCharts() {
  if (!overview.value) return
  if (!pie && pieDom.value) pie = echarts.init(pieDom.value, 'dark')
  if (!bar && barDom.value) bar = echarts.init(barDom.value, 'dark')

  // 健康分布
  let ok = 0,
    warn = 0,
    crit = 0,
    unk = 0
  overview.value.topology?.datacenters?.forEach((dc) => {
    dc.rooms.forEach((r) => {
      r.racks.forEach((rk) => {
        ok += rk.health.ok
        warn += rk.health.warning
        crit += rk.health.critical
        unk += rk.health.unknown
      })
    })
  })
  pie?.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      backgroundColor: 'rgba(13, 22, 50, 0.92)',
      borderColor: 'rgba(78, 192, 255, 0.5)',
      textStyle: { color: '#d8eaff' }
    },
    legend: {
      bottom: 0,
      icon: 'circle',
      textStyle: { color: '#a8b4cf', fontSize: 11 },
      itemGap: 14
    },
    series: [
      {
        type: 'pie',
        radius: ['52%', '78%'],
        center: ['50%', '46%'],
        avoidLabelOverlap: true,
        label: {
          show: true,
          color: '#d8eaff',
          fontSize: 11,
          formatter: '{b}\n{c} ({d}%)'
        },
        labelLine: { lineStyle: { color: 'rgba(168,180,207,0.4)' } },
        itemStyle: {
          borderColor: '#0a1130',
          borderWidth: 2,
          shadowBlur: 14,
          shadowColor: 'rgba(78, 192, 255, 0.35)'
        },
        data: [
          { value: ok, name: '正常', itemStyle: { color: '#52ffb3' } },
          { value: warn, name: '警告', itemStyle: { color: '#ffb547' } },
          { value: crit, name: '严重', itemStyle: { color: '#ff4d6d' } },
          { value: unk, name: '未知', itemStyle: { color: '#8a96a8' } }
        ]
      }
    ]
  })

  // 告警柱图
  const as = overview.value.alert_stats
  bar?.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(13, 22, 50, 0.92)',
      borderColor: 'rgba(78, 192, 255, 0.5)',
      textStyle: { color: '#d8eaff' },
      axisPointer: { type: 'shadow', shadowStyle: { color: 'rgba(78, 192, 255, 0.08)' } }
    },
    grid: { left: 40, right: 16, top: 24, bottom: 28 },
    xAxis: {
      type: 'category',
      data: ['Critical', 'Warning', '总活跃', '今日'],
      axisLine: { lineStyle: { color: 'rgba(168,180,207,0.3)' } },
      axisLabel: { color: '#a8b4cf', fontSize: 11 },
      axisTick: { show: false }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      splitLine: { lineStyle: { color: 'rgba(168,180,207,0.12)', type: 'dashed' } },
      axisLabel: { color: '#a8b4cf', fontSize: 11 }
    },
    series: [
      {
        type: 'bar',
        barWidth: 26,
        itemStyle: {
          borderRadius: [4, 4, 0, 0],
          shadowBlur: 8,
          shadowColor: 'rgba(78, 192, 255, 0.3)'
        },
        data: [
          {
            value: as?.critical || 0,
            itemStyle: {
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: '#ff4d6d' },
                { offset: 1, color: '#8a1a30' }
              ])
            }
          },
          {
            value: as?.warning || 0,
            itemStyle: {
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: '#ffb547' },
                { offset: 1, color: '#7a5520' }
              ])
            }
          },
          {
            value: as?.firing || 0,
            itemStyle: {
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: '#4ec0ff' },
                { offset: 1, color: '#1b4e88' }
              ])
            }
          },
          {
            value: as?.today || 0,
            itemStyle: {
              color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                { offset: 0, color: '#b84dff' },
                { offset: 1, color: '#4a1b88' }
              ])
            }
          }
        ]
      }
    ]
  })
}

function rackHealthClass(rk: TopologyRack) {
  if (rk.health.critical > 0) return 'h-critical'
  if (rk.health.warning > 0) return 'h-warning'
  if (rk.server_count === 0) return 'h-empty'
  return 'h-ok'
}

function tick() {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  nowTime.value = `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
  nowDate.value = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
  const wk = ['SUN', 'MON', 'TUE', 'WED', 'THU', 'FRI', 'SAT']
  nowWeekday.value = wk[d.getDay()]
}

onMounted(async () => {
  await nextTick()
  await load()
  tick()
  timer = window.setInterval(tick, 1000)
  pollTimer = window.setInterval(load, 15000)
  window.addEventListener('resize', onResize)
})

function onResize() {
  pie?.resize()
  bar?.resize()
}

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
  if (pollTimer) window.clearInterval(pollTimer)
  pie?.dispose()
  bar?.dispose()
  window.removeEventListener('resize', onResize)
})
</script>

<style scoped lang="scss">
/* ===== 整体背景 ===== */
.screen-page {
  position: relative;
  background:
    radial-gradient(circle at 20% 0%, rgba(78, 192, 255, 0.12), transparent 40%),
    radial-gradient(circle at 100% 100%, rgba(184, 77, 255, 0.12), transparent 45%),
    linear-gradient(135deg, #050a1f 0%, #0a1130 50%, #0d0a25 100%);
  color: #d8eaff;
  min-height: 100vh;
  padding: 16px 20px 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  overflow: hidden;
}

/* 全屏网格背景层（弱透明） */
.bg-grid {
  position: fixed;
  inset: 0;
  background-image:
    linear-gradient(rgba(78, 192, 255, 0.06) 1px, transparent 1px),
    linear-gradient(90deg, rgba(78, 192, 255, 0.06) 1px, transparent 1px);
  background-size: 48px 48px;
  pointer-events: none;
  z-index: 0;
}
.bg-glow {
  position: fixed;
  top: -10%;
  left: 50%;
  transform: translateX(-50%);
  width: 80%;
  height: 60%;
  background: radial-gradient(ellipse, rgba(78, 192, 255, 0.18) 0%, transparent 70%);
  pointer-events: none;
  z-index: 0;
  animation: aurora 12s ease-in-out infinite;
}
@keyframes aurora {
  0%, 100% { opacity: 0.7; transform: translateX(-50%) scale(1); }
  50% { opacity: 1; transform: translateX(-50%) scale(1.05); }
}

/* 屏幕四角科技感装饰 */
.corner {
  position: fixed;
  width: 32px;
  height: 32px;
  border: 2px solid #4ec0ff;
  pointer-events: none;
  z-index: 1;
  &.tl { top: 10px; left: 10px; border-right: none; border-bottom: none; }
  &.tr { top: 10px; right: 10px; border-left: none; border-bottom: none; }
  &.bl { bottom: 10px; left: 10px; border-right: none; border-top: none; }
  &.br { bottom: 10px; right: 10px; border-left: none; border-top: none; }
}

/* ===== 顶部 ===== */
.screen-header {
  position: relative;
  z-index: 2;
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  padding: 6px 12px 14px;
  border-bottom: 1px solid rgba(78, 192, 255, 0.25);
  &::after {
    content: '';
    position: absolute;
    bottom: -1px;
    left: 8%;
    right: 8%;
    height: 1px;
    background: linear-gradient(90deg, transparent, #4ec0ff 50%, transparent);
    box-shadow: 0 0 12px #4ec0ff;
  }
}
.title-wrap {
  display: flex;
  align-items: center;
  gap: 14px;
}
.title-text {
  line-height: 1.15;
  .t-main {
    font-size: 26px;
    font-weight: 800;
    letter-spacing: 2px;
    background: linear-gradient(120deg, #4ec0ff 20%, #b84dff 80%);
    -webkit-background-clip: text;
    background-clip: text;
    color: transparent;
    span { font-weight: 500; }
  }
  .t-sub {
    margin-top: 4px;
    font-size: 11px;
    letter-spacing: 3px;
    color: #6b80ad;
    font-family: 'Consolas', 'Monaco', monospace;
  }
}

.clock-wrap {
  text-align: center;
  font-family: 'Consolas', 'Monaco', monospace;
  .clock-time {
    font-size: 30px;
    font-weight: 700;
    letter-spacing: 4px;
    color: #79e8ff;
    text-shadow: 0 0 14px rgba(121, 232, 255, 0.55);
    font-variant-numeric: tabular-nums;
  }
  .clock-date {
    margin-top: 2px;
    font-size: 12px;
    letter-spacing: 2px;
    color: #6b80ad;
  }
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 14px;
  .ind-row {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 12px;
    border-radius: 14px;
    background: rgba(82, 255, 179, 0.08);
    border: 1px solid rgba(82, 255, 179, 0.3);
    .ind-dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: #52ffb3;
      box-shadow: 0 0 8px #52ffb3;
      &.live { animation: pulse 1.6s infinite; }
    }
    .ind-text {
      font-size: 11px;
      letter-spacing: 1.5px;
      color: #52ffb3;
      font-family: 'Consolas', monospace;
    }
  }
}
.back-btn {
  background: rgba(78, 192, 255, 0.08) !important;
  border: 1px solid rgba(78, 192, 255, 0.3) !important;
  color: #79e8ff !important;
  &:hover {
    background: rgba(78, 192, 255, 0.16) !important;
    border-color: #4ec0ff !important;
  }
}
@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.5; transform: scale(1.2); }
}

/* ===== 主网格 ===== */
.screen-grid {
  position: relative;
  z-index: 2;
  flex: 1;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  grid-auto-rows: minmax(240px, auto);
  gap: 14px;
}

/* 通用卡片 + 四角描线 */
.cell {
  position: relative;
  background: linear-gradient(135deg, rgba(13, 22, 50, 0.78), rgba(20, 16, 50, 0.66));
  border: 1px solid rgba(78, 192, 255, 0.18);
  border-radius: 8px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  box-shadow: 0 0 24px rgba(78, 192, 255, 0.06) inset, 0 4px 18px rgba(0, 0, 0, 0.3);
  backdrop-filter: blur(6px);
}
.cell[data-corner] {
  &::before,
  &::after {
    content: '';
    position: absolute;
    width: 16px;
    height: 16px;
    border: 1px solid #4ec0ff;
    pointer-events: none;
  }
  &::before { top: -1px; left: -1px; border-right: none; border-bottom: none; }
  &::after { bottom: -1px; right: -1px; border-left: none; border-top: none; }
}

.cell-title {
  font-size: 14px;
  color: #79e8ff;
  letter-spacing: 2px;
  margin-bottom: 10px;
  padding-bottom: 8px;
  display: flex;
  align-items: center;
  gap: 8px;
  border-bottom: 1px dashed rgba(78, 192, 255, 0.25);
  font-weight: 600;
  .dot-led {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    box-shadow: 0 0 8px currentColor;
    &.c { color: #4ec0ff; background: #4ec0ff; }
    &.g { color: #52ffb3; background: #52ffb3; }
    &.r { color: #ff4d6d; background: #ff4d6d; }
  }
  .title-tag {
    margin-left: auto;
    font-size: 10px;
    letter-spacing: 1.5px;
    color: #6b80ad;
    padding: 2px 8px;
    border: 1px solid rgba(78, 192, 255, 0.3);
    border-radius: 4px;
    font-family: 'Consolas', monospace;
    &.warn { color: #ff4d6d; border-color: rgba(255, 77, 109, 0.4); }
  }
}

/* ===== KPI 卡片 ===== */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  flex: 1;
}
.kpi {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 6px;
  position: relative;
  background: linear-gradient(135deg, rgba(78, 192, 255, 0.08), rgba(78, 192, 255, 0.02));
  border: 1px solid rgba(78, 192, 255, 0.18);
  overflow: hidden;
  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    width: 3px;
    background: linear-gradient(180deg, #4ec0ff, #b84dff);
  }
  .kpi-icon {
    width: 42px;
    height: 42px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 20px;
    color: #4ec0ff;
    background: rgba(78, 192, 255, 0.1);
    border: 1px solid rgba(78, 192, 255, 0.3);
  }
  .k-value {
    font-size: 30px;
    font-weight: 800;
    color: #79e8ff;
    line-height: 1;
    text-shadow: 0 0 10px rgba(121, 232, 255, 0.45);
    font-variant-numeric: tabular-nums;
  }
  .k-label {
    margin-top: 4px;
    font-size: 12px;
    color: #a8b4cf;
    letter-spacing: 0.5px;
  }
  &.green {
    border-color: rgba(82, 255, 179, 0.3);
    &::before { background: linear-gradient(180deg, #52ffb3, #1a8a5e); }
    .kpi-icon { color: #52ffb3; background: rgba(82, 255, 179, 0.1); border-color: rgba(82, 255, 179, 0.3); }
    .k-value { color: #52ffb3; text-shadow: 0 0 10px rgba(82, 255, 179, 0.5); }
  }
  &.red {
    border-color: rgba(255, 77, 109, 0.3);
    &::before { background: linear-gradient(180deg, #ff4d6d, #8a1a30); }
    .kpi-icon { color: #ff4d6d; background: rgba(255, 77, 109, 0.1); border-color: rgba(255, 77, 109, 0.3); }
    .k-value { color: #ff4d6d; text-shadow: 0 0 10px rgba(255, 77, 109, 0.5); }
  }
  &.orange {
    border-color: rgba(255, 181, 71, 0.3);
    &::before { background: linear-gradient(180deg, #ffb547, #7a5520); }
    .kpi-icon { color: #ffb547; background: rgba(255, 181, 71, 0.1); border-color: rgba(255, 181, 71, 0.3); }
    .k-value { color: #ffb547; text-shadow: 0 0 10px rgba(255, 181, 71, 0.5); }
  }
}

/* ===== 图表 ===== */
.chart-box {
  flex: 1;
  min-height: 220px;
}

/* ===== 热力图（数据中心） ===== */
.dc-list {
  flex: 1;
  overflow: auto;
  padding-right: 4px;
  &::-webkit-scrollbar { width: 6px; }
  &::-webkit-scrollbar-thumb { background: rgba(78, 192, 255, 0.3); border-radius: 3px; }
}
.dc-block { margin-bottom: 14px; }
.dc-name {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: #79e8ff;
  margin-bottom: 8px;
  padding: 3px 10px;
  border-radius: 14px;
  background: rgba(78, 192, 255, 0.08);
  border: 1px solid rgba(78, 192, 255, 0.25);
  .dc-region {
    margin-left: 6px;
    color: #6b80ad;
    font-size: 11px;
  }
}
.rooms {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
.room-block {
  background: rgba(78, 192, 255, 0.04);
  border: 1px dashed rgba(78, 192, 255, 0.18);
  border-radius: 6px;
  padding: 8px 10px;
  min-width: 240px;
}
.room-name {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: #a8b4cf;
  margin-bottom: 6px;
}
.rack-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(62px, 1fr));
  gap: 5px;
}
.rack-cell {
  background: rgba(255, 255, 255, 0.04);
  font-size: 10.5px;
  padding: 6px 5px;
  text-align: center;
  border-radius: 4px;
  border: 1px solid transparent;
  cursor: help;
  transition: all 0.18s;
  &:hover { transform: translateY(-1px); }
  .rc-name {
    color: #d8eaff;
    font-weight: 500;
  }
  .rc-count {
    font-size: 16px;
    font-weight: 700;
    margin-top: 2px;
    font-variant-numeric: tabular-nums;
  }
  &.h-ok {
    background: rgba(82, 255, 179, 0.16);
    border-color: rgba(82, 255, 179, 0.4);
    .rc-count { color: #52ffb3; text-shadow: 0 0 6px rgba(82, 255, 179, 0.6); }
  }
  &.h-warning {
    background: rgba(255, 181, 71, 0.16);
    border-color: rgba(255, 181, 71, 0.45);
    .rc-count { color: #ffb547; text-shadow: 0 0 6px rgba(255, 181, 71, 0.6); }
  }
  &.h-critical {
    background: rgba(255, 77, 109, 0.18);
    border-color: rgba(255, 77, 109, 0.55);
    animation: critPulse 1.8s infinite;
    .rc-count { color: #ff4d6d; text-shadow: 0 0 6px rgba(255, 77, 109, 0.65); }
  }
  &.h-empty {
    color: #6b80ad;
    background: rgba(168, 180, 207, 0.04);
    border-color: rgba(168, 180, 207, 0.15);
    .rc-count { color: #6b80ad; }
  }
}
@keyframes critPulse {
  0%, 100% { box-shadow: 0 0 0 0 rgba(255, 77, 109, 0.55); }
  50% { box-shadow: 0 0 12px 2px rgba(255, 77, 109, 0.65); }
}

/* ===== 告警列表 ===== */
.alerts {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-right: 4px;
  &::-webkit-scrollbar { width: 6px; }
  &::-webkit-scrollbar-thumb { background: rgba(78, 192, 255, 0.3); border-radius: 3px; }
}
.alert-row {
  display: grid;
  grid-template-columns: 64px 1fr;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: 5px;
  background: rgba(78, 192, 255, 0.05);
  border-left: 3px solid rgba(78, 192, 255, 0.4);
  .al-sev {
    text-align: center;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.5px;
    padding: 3px 0;
    border-radius: 4px;
    background: rgba(78, 192, 255, 0.18);
    color: #4ec0ff;
  }
  .al-title {
    font-size: 13px;
    color: #d8eaff;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .al-meta {
    margin-top: 3px;
    display: flex;
    align-items: center;
    gap: 4px;
    color: #6b80ad;
    font-size: 11px;
    font-family: 'Consolas', monospace;
    .al-dot { color: rgba(168, 180, 207, 0.5); }
  }
  &.sev-critical {
    background: rgba(255, 77, 109, 0.08);
    border-left-color: #ff4d6d;
    .al-sev { background: rgba(255, 77, 109, 0.2); color: #ff4d6d; }
  }
  &.sev-warning {
    background: rgba(255, 181, 71, 0.08);
    border-left-color: #ffb547;
    .al-sev { background: rgba(255, 181, 71, 0.2); color: #ffb547; }
  }
  &.sev-info {
    background: rgba(78, 192, 255, 0.06);
    border-left-color: #4ec0ff;
  }
}

/* ===== el-empty 在深色下的字色 ===== */
:deep(.el-empty__description p) {
  color: #6b80ad !important;
}
</style>
