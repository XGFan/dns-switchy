// 产物是「单文件自包含 ES module」panel.js（面板契约 v1）：
// 库模式 + 关闭 code split + CSS 以 ?inline 形式 import 成字符串塞进 Shadow DOM，
// 所以 Vite 不会另外吐 .css 文件，浏览器也不会去请求任何第二个资源。
import { readFileSync } from 'node:fs'
import path from 'node:path'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'
import preact from '@preact/preset-vite'

// 设了 PORTAL_API_TARGET 就把 /api 代理到那个真实后端，方便对着跑起来的 dns-switchy 调试。
const apiTarget = process.env.PORTAL_API_TARGET
// 真后端配了 api_key 时，用 PORTAL_API_KEY 让代理替开发者补上 X-Api-Key，否则 /api/* 一律 401。
const apiKey = process.env.PORTAL_API_KEY

const TOKENS_LINK = '<link rel="stylesheet" href="/src/tokens.css" />'

/**
 * lib 模式不会处理 HTML，而默认 copyPublicDir 会把 public/index.html 原样拷贝过去，
 * 导致构建产物指向不存在的 /src/tokens.css。这里关闭 copyPublicDir，改为在构建期
 * 把 public/index.html 里的 tokens 链接替换成内联 <style> 后写入 web/dist/index.html：
 * 既让开发模式直读同一份 src/tokens.css，也让产物保持仅 index.html + panel.js 两文件。
 */
function emitStandaloneHost(): Plugin {
  return {
    name: 'dns-emit-standalone-host',
    apply: 'build',
    generateBundle() {
      const root = import.meta.dirname
      const tokensCss = readFileSync(path.resolve(root, 'src/tokens.css'), 'utf8')
      const template = readFileSync(path.resolve(root, 'public/index.html'), 'utf8')
      if (!template.includes(TOKENS_LINK)) {
        throw new Error(`public/index.html 缺少预期的 tokens 链接：${TOKENS_LINK}`)
      }
      const html = template.replace(TOKENS_LINK, () => `<style>\n${tokensCss}\n    </style>`)
      this.emitFile({ type: 'asset', fileName: 'index.html', source: html })
    },
  }
}

export default defineConfig({
  plugins: [preact(), emitStandaloneHost()],
  // 产物直接落进 web/dist，由 server.go 的 //go:embed all:web/dist 打进单二进制。
  // standalone 宿主页由 emitStandaloneHost 内联 tokens.css 后产出，不再原样拷贝 public/。
  build: {
    outDir: '../dist',
    emptyOutDir: true,
    copyPublicDir: false,
    // esnext：允许顶层 await 等，且不为老浏览器降级——面板只服务内网现代浏览器。
    target: 'esnext',
    lib: {
      // 入口叫 main.tsx 而不是 panel.tsx：macOS 文件系统不区分大小写，
      // 后者会和同目录的 Panel.tsx 撞成同一个文件。产物名仍是 panel.js。
      entry: 'src/main.tsx',
      formats: ['es'],
      fileName: () => 'panel.js',
    },
    rolldownOptions: {
      output: {
        // 契约要求「无额外 chunk」：关闭代码分割，内联所有动态导入，且不切 vendor。
        codeSplitting: false,
      },
    },
  },
  server: {
    proxy: apiTarget
      ? { '/api': { target: apiTarget, headers: apiKey ? { 'X-Api-Key': apiKey } : undefined } }
      : undefined,
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts'],
  },
})
