import { createRouter, createWebHashHistory, type RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/stores/user'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/LoginView.vue'),
    meta: { public: true, title: '登录' }
  },
  {
    path: '/sso/callback',
    name: 'SSOCallback',
    component: () => import('@/views/login/SSOCallback.vue'),
    meta: { public: true, title: 'SSO' }
  },
  {
    path: '/',
    component: () => import('@/layouts/BasicLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/DashboardView.vue'),
        meta: { title: '仪表盘', icon: 'Odometer' }
      },
      {
        path: 'assets',
        name: 'Assets',
        component: () => import('@/views/asset/ServerListView.vue'),
        meta: { title: '资产管理', icon: 'Monitor' }
      },
      {
        path: 'servers/:id',
        name: 'ServerDetail',
        component: () => import('@/views/asset/ServerDetailView.vue'),
        meta: { title: '服务器详情', hidden: true }
      },
      {
        path: 'rack3d',
        name: 'Rack3D',
        component: () => import('@/views/rack/RackView.vue'),
        meta: { title: '机柜 3D 视图', icon: 'Discount' }
      },
      {
        path: 'rack-assign',
        name: 'RackAssign',
        component: () => import('@/views/rack/RackAssignView.vue'),
        meta: { title: 'U 位分配', icon: 'Grid' }
      },
      {
        path: 'alerts',
        name: 'Alerts',
        component: () => import('@/views/alert/AlertListView.vue'),
        meta: { title: '告警中心', icon: 'Bell' }
      },
      {
        path: 'alert-rules',
        name: 'AlertRules',
        component: () => import('@/views/alert/AlertRuleView.vue'),
        meta: { title: '告警规则', icon: 'Aim' }
      },
      {
        path: 'notify',
        name: 'Notify',
        component: () => import('@/views/notify/ChannelListView.vue'),
        meta: { title: '通知通道', icon: 'Message' }
      },
      {
        path: 'maint',
        name: 'Maint',
        component: () => import('@/views/maint/MaintView.vue'),
        meta: { title: '维保管理', icon: 'Document' }
      },
      {
        path: 'lifecycle/tickets',
        name: 'LifecycleTickets',
        component: () => import('@/views/lifecycle/LifecycleTicketsView.vue'),
        meta: { title: '生命周期工单', icon: 'Finished', permission: 'lifecycle.read' }
      },
      {
        path: 'system/sso',
        name: 'SystemSSO',
        component: () => import('@/views/system/SSOAdminView.vue'),
        meta: { title: 'SSO 配置', icon: 'Link', permission: 'sso.admin' }
      },
      {
        path: 'system/tenants',
        name: 'SystemTenants',
        component: () => import('@/views/system/TenantListView.vue'),
        meta: { title: '租户管理', icon: 'OfficeBuilding', permission: 'tenant.admin' }
      },
      {
        path: 'system/users',
        name: 'SystemUsers',
        component: () => import('@/views/system/UserListView.vue'),
        meta: { title: '用户管理', icon: 'User', roles: ['super_admin'] }
      },
      {
        path: 'system/audit',
        name: 'SystemAudit',
        component: () => import('@/views/system/AuditView.vue'),
        meta: { title: '操作审计', icon: 'Tickets', roles: ['super_admin', 'auditor'] }
      },
      {
        path: 'system/settings',
        name: 'SystemSettings',
        component: () => import('@/views/system/SystemSettingView.vue'),
        meta: { title: '系统设置', icon: 'Setting', roles: ['super_admin', 'ops_admin'] }
      },
      {
        path: 'reports',
        name: 'Reports',
        component: () => import('@/views/report/ReportView.vue'),
        meta: { title: '报表中心', icon: 'TrendCharts', permission: 'report.read' }
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/ProfileView.vue'),
        meta: { title: '个人设置', icon: 'UserFilled', hidden: true }
      }
    ]
  },
  {
    path: '/screen',
    name: 'Screen',
    component: () => import('@/views/screen/ScreenView.vue'),
    meta: { title: '监控大屏' }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/dashboard'
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach(async (to) => {
  const store = useUserStore()
  if (to.meta.public) {
    return true
  }
  if (!store.isLoggedIn) {
    return { name: 'Login', query: { redirect: to.fullPath } }
  }
  if (!store.info) {
    try {
      await store.fetchMe()
    } catch {
      return { name: 'Login' }
    }
  }
  const roles = (to.meta.roles as string[]) || []
  if (roles.length && !roles.includes(store.info?.role || '')) {
    return { name: 'Dashboard' }
  }
  const perm = to.meta.permission as string | undefined
  if (perm) {
    const r = store.info?.role || ''
    const perms = store.info?.permissions || []
    if (r !== 'super_admin' && !perms.includes(perm)) {
      return { name: 'Dashboard' }
    }
  }
  return true
})

export default router
