import path from 'path'
import { createRequire } from 'module'
import { fileURLToPath } from 'url'
import { defineConfig, loadEnv } from '@rsbuild/core'
import { pluginReact } from '@rsbuild/plugin-react'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const require = createRequire(import.meta.url)
const semiUiDir = path.resolve(
  path.dirname(require.resolve('@douyinfe/semi-ui')),
  '../..',
)

export default defineConfig(({ envMode }) => {
  const env = loadEnv({ mode: envMode, prefixes: ['VITE_'] })
  const clientServerUrl =
    process.env.VITE_REACT_APP_SERVER_URL ||
    env.rawPublicVars.VITE_REACT_APP_SERVER_URL ||
    ''
  const proxyServerUrl =
    clientServerUrl ||
    'http://localhost:3000'
  const isProd = envMode === 'production'
  const devProxy = Object.fromEntries(
    (['/api', '/mj', '/pg', '/v1', '/v1beta', '/suno', '/oauth'] as const).map((key) => [
      key,
      { target: proxyServerUrl, changeOrigin: true },
    ]),
  ) as Record<string, { target: string; changeOrigin: boolean }>

  // Catch-all proxy for REST API transparent proxy requests.
  // Any request with an Authorization header that doesn't match a known API
  // prefix is proxied to the Go backend, where the NoRoute handler handles
  // REST API proxy routing. This allows adding new REST API channels without
  // modifying source code.
  const catchAllProxy = {
    '**': {
      target: proxyServerUrl,
      changeOrigin: true,
      bypass(req: { url?: string; headers: Record<string, string | string[] | undefined> }) {
        const url = req.url || ''
        const knownApiPrefixes = ['/api/', '/mj/', '/pg/', '/v1/', '/v1beta/', '/suno/', '/oauth/']
        // Always proxy known API paths
        if (knownApiPrefixes.some((p) => url.startsWith(p))) {
          return
        }
        // Proxy REST API requests: have Authorization header, path has at least
        // one segment (/{model_name} or /{model_name}/...)
        const auth = req.headers['authorization']
        if (auth && url.split('/').length >= 2) {
          return
        }
        // Otherwise bypass: let dev server handle frontend assets and SPA routes
        return url
      },
    },
  }

  return {
    plugins: [pluginReact()],
    source: {
      entry: {
        index: './src/index.jsx',
      },
      define: {
        'import.meta.env.VITE_REACT_APP_SERVER_URL': JSON.stringify(
          clientServerUrl,
        ),
      },
    },
    resolve: {
      alias: {
        '@': path.resolve(__dirname, './src'),
        '@douyinfe/semi-ui/dist/css/semi.css': path.resolve(
          semiUiDir,
          'dist/css/semi.css',
        ),
      },
    },
    html: {
      template: './index.html',
    },
    server: {
      host: '0.0.0.0',
      strictPort: true,
      proxy: { ...devProxy, ...catchAllProxy },
    },
    output: {
      minify: isProd,
      target: 'web',
      distPath: {
        root: 'dist',
      },
    },
    performance: {
      removeConsole: isProd ? ['log'] : false,
      buildCache: {
        cacheDigest: [process.env.VITE_REACT_APP_VERSION],
      },
    },
    tools: {
      rspack: {
        module: {
          rules: [
            {
              test: /src[\\/].*\.js$/,
              type: 'javascript/auto',
              use: [
                {
                  loader: 'builtin:swc-loader',
                  options: {
                    jsc: {
                      parser: {
                        syntax: 'ecmascript',
                        jsx: true,
                      },
                      transform: {
                        react: {
                          runtime: 'automatic',
                          development: !isProd,
                          refresh: !isProd,
                        },
                      },
                    },
                  },
                },
              ],
            },
          ],
        },
      },
    },
  }
})
