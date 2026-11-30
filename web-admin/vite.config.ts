import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import fs from 'fs'
import { fileURLToPath } from 'url'
import vueDevTools from 'vite-plugin-vue-devtools'
import viteCompression from 'vite-plugin-compression'
import Components from 'unplugin-vue-components/vite'
import AutoImport from 'unplugin-auto-import/vite'
import ElementPlus from 'unplugin-element-plus/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import tailwindcss from '@tailwindcss/vite'
// import { visualizer } from 'rollup-plugin-visualizer'

export default ({ mode }: { mode: string }) => {
  const root = process.cwd()
  const env = loadEnv(mode, root)
  const { VITE_VERSION, VITE_PORT, VITE_BASE_URL, VITE_API_URL, VITE_API_PROXY_URL } = env

  console.log(`🚀 API_URL = ${VITE_API_URL}`)
  console.log(`🚀 VERSION = ${VITE_VERSION}`)

  return defineConfig({
    define: {
      __APP_VERSION__: JSON.stringify(VITE_VERSION)
    },
    base: VITE_BASE_URL,
    server: {
      port: Number(VITE_PORT),
      proxy: {
        '/api': {
          target: VITE_API_PROXY_URL,
          changeOrigin: true
        },
        '/zgate': {
          target: VITE_API_PROXY_URL || 'http://127.0.0.1:7871',
          changeOrigin: true,
          rewrite: (p: string) => p.replace(/^\/zgate/, '')
        }
      },
      host: true
    },
    preview: {
      port: 4188,
      host: '127.0.0.1',
      proxy: {
        '/zgate': {
          target: VITE_API_PROXY_URL || 'http://127.0.0.1:7871',
          changeOrigin: true,
          rewrite: (p: string) => p.replace(/^\/zgate/, '')
        }
      }
    },
    // 路径别名
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@views': resolvePath('src/views'),
        '@imgs': resolvePath('src/assets/images'),
        '@icons': resolvePath('src/assets/icons'),
        '@utils': resolvePath('src/utils'),
        '@stores': resolvePath('src/store'),
        '@styles': resolvePath('src/assets/styles')
      }
    },
    build: {
      target: 'es2015',
      outDir: 'dist',
      chunkSizeWarningLimit: 2000,
      minify: 'terser',
      terserOptions: {
        compress: {
          // 生产环境去除 console
          drop_console: true,
          // 生产环境去除 debugger
          drop_debugger: true
        }
      },
      dynamicImportVarsOptions: {
        warnOnError: true,
        exclude: [],
        include: ['src/views/**/*.vue']
      }
    },
    plugins: [
      modelbusDataPlugin(),
      vue(),
      tailwindcss(),
      // 自动按需导入 API
      AutoImport({
        imports: ['vue', 'vue-router', 'pinia', '@vueuse/core'],
        dts: 'src/types/import/auto-imports.d.ts',
        resolvers: [ElementPlusResolver()],
        eslintrc: {
          enabled: true,
          filepath: './.auto-import.json',
          globalsPropValue: true
        }
      }),
      // 自动按需导入组件
      Components({
        dts: 'src/types/import/components.d.ts',
        resolvers: [ElementPlusResolver()]
      }),
      // 按需定制主题配置
      ElementPlus({
        useSource: true
      }),
      // 压缩
      viteCompression({
        verbose: false, // 是否在控制台输出压缩结果
        disable: false, // 是否禁用
        algorithm: 'gzip', // 压缩算法
        ext: '.gz', // 压缩后的文件名后缀
        threshold: 10240, // 只有大小大于该值的资源会被处理 10240B = 10KB
        deleteOriginFile: false // 压缩后是否删除原文件
      }),
      vueDevTools()
      // 打包分析
      // visualizer({
      //   open: true,
      //   gzipSize: true,
      //   brotliSize: true,
      //   filename: 'dist/stats.html' // 分析图生成的文件名及路径
      // }),
    ],
    // 依赖预构建：避免运行时重复请求与转换，提升首次加载速度
    optimizeDeps: {
      include: [
        'echarts/core',
        'echarts/charts',
        'echarts/components',
        'echarts/renderers',
        'xlsx',
        'xgplayer',
        'crypto-js',
        'file-saver',
        'vue-img-cutter',
        'element-plus/es',
        'element-plus/es/components/*/style/css',
        'element-plus/es/components/*/style/index'
      ]
    },
    css: {
      preprocessorOptions: {
        // sass variable and mixin
        scss: {
          additionalData: `
            @use "@styles/core/el-light.scss" as *; 
            @use "@styles/core/mixin.scss" as *;
          `
        }
      },
      postcss: {
        plugins: [
          {
            postcssPlugin: 'internal:charset-removal',
            AtRule: {
              charset: (atRule) => {
                if (atRule.name === 'charset') {
                  atRule.remove()
                }
              }
            }
          }
        ]
      }
    }
  })
}

// ---- ModelBus 本地数据只读通道（/data/*）----
function modelbusDataPlugin() {
  const MB = path.resolve(__dirname, '..')
  const allow: Record<string, string> = {
    caps: 'catalog/model_caps.json',
    'upstream-caps': 'catalog/upstream_caps.json',
    'pricing-wb': 'providers/workbuddy/cache/wb_pricing.json',
    'pricing-qd': 'providers/qoder/cache/qd_prices.json',
    protocols: 'providers/opencode-go/cache/go_protocols.json',
    pools: 'providers/qwen/pools.json'
  }
  const SENSITIVE = /(token|apikey|api_key|secret|password|session|adminToken|keyEnv|credential|authorization)/i
  function sanitize(val: any): any {
    if (Array.isArray(val)) return val.map(sanitize)
    if (val && typeof val === 'object') {
      const out: any = {}
      for (const k of Object.keys(val)) {
        out[k] = SENSITIVE.test(k) ? (val[k] ? '<SET>' : '<EMPTY>') : sanitize(val[k])
      }
      return out
    }
    return val
  }
  function send(res: any, code: number, body: string) {
    res.statusCode = code
    res.setHeader('Content-Type', 'application/json; charset=utf-8')
    res.setHeader('Cache-Control', 'no-store')
    res.end(body)
  }
  const handler = (req: any, res: any, next: any) => {
    const key = (req.url || '').replace(/^\//, '').split('?')[0]
    try {
      if (key === 'config') {
        const raw = JSON.parse(fs.readFileSync(path.join(MB, 'gateways/zgate/zgate.json'), 'utf8'))
        return send(res, 200, JSON.stringify(sanitize(raw)))
      }
      if (key === 'logs') {
        const dirs = ['gateways/zgate', 'providers/opencode-zen', 'gateways/upstream/qoder', 'gateways/upstream/qoder/logs', '.work']
        const list: any[] = []
        for (const d of dirs) {
          const full = path.join(MB, d)
          if (!fs.existsSync(full)) continue
          for (const f of fs.readdirSync(full)) {
            if (!/\.log$/i.test(f)) continue
            const st = fs.statSync(path.join(full, f))
            list.push({ path: d + '/' + f, size: st.size, mtime: st.mtime.toISOString() })
          }
        }
        return send(res, 200, JSON.stringify({ logs: list }))
      }
      if (key.startsWith('log:')) {
        const rel = decodeURIComponent(key.slice(4))
        if (!/\.log$/i.test(rel) || rel.includes('..')) return send(res, 400, '{"error":"bad path"}')
        const full = path.join(MB, rel)
        if (!fs.existsSync(full)) return send(res, 404, '{"error":"not found"}')
        const lines = fs.readFileSync(full, 'utf8').split(/\r?\n/).slice(-200)
        return send(res, 200, JSON.stringify({ path: rel, lines }))
      }
      const rel = allow[key]
      if (!rel) return send(res, 404, '{"error":"unknown data key"}')
      return send(res, 200, fs.readFileSync(path.join(MB, rel), 'utf8'))
    } catch (e: any) {
      return send(res, 500, JSON.stringify({ error: e.message }))
    }
  }
  return {
    name: 'modelbus-data-plugin',
    configureServer(server: any) { server.middlewares.use('/data', handler) },
    configurePreviewServer(server: any) { server.middlewares.use('/data', handler) }
  }
}

function resolvePath(paths: string) {
  return path.resolve(__dirname, paths)
}
