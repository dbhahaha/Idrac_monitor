<template>
  <el-container class="layout">
    <!-- 侧栏：深色渐变 + 发光 LOGO + 图标导航 -->
    <el-aside :width="collapsed ? '64px' : '232px'" class="aside">
      <div class="logo-area">
        <LogoMark :size="collapsed ? 32 : 36" />
        <div v-if="!collapsed" class="logo-text">
          <span class="brand">iDRAC</span>
          <span class="sub">{{ t('app.title') }}</span>
        </div>
      </div>

      <div class="menu-scroll">
        <el-menu
          :default-active="route.path"
          :collapse="collapsed"
          :unique-opened="true"
          background-color="transparent"
          text-color="#a8b4cf"
          active-text-color="#79e8ff"
          router
        >
          <template v-for="r in menuRoutes" :key="r.path">
            <el-menu-item :index="r.path" class="nav-item">
              <el-icon v-if="r.meta?.icon">
                <component :is="resolveIcon(r.meta.icon)" />
              </el-icon>
              <template #title>{{ menuTitle(r) }}</template>
            </el-menu-item>
          </template>
        </el-menu>
      </div>

      <!-- 底部版本信息 -->
      <div v-if="!collapsed" class="aside-footer">
        <span class="dot live"></span>
        <span>系统正常运行</span>
      </div>
    </el-aside>

    <el-container>
      <!-- 顶部毛玻璃栏 -->
      <el-header class="header">
        <div class="header-left">
          <el-icon class="collapse-icon" @click="collapsed = !collapsed">
            <Fold v-if="!collapsed" />
            <Expand v-else />
          </el-icon>
          <div class="crumbs">
            <el-icon><HomeFilled /></el-icon>
            <span class="crumb-cur">{{ currentTitle }}</span>
          </div>
        </div>

        <div class="header-right">
          <el-tooltip content="打开监控大屏" placement="bottom">
            <el-button class="ico-btn" :icon="Monitor" circle @click="openScreen" />
          </el-tooltip>

          <el-tooltip content="刷新页面" placement="bottom">
            <el-button class="ico-btn" :icon="Refresh" circle @click="reloadPage" />
          </el-tooltip>

          <el-divider direction="vertical" />

          <el-dropdown
            v-if="userStore.tenants.length > 1"
            trigger="click"
            @command="onTenantSelect"
          >
            <span class="header-pill">
              <el-icon><OfficeBuilding /></el-icon>
              {{ tenantLabel }}
              <el-icon size="12"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item
                  v-for="t in userStore.tenants"
                  :key="t.id"
                  :command="String(t.id)"
                >
                  {{ t.name }} ({{ t.id }})
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>

          <el-dropdown trigger="click" @command="onLocale">
            <span class="header-pill">
              <el-icon><Promotion /></el-icon>
              {{ locale === 'en-US' ? 'EN' : '中文' }}
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="zh-CN">中文</el-dropdown-item>
                <el-dropdown-item command="en-US">English</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>

          <el-dropdown trigger="click" @command="onCommand">
            <span class="user-info">
              <el-avatar :size="32" class="user-avatar">
                {{ (userStore.info?.nickname || userStore.info?.username || '?')[0] }}
              </el-avatar>
              <div class="user-meta">
                <span class="u-name">{{ userStore.info?.nickname || userStore.info?.username }}</span>
                <span class="u-role">{{ roleLabel }}</span>
              </div>
              <el-icon size="12"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><UserFilled /></el-icon> {{ t('common.profile') }}
                </el-dropdown-item>
                <el-dropdown-item command="logout" divided>
                  <el-icon><SwitchButton /></el-icon> {{ t('common.logout') }}
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { useI18n } from 'vue-i18n'
import { setLocale, type Locale } from '@/locales'
import * as ElIcons from '@element-plus/icons-vue'
import {
  Monitor,
  Promotion,
  OfficeBuilding,
  Fold,
  Expand,
  ArrowDown,
  HomeFilled,
  Refresh,
  UserFilled,
  SwitchButton
} from '@element-plus/icons-vue'
import { myTenants } from '@/api/tenant'
import { ElMessage } from 'element-plus'
import LogoMark from './LogoMark.vue'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const { t, locale } = useI18n()

const collapsed = ref(false)

// 路由 name -> i18n key 映射
const menuI18nMap: Record<string, string> = {
  Dashboard: 'menu.dashboard',
  Assets: 'menu.assets',
  Rack3D: 'menu.rack3d',
  RackAssign: 'menu.rackAssign',
  Alerts: 'menu.alerts',
  AlertRules: 'menu.alertRules',
  Notify: 'menu.notify',
  Maint: 'menu.maint',
  LifecycleTickets: 'menu.lifecycle',
  SystemSSO: 'menu.sso',
  SystemTenants: 'menu.tenants',
  SystemUsers: 'menu.users',
  SystemAudit: 'menu.audit',
  Reports: 'menu.reports'
}
function menuTitle(r: any) {
  const key = menuI18nMap[r.name as string]
  if (key) return t(key)
  return r.meta?.title
}

// 把 route.meta.icon 中的字符串名解析为 @element-plus/icons-vue 实际组件。
// 之前直接 :is="'Setting'" 这种字符串只有在组件被 setup 显式 import 后才能找到，
// 这里统一从 ElIcons 命名空间里取，新增菜单时不用再改 BasicLayout。
function resolveIcon(name: any) {
  if (!name) return null
  if (typeof name !== 'string') return name
  return (ElIcons as Record<string, any>)[name] || null
}
function onLocale(cmd: Locale) {
  setLocale(cmd)
  window.location.reload()
}

const menuRoutes = computed(() => {
  const all = router.options.routes.find((r) => r.path === '/')?.children || []
  const role = userStore.info?.role || ''
  const perms = userStore.info?.permissions || []
  const isSuper = role === 'super_admin'
  return all
    .filter((r) => {
      if (r.meta?.hidden) return false
      const roles = (r.meta?.roles as string[]) || []
      if (roles.length && !roles.includes(role)) return false
      const perm = r.meta?.permission as string | undefined
      if (perm && !isSuper && !perms.includes(perm)) return false
      return true
    })
    .map((r) => ({ ...r, path: '/' + r.path }))
})

// 当前页标题
const currentTitle = computed(() => {
  const r: any = menuRoutes.value.find((m) => m.path === route.path)
  if (r) return menuTitle(r)
  return route.meta?.title || '控制台'
})

function onCommand(cmd: string) {
  if (cmd === 'logout') {
    userStore.logout().then(() => router.push('/login'))
  } else if (cmd === 'profile') {
    router.push('/profile')
  }
}

function openScreen() {
  window.open('/#/screen', '_blank')
}

function reloadPage() {
  window.location.reload()
}

const tenantLabel = computed(() => {
  const cur = userStore.tenants.find((x) => x.id === userStore.currentTenant)
  return cur?.name || `T${userStore.currentTenant}`
})

const roleLabel = computed(() => {
  const r = userStore.info?.role
  switch (r) {
    case 'super_admin':
      return '超级管理员'
    case 'admin':
      return '管理员'
    case 'operator':
      return '运维'
    case 'auditor':
      return '审计'
    case 'viewer':
      return '只读'
    default:
      return r || '-'
  }
})

async function refreshTenants() {
  try {
    const res = await myTenants()
    userStore.setTenantList(res.list || [], res.current ?? 0)
  } catch {
    /* ignore */
  }
}

async function onTenantSelect(cmd: string) {
  const tid = Number(cmd)
  if (Number.isNaN(tid) || tid === userStore.currentTenant) return
  try {
    await userStore.switchTenantCtx(tid)
    ElMessage.success('已切换租户')
    await refreshTenants()
    location.reload()
  } catch {
    /* axios 已提示 */
  }
}

onMounted(() => {
  refreshTenants()
})
</script>

<style scoped lang="scss">
.layout {
  height: 100vh;
}

/* ===== 侧栏 ===== */
.aside {
  background: linear-gradient(180deg, #0a1335 0%, #131a44 50%, #0e0f33 100%);
  transition: width 0.25s;
  overflow: hidden;
  position: relative;
  display: flex;
  flex-direction: column;
  /* 右侧描边发光 */
  box-shadow: 1px 0 0 rgba(78, 192, 255, 0.18);
  &::before {
    content: '';
    position: absolute;
    top: 0;
    right: 0;
    bottom: 0;
    width: 1px;
    background: linear-gradient(
      180deg,
      transparent 0%,
      rgba(78, 192, 255, 0.4) 30%,
      rgba(184, 77, 255, 0.35) 70%,
      transparent 100%
    );
    pointer-events: none;
  }
}

.logo-area {
  height: 60px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  position: relative;
  border-bottom: 1px solid rgba(78, 192, 255, 0.12);
  &::after {
    content: '';
    position: absolute;
    bottom: -1px;
    left: 16px;
    right: 16px;
    height: 1px;
    background: linear-gradient(90deg, transparent, rgba(78, 192, 255, 0.5), transparent);
  }
}
.logo-text {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
  .brand {
    font-size: 18px;
    font-weight: 800;
    background: linear-gradient(120deg, #4ec0ff 0%, #b84dff 100%);
    -webkit-background-clip: text;
    background-clip: text;
    color: transparent;
    letter-spacing: 1px;
  }
  .sub {
    font-size: 11px;
    color: #758bb5;
    margin-top: 2px;
  }
}

.menu-scroll {
  flex: 1;
  overflow-y: auto;
  padding: 8px 0;
  /* 滚动条隐形 */
  &::-webkit-scrollbar { width: 4px; }
  &::-webkit-scrollbar-thumb { background: rgba(78, 192, 255, 0.25); border-radius: 2px; }
}

:deep(.el-menu) {
  border-right: none;
  background: transparent !important;
}
:deep(.el-menu-item) {
  margin: 2px 10px;
  padding: 0 14px !important;
  border-radius: 8px;
  height: 42px;
  line-height: 42px;
  transition: all 0.18s;
  color: #a8b4cf !important;
  background: transparent !important;
  &:hover {
    background: rgba(78, 192, 255, 0.08) !important;
    color: #d8eaff !important;
  }
  .el-icon {
    color: #758bb5;
    transition: color 0.18s;
  }
  &:hover .el-icon {
    color: #4ec0ff;
  }
}
:deep(.el-menu-item.is-active) {
  color: #79e8ff !important;
  background: linear-gradient(90deg, rgba(78, 192, 255, 0.18), rgba(184, 77, 255, 0.1)) !important;
  position: relative;
  font-weight: 600;
  box-shadow: inset 0 0 0 1px rgba(78, 192, 255, 0.35), 0 0 16px rgba(78, 192, 255, 0.15);
  .el-icon { color: #4ec0ff; }
  &::before {
    content: '';
    position: absolute;
    left: -10px;
    top: 8px;
    bottom: 8px;
    width: 3px;
    border-radius: 2px;
    background: linear-gradient(180deg, #4ec0ff, #b84dff);
    box-shadow: 0 0 8px #4ec0ff;
  }
}

.aside-footer {
  padding: 10px 16px;
  font-size: 11px;
  color: #758bb5;
  border-top: 1px solid rgba(78, 192, 255, 0.1);
  display: flex;
  align-items: center;
  gap: 6px;
  .dot {
    display: inline-block;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: #52ffb3;
    &.live { box-shadow: 0 0 8px #52ffb3; animation: pulse 2s infinite; }
  }
}
@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

/* ===== 顶部栏 ===== */
.header {
  background: rgba(255, 255, 255, 0.7);
  backdrop-filter: blur(10px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  border-bottom: 1px solid rgba(78, 192, 255, 0.18);
  box-shadow: 0 1px 8px rgba(13, 22, 50, 0.04);
  height: 60px !important;
}
.header-left {
  display: flex;
  align-items: center;
  gap: 14px;
}
.collapse-icon {
  font-size: 20px;
  cursor: pointer;
  color: #5b6478;
  padding: 6px;
  border-radius: 6px;
  transition: all 0.18s;
  &:hover {
    background: rgba(78, 192, 255, 0.08);
    color: #4ec0ff;
  }
}
.crumbs {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  color: #5b6478;
  .crumb-cur {
    font-weight: 600;
    color: #303133;
    margin-left: 4px;
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
.ico-btn {
  background: transparent !important;
  border: 1px solid rgba(78, 192, 255, 0.25) !important;
  color: #4ec0ff !important;
  &:hover {
    background: rgba(78, 192, 255, 0.08) !important;
    border-color: #4ec0ff !important;
    color: #2196ff !important;
  }
}
.header-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  font-size: 13px;
  color: #5b6478;
  padding: 6px 12px;
  border-radius: 14px;
  background: rgba(78, 192, 255, 0.06);
  border: 1px solid rgba(78, 192, 255, 0.18);
  transition: all 0.18s;
  &:hover {
    background: rgba(78, 192, 255, 0.12);
    color: #2196ff;
  }
}

.user-info {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  margin-left: 6px;
  padding: 4px 10px 4px 4px;
  border-radius: 24px;
  transition: all 0.18s;
  &:hover { background: rgba(78, 192, 255, 0.08); }
}
.user-avatar {
  background: linear-gradient(135deg, #4ec0ff, #b84dff) !important;
  color: #fff !important;
  font-weight: 700;
}
.user-meta {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
  .u-name { font-size: 13px; color: #303133; font-weight: 600; }
  .u-role { font-size: 11px; color: #909399; }
}

.main {
  padding: 16px;
  background:
    radial-gradient(circle at 20% 0%, rgba(78, 192, 255, 0.05), transparent 40%),
    radial-gradient(circle at 100% 100%, rgba(184, 77, 255, 0.04), transparent 40%),
    #f4f6fb;
  min-height: calc(100vh - 60px);
}
</style>
