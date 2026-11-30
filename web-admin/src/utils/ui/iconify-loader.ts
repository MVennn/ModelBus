import { addCollection } from '@iconify/vue'

// 离线图标集：避免运行时依赖 CDN，内网/无网环境也能渲染所有 ri: 图标
import riIcons from '@iconify-json/ri/icons.json'

addCollection(riIcons)
