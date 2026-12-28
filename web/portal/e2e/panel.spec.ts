import { expect, test } from '@playwright/test'
import type { ChildProcess } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { API_KEY, startServer } from './server'

let proc: ChildProcess
let configPath: string

test.beforeAll(async () => {
  ;({ proc, configPath } = await startServer())
})

test.afterAll(() => {
  proc?.kill()
})

test('standalone 宿主页挂载 dns-panel，401 后走 key 输入，然后能查能改', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('dns-panel')).toBeAttached()
  await expect(page.locator('.section-lookup')).toBeVisible()

  // ── 未填 key：任何 API 调用都会 401，面板顶部转出 key 输入界面 ──
  await page.getByLabel('域名').fill('e2e.example')
  await page.getByRole('button', { name: '查询' }).click()
  await expect(page.getByText('需要 API key')).toBeVisible()

  await page.getByPlaceholder('config.yaml 里的 api_key').fill(API_KEY)
  await page.getByRole('button', { name: '保存并重试' }).click()
  // 填完 key 配置自动补拉，解析器区块随即有内容
  await page.waitForSelector('.r-item')

  // key 按契约存在 localStorage['dns.apiKey']
  expect(await page.evaluate(() => localStorage.getItem('dns.apiKey'))).toBe(API_KEY)

  // ── lookup：mock resolver 的固定答案 ──
  await page.getByLabel('域名').fill('e2e.example')
  await page.getByRole('button', { name: '查询' }).click()
  await expect(page.locator('table.answers')).toContainText('9.9.9.9')
  await expect(page.locator('table.answers')).toContainText('e2e.example.')

  // ── 单页：只读概览 + resolver 列表都在同一屏，不用切 tab ──
  await expect(page.locator('.ro-grid')).toContainText('127.0.0.1:15399')
  await expect(page.locator('.r-item')).toHaveCount(3)
  await expect(page.locator('.r-item').first()).toContainText('fake')

  // ── 改一个字段并保存，服务端应真的落盘 + 热替换 ──
  await page.locator('.r-item').first().click()
  const nameInput = page.locator('.detail input[type=text]').first()
  await nameInput.fill('fake-renamed')
  await expect(page.getByText('未保存', { exact: true })).toBeVisible()

  await page
    .locator('.section-resolvers .section-actions')
    .getByRole('button', { name: '校验' })
    .click()
  await expect(page.getByText('校验通过。')).toBeVisible()

  await page
    .locator('.section-resolvers .section-actions')
    .getByRole('button', { name: '保存' })
    .click()
  await expect(page.getByText('已保存，配置已重新加载并热更新生效。')).toBeVisible()

  // 刷新后新名字仍在（说明写盘了，不只是前端状态）
  await page.reload()
  await expect(page.locator('.r-item').first()).toContainText('fake-renamed')
})

// 单页结构：区块顺序固定为 服务概览 → 查询 → 解析器，
// 「结果」区块查询前不存在、查询后就地出现，再查一次原地更新。
test('结果区块查询前不渲染，查询后出现', async ({ page }) => {
  await page.goto('/')
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.reload()
  await page.waitForSelector('.r-item')

  await expect(page.locator('.section-result')).toHaveCount(0)
  expect(await page.locator('.section-title').allTextContents()).toEqual([
    '服务概览',
    '查询',
    '解析器',
  ])

  await page.getByLabel('域名').fill('e2e.example')
  await page.getByRole('button', { name: '查询' }).click()
  await expect(page.locator('.section-result')).toBeVisible()
  await expect(page.locator('.section-result table.answers')).toContainText('9.9.9.9')
  // 结果夹在查询与解析器之间
  expect(await page.locator('.section-title').allTextContents()).toEqual([
    '服务概览',
    '查询',
    '结果',
    '解析器',
  ])

  // 再查一次：结果就地更新，不会又长出第二块（mock 之外的域名要走真上游，
  // E2E 不依赖外网，所以这里只复查同一个域名）
  await page.getByRole('button', { name: '查询' }).click()
  await expect(page.locator('.section-result')).toHaveCount(1)
  await expect(page.locator('.section-result table.answers')).toContainText('9.9.9.9')

  // 清除：结果区块回到不渲染，域名输入保留（清的是结果，不是这次查询的输入）
  await page.locator('.section-result').getByRole('button', { name: '清除' }).click()
  await expect(page.locator('.section-result')).toHaveCount(0)
  expect(await page.locator('.section-title').allTextContents()).toEqual([
    '服务概览',
    '查询',
    '解析器',
  ])
  await expect(page.getByLabel('域名')).toHaveValue('e2e.example')
})

test('dns-card 渲染摘要与快捷查询', async ({ page }) => {
  await page.goto('/')
  // 先把 key 放进去，card 一挂载就要拉 /api/config
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.evaluate(() => {
    const el = document.createElement('dns-card')
    el.setAttribute('api-base', '/api')
    document.body.appendChild(el)
  })

  const card = page.locator('dns-card')
  await expect(card.locator('.card-stats')).toContainText('127.0.0.1:15399')
  // resolvers 数量（上一个用例可能改过名字，但数量恒为 3）
  await expect(card.locator('.card-stats')).toContainText('3')

  await card.getByPlaceholder('example.com').fill('e2e.example')
  await card.getByRole('button', { name: '查询' }).click()
  // card 上是精简形态：只出一行值，不出表格
  await expect(card.locator('.card-answer')).toHaveText('9.9.9.9')
  await expect(card.locator('table.answers')).toHaveCount(0)
})

// 全局缓存的按钮在服务概览区块头；preloader 的按钮在各自详情里，按运行中的名字清那一个。
test('清空全局缓存与单个 preloader 的缓存', async ({ page }) => {
  await page.goto('/')
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.reload()
  await page.waitForSelector('.r-item')

  const bodies: string[] = []
  page.on('request', (r) => {
    if (r.url().endsWith('/api/cache/clear')) bodies.push(r.postData() || '')
  })
  const overview = page.locator('.section').filter({
    has: page.locator('.section-title', { hasText: '服务概览' }),
  })
  const detailClear = page.locator('.detail').getByRole('button', { name: '清空缓存' })

  await overview.getByRole('button', { name: '清空全局缓存' }).click()
  await expect(overview.getByText('全局缓存已清空。')).toBeVisible()
  await expect(overview.getByRole('button')).toHaveCount(1)

  // 非 preloader 的详情里没有这个按钮
  await page.locator('.r-item', { hasText: 'public' }).click()
  await expect(detailClear).toHaveCount(0)

  await page.locator('.r-item', { hasText: 'warm' }).click()
  await detailClear.click()
  await expect(page.locator('.detail').getByText('preloader warm 的缓存已清空。')).toBeVisible()

  // 草稿里改名不影响：清的仍是运行中的 warm
  await page.locator('.detail input[type=text]').first().fill('warm-draft')
  await detailClear.click()

  // 新建、还没保存的 preloader：按钮在但不可用
  await page.getByRole('button', { name: '+ 添加 ▾' }).click()
  await page.locator('.add-menu').getByRole('button', { name: 'preloader' }).click()
  await expect(detailClear).toBeDisabled()
  await expect(page.locator('.detail').getByText('有名字且已保存的 preloader 才能清空缓存。')).toBeVisible()

  await expect
    .poll(() => bodies)
    .toEqual([
      '{"target":"global"}',
      '{"target":"preloader","name":"warm"}',
      '{"target":"preloader","name":"warm"}',
    ])
})

test('api-base 属性生效：指错前缀时请求打到那个前缀', async ({ page }) => {
  const seen: string[] = []
  page.on('request', (r) => {
    if (r.url().includes('/wrong-prefix/')) seen.push(r.url())
  })
  await page.goto('/')
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.evaluate(() => {
    const el = document.createElement('dns-card')
    el.setAttribute('api-base', '/wrong-prefix')
    document.body.appendChild(el)
  })
  await expect.poll(() => seen.length).toBeGreaterThan(0)
  expect(seen[0]).toContain('/wrong-prefix/config')
})

// M2 回归：元素被搬到别的父节点会先 disconnect 再 connect。早先版本在 disconnect 里
// 把 root 置空、再次 connect 时对同一元素二次 attachShadow，抛 NotSupportedError，
// 面板从此永久空白。
test('元素被搬动后仍然工作（shadow root 复用，不二次 attachShadow）', async ({ page }) => {
  const errors: string[] = []
  page.on('pageerror', (e) => errors.push(String(e)))

  await page.goto('/')
  await expect(page.locator('.section-lookup')).toBeVisible()

  await page.evaluate(() => {
    const el = document.querySelector('dns-panel')!
    const box = document.createElement('div')
    document.body.appendChild(box)
    box.appendChild(el) // disconnect + reconnect
  })

  await expect(page.locator('.section-lookup')).toBeVisible()
  await expect(page.getByLabel('域名')).toBeVisible()
  expect(errors).toEqual([])
})

// M1 回归：保存时撞 401，key 输入界面必须内联出现，**不能**把 Config 卸掉——
// 那样用户刚编辑的一堆内容会当场蒸发。
test('保存撞 401 时未保存的编辑不丢', async ({ page }) => {
  await page.goto('/')
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.reload()

  await page.waitForSelector('.r-item')
  await page.locator('.r-item').first().click()

  const nameInput = page.locator('.detail input[type=text]').first()
  await nameInput.fill('draft-must-survive')
  await expect(page.getByText('未保存', { exact: true })).toBeVisible()

  // 只让这一次保存返回 401
  await page.route('**/api/config', async (route) => {
    if (route.request().method() === 'POST') {
      await route.fulfill({ status: 401, contentType: 'application/json', body: '{"error":"unauthorized"}' })
    } else {
      await route.continue()
    }
  })
  await page
    .locator('.section-resolvers .section-actions')
    .getByRole('button', { name: '保存' })
    .click()

  await expect(page.getByText('需要 API key')).toBeVisible()
  // 草稿还在：输入框的值、以及左侧列表里的名字
  await expect(nameInput).toHaveValue('draft-must-survive')
  await expect(page.locator('.r-item').first()).toContainText('draft-must-survive')
  await expect(page.getByText('未保存', { exact: true })).toBeVisible()
})

// B1 回归：版本冲突后 Save 必须锁死。早先版本会采纳服务端返回的新版本号，
// 用户再点一次 Save 就 200，把别处那次写静默覆盖——乐观锁只挡一次。
test('版本冲突后 Save 被锁死，不能二次覆盖', async ({ page }) => {
  await page.goto('/')
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.reload()

  await page.waitForSelector('.r-item')
  await page.locator('.r-item').first().click()
  await page.locator('.detail input[type=text]').first().fill('loser-edit')
  await expect(page.getByText('未保存', { exact: true })).toBeVisible()

  // 带外改盘：等价于另一个客户端先存了一版
  const before = readFileSync(configPath, 'utf8')
  writeFileSync(configPath, before.replace('9.9.9.9', '8.8.8.8'))

  const save = page
    .locator('.section-resolvers .section-actions')
    .getByRole('button', { name: '保存' })
  await save.click()
  await expect(page.getByText('配置已在别处变更')).toBeVisible()

  // 核心断言：保存必须锁死。保存入口现在只有区块头这一个（详情卡里那份重复的
  // 校验/保存已按视觉语言 §1 撤掉），所以顺带断言全页就这一个保存按钮。
  await expect(save).toBeDisabled()
  await expect(page.getByRole('button', { name: '保存', exact: true })).toHaveCount(1)

  // 磁盘上仍是带外那一版，没有被前端覆盖
  expect(readFileSync(configPath, 'utf8')).toContain('8.8.8.8')
  expect(readFileSync(configPath, 'utf8')).not.toContain('loser-edit')

  // 唯一出路：重新加载，草稿丢弃、冲突消失
  await page.getByRole('button', { name: '重新加载（丢弃本地改动）' }).click()
  await expect(page.getByText('配置已在别处变更')).toHaveCount(0)
  await expect(page.locator('.r-item').first()).not.toContainText('loser-edit')
})

/** 从 src/tokens.css 读取亮色变量对应的 rgb(...) 值，避免测试里写死色号。 */
function tokenRgb(varName: string): string {
  const css = readFileSync(path.resolve(import.meta.dirname, '../src/tokens.css'), 'utf8')
  const m = css.match(new RegExp(`${varName}:\\s*#([0-9a-fA-F]{6})`))
  if (!m) throw new Error(`token not found in tokens.css: ${varName}`)
  const hex = m[1]
  const r = parseInt(hex.slice(0, 2), 16)
  const g = parseInt(hex.slice(2, 4), 16)
  const b = parseInt(hex.slice(4, 6), 16)
  return `rgb(${r}, ${g}, ${b})`
}

// joy 视觉基线：同一行控件（输入框/下拉/按钮）高度严格相等且为 30px（±0.5），
// 裸 Pico 主按钮与 standalone 页面底色与 tokens.css 一致。
test('joy 视觉基线：同一行控件等高 30px 且主题色来自 tokens.css', async ({ page }) => {
  await page.goto('/')
  await page.evaluate((k) => localStorage.setItem('dns.apiKey', k), API_KEY)
  await page.reload()
  await page.waitForSelector('.section-lookup')

  // standalone 页面底色应为 --joy-bg-subtle
  const bodyBg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor)
  expect(bodyBg).toBe(tokenRgb('--joy-bg-subtle'))

  // 页头与面板内容列对齐：standalone 页 h1 左边 x 等于面板第一个区块头的左边 x（±1px）
  const h1Box = await page.locator('header h1').boundingBox()
  const firstSectionHeadBox = await page.locator('dns-panel .section-head').first().boundingBox()
  expect(h1Box).not.toBeNull()
  expect(firstSectionHeadBox).not.toBeNull()
  expect(Math.abs(h1Box!.x - firstSectionHeadBox!.x)).toBeLessThanOrEqual(1)

  // 面板查询行：域名输入框、类型下拉、查询按钮高度相等且均为 30（±0.5）
  const panelForm = page.locator('dns-panel .section-lookup .lookup-form')
  const panelInput = panelForm.locator('input[type="text"]')
  const panelSelect = panelForm.locator('select')
  const panelBtn = panelForm.locator('button[type="submit"]')

  const panelHeights = await Promise.all(
    [panelInput, panelSelect, panelBtn].map(async (loc) => {
      const box = await loc.boundingBox()
      expect(box).not.toBeNull()
      return box!.height
    })
  )
  for (const h of panelHeights) {
    expect(Math.abs(h - 30)).toBeLessThanOrEqual(0.5)
  }
  expect(Math.abs(panelHeights[0] - panelHeights[1])).toBeLessThanOrEqual(0.5)
  expect(Math.abs(panelHeights[1] - panelHeights[2])).toBeLessThanOrEqual(0.5)

  // 裸主按钮（无 class）的计算背景色应为 --joy-accent，防止 Pico 主题块特异性击穿
  const btnBg = await panelBtn.evaluate((el) => getComputedStyle(el).backgroundColor)
  expect(btnBg).toBe(tokenRgb('--joy-accent'))

  // 卡片快捷查询行：同样三控件等高 30（±0.5），且输入框与下拉具备 aria-label
  await page.evaluate(() => {
    const el = document.createElement('dns-card')
    el.setAttribute('api-base', '/api')
    document.body.appendChild(el)
  })
  const cardForm = page.locator('dns-card .lookup-form.compact')
  const cardInput = cardForm.locator('input[type="text"]')
  const cardSelect = cardForm.locator('select')
  const cardBtn = cardForm.locator('button[type="submit"]')
  await expect(cardInput).toBeVisible()
  await expect(cardInput).toHaveAttribute('aria-label', '域名')
  await expect(cardSelect).toHaveAttribute('aria-label', '类型')

  const cardHeights = await Promise.all(
    [cardInput, cardSelect, cardBtn].map(async (loc) => {
      const box = await loc.boundingBox()
      expect(box).not.toBeNull()
      return box!.height
    })
  )
  for (const h of cardHeights) {
    expect(Math.abs(h - 30)).toBeLessThanOrEqual(0.5)
  }
  expect(Math.abs(cardHeights[0] - cardHeights[1])).toBeLessThanOrEqual(0.5)
  expect(Math.abs(cardHeights[1] - cardHeights[2])).toBeLessThanOrEqual(0.5)
})

// joy 页面宽度（宽页 --joy-page-max: 1280px）：1920 宽下 standalone 页头与面板 .panel
// 是同一个标准页容器——内容左边 x 相同，内容宽 1280 - 2 × 24 = 1232px。
test('页面宽度：1920 宽下页头与面板内容左对齐，内容宽 1232', async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1000 })
  await page.goto('/')
  await expect(page.locator('.section-lookup')).toBeVisible()

  /** 元素内容区（去掉左右 padding）的左边 x 与宽度；locator 会穿透 shadow root。 */
  const contentBox = (selector: string) =>
    page.locator(selector).evaluate((el) => {
      const r = el.getBoundingClientRect()
      const s = getComputedStyle(el)
      const pl = parseFloat(s.paddingLeft)
      const pr = parseFloat(s.paddingRight)
      return { left: r.left + pl, width: r.width - pl - pr }
    })

  const header = await contentBox('body > header')
  expect(header.width).toBe(1232)
  expect(await contentBox('dns-panel .panel')).toEqual(header)
})

test('无障碍表单原语：KeyPrompt 与 ResolverForm 的 label/fieldset/aria-label 与重复 key 报错', async ({
  page,
}) => {
  await page.goto('/')
  await expect(page.locator('.section-lookup')).toBeVisible()

  // ── KeyPrompt：label for/id 关联，点击 label 可聚焦密码框 ──
  await page.getByLabel('域名').fill('e2e.example')
  await page.getByRole('button', { name: '查询' }).click()
  const keyInput = page.getByLabel('API key', { exact: true })
  await expect(keyInput).toBeVisible()
  await page.locator('.key-prompt label', { hasText: 'API key' }).click()
  await expect(keyInput).toBeFocused()
  await keyInput.fill(API_KEY)
  await page.getByRole('button', { name: '保存并重试' }).click()
  await page.waitForSelector('.r-item')

  const detail = page.locator('.detail')

  // ── mock resolver：name / answer 静态标签，rule / queryType 使用 fieldset/legend，行按钮与拖拽手柄 ──
  await page.locator('.r-item').first().click()
  await expect(detail.getByLabel(/^name\b/)).toBeVisible()
  await expect(detail.getByLabel(/^answer\b/)).toBeVisible()
  // 点击 label 聚焦对应控件
  await detail.locator('label', { hasText: /^answer\b/ }).click()
  await expect(detail.getByLabel(/^answer\b/)).toBeFocused()

  const ruleGroup = detail.getByRole('group', { name: /^rule\b/ })
  await expect(ruleGroup).toBeVisible()
  await expect(detail.getByRole('group', { name: /^queryType\b/ })).toBeVisible()
  // fieldset 无边框回归
  expect(
    await ruleGroup.evaluate((el) => getComputedStyle(el).borderTopWidth)
  ).toBe('0px')

  // 动态 rule 输入与按钮 accessible name + 拖拽手柄 aria-hidden
  await expect(detail.getByLabel('rule 1', { exact: true })).toHaveValue('e2e.example')
  await expect(detail.locator('.lr-handle').first()).toHaveAttribute('aria-hidden', 'true')
  await expect(detail.getByRole('button', { name: '上移规则 1' })).toBeDisabled()
  await expect(detail.getByRole('button', { name: '下移规则 1' })).toBeDisabled()
  await expect(detail.getByRole('button', { name: '删除规则 1' })).toBeVisible()

  await detail.getByRole('button', { name: '+ 添加规则' }).click()
  await detail.getByLabel('rule 2', { exact: true }).fill('second.example')
  await expect(detail.getByRole('button', { name: '上移规则 2' })).toBeEnabled()
  await expect(detail.getByRole('button', { name: '下移规则 1' })).toBeEnabled()

  // ── forward resolver：ttl / url / Advanced 里的 config.timeout / config.serverIP / nftset ──
  await page.locator('.r-item', { hasText: 'public' }).click()
  await expect(detail.getByLabel(/^ttl\b/)).toBeVisible()
  await expect(detail.getByLabel(/^url\b/)).toHaveValue('223.5.5.5')
  await detail.locator('details.adv > summary').click()
  await expect(detail.getByLabel('config.timeout', { exact: true })).toBeVisible()
  await expect(detail.getByLabel(/^nftset\b/)).toBeVisible()
  await expect(detail.getByLabel('nftset_ttl', { exact: true })).toBeVisible()
  await expect(detail.getByRole('group', { name: /^config\.serverIP\b/ })).toBeVisible()
  await detail.getByRole('button', { name: '+ serverIP' }).click()
  await detail.getByLabel('config.serverIP 1', { exact: true }).fill('8.8.8.8')
  await expect(detail.getByRole('button', { name: '移除 serverIP 1' })).toBeVisible()

  // ── forward-group：多个 upstream 块生成唯一 id，嵌套 fieldset/legend ──
  await page.getByRole('button', { name: '+ 添加 ▾' }).click()
  await page.locator('.add-menu').getByRole('button', { name: 'forward-group' }).click()
  await expect(detail.getByRole('group', { name: /^upstreams\b/ })).toBeVisible()
  await detail.getByRole('button', { name: '+ 添加 upstream' }).click()

  const upstreamUrls = detail.getByLabel('url', { exact: true })
  await expect(upstreamUrls).toHaveCount(2)
  const id0 = await upstreamUrls.nth(0).getAttribute('id')
  const id1 = await upstreamUrls.nth(1).getAttribute('id')
  expect(id0).toBeTruthy()
  expect(id1).toBeTruthy()
  expect(id0).not.toBe(id1)

  await expect(detail.getByRole('button', { name: '移除 upstream 1' })).toBeVisible()
  await expect(detail.getByRole('button', { name: '移除 upstream 2' })).toBeVisible()
  await detail.locator('.upstream-block').first().getByRole('button', { name: '+ serverIP' }).click()
  await expect(detail.getByLabel('upstream 1 config.serverIP 1', { exact: true })).toBeVisible()
  await expect(detail.getByRole('button', { name: '移除 upstream 1 serverIP 1' })).toBeVisible()

  // ── file resolver：select / textarea 标签关联 + extraConfig 重复 key 错误链接 ──
  await page.getByRole('button', { name: '+ 添加 ▾' }).click()
  await page.locator('.add-menu').getByRole('button', { name: 'file' }).click()
  await expect(detail.getByLabel('fileType', { exact: true })).toBeVisible()
  await expect(detail.getByLabel('refreshInterval', { exact: true })).toBeVisible()
  await expect(detail.getByLabel(/^location\b/)).toBeVisible()
  await detail.locator('details.adv > summary').first().click()
  await expect(detail.getByLabel(/^extraContent\b/)).toBeVisible()
  await expect(detail.getByRole('group', { name: /^extraConfig\b/ })).toBeVisible()

  await detail.getByRole('button', { name: '+ key/value' }).click()
  await detail.getByRole('button', { name: '+ key/value' }).click()
  await detail.getByRole('button', { name: '+ key/value' }).click()

  const k1 = detail.getByLabel('extraConfig key 1', { exact: true })
  const v1 = detail.getByLabel('extraConfig value 1', { exact: true })
  const k2 = detail.getByLabel('extraConfig key 2', { exact: true })
  const k3 = detail.getByLabel('extraConfig key 3', { exact: true })
  await k1.fill('domain')
  await v1.fill('lan')
  await k2.fill('domain')
  await k3.fill('other')

  const alert = detail.getByRole('alert')
  await expect(alert).toBeVisible()
  await expect(alert).toContainText('重复的 key：domain')
  const alertId = await alert.getAttribute('id')
  expect(alertId).toBeTruthy()

  await expect(k1).toHaveAttribute('aria-invalid', 'true')
  await expect(k1).toHaveAttribute('aria-describedby', alertId!)
  await expect(k2).toHaveAttribute('aria-invalid', 'true')
  await expect(k2).toHaveAttribute('aria-describedby', alertId!)
  await expect(k3).not.toHaveAttribute('aria-invalid', 'true')
  await expect(k3).not.toHaveAttribute('aria-describedby', alertId!)
  await expect(detail.getByRole('button', { name: '移除 extraConfig 第 1 项' })).toBeVisible()
})
