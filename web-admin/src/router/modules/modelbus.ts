import { AppRouteRecord } from '@/types/router'

/** ModelBus 管理后台菜单：13 个功能项平铺为顶层路由，无折叠分类 */
export const modelbusRoutes: AppRouteRecord[] = [
  {
    path: '/modelbus/overview',
    name: 'ModelBusOverview',
    component: '/modelbus/overview',
    meta: { title: 'menus.modelbus.overview', icon: 'ri:dashboard-line', keepAlive: false, fixedTab: true, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/models',
    name: 'ModelBusModels',
    component: '/modelbus/models',
    meta: { title: 'menus.modelbus.models', icon: 'ri:cpu-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/routes',
    name: 'ModelBusRoutes',
    component: '/modelbus/routes',
    meta: { title: 'menus.modelbus.routes', icon: 'ri:node-tree', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/explain',
    name: 'ModelBusExplain',
    component: '/modelbus/explain',
    meta: { title: 'menus.modelbus.explain', icon: 'ri:search-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/capabilities',
    name: 'ModelBusCapabilities',
    component: '/modelbus/capabilities',
    meta: { title: 'menus.modelbus.capabilities', icon: 'ri:list-check', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/upstream-caps',
    name: 'ModelBusUpstreamCaps',
    component: '/modelbus/upstream-caps',
    meta: { title: 'menus.modelbus.upstreamCaps', icon: 'ri:exchange-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/pricing',
    name: 'ModelBusPricing',
    component: '/modelbus/pricing',
    meta: { title: 'menus.modelbus.pricing', icon: 'ri:money-cny-circle-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/protocols',
    name: 'ModelBusProtocols',
    component: '/modelbus/protocols',
    meta: { title: 'menus.modelbus.protocols', icon: 'ri:code-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/channels',
    name: 'ModelBusChannels',
    component: '/modelbus/channels',
    meta: { title: 'menus.modelbus.channels', icon: 'ri:server-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/metrics',
    name: 'ModelBusMetrics',
    component: '/modelbus/metrics',
    meta: { title: 'menus.modelbus.metrics', icon: 'ri:bar-chart-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/config',
    name: 'ModelBusConfig',
    component: '/modelbus/config',
    meta: { title: 'menus.modelbus.config', icon: 'ri:settings-4-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/logs',
    name: 'ModelBusLogs',
    component: '/modelbus/logs',
    meta: { title: 'menus.modelbus.logs', icon: 'ri:file-list-3-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  },
  {
    path: '/modelbus/about',
    name: 'ModelBusAbout',
    component: '/modelbus/about',
    meta: { title: 'menus.modelbus.about', icon: 'ri:information-line', keepAlive: false, roles: ['R_SUPER', 'R_ADMIN', 'R_USER'] }
  }
]
