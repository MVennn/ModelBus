import { AppRouteRecord } from '@/types/router'
import { modelbusRoutes } from './modelbus'

/** ModelBus 后台只注册自己的动态路由（已平铺为顶层） */
export const routeModules: AppRouteRecord[] = modelbusRoutes
