import type { ComponentChildren } from 'preact'
import { useCallback, useEffect, useRef, useState } from 'preact/hooks'
import { AuthError, type Api } from './api'
import {
  ID_FIELD,
  RESOLVER_TYPES,
  blankResolver,
  buildPayloadResolvers,
  resolverLabel,
  type RawResolver,
} from './resolvers'
import { ResolverForm } from './ResolverForm'
import { Empty, ErrorBox, OkBox, Spinner, type Status } from './ui'

let idSeq = 0

interface ReadOnlyTop {
  addr: string
  http: string
  nftset_table: string
  ttl: string
}

export interface ConfigProps {
  api: Api
  onAuthRequired: () => void
  /** 供外层（beforeunload）查询是否有未保存改动。 */
  onDirtyChange?: (dirty: boolean) => void
  /**
   * 填完 api key 后由外层递增。**只有在配置还没成功加载过时**才重新拉取——
   * 若 401 是保存时撞上的，此刻用户手里有未保存草稿，重新拉会把草稿冲掉。
   */
  retryToken?: number
  /** 夹在「服务概览」与「解析器」两个区块之间渲染（面板单页里放的是查询区块）。 */
  children?: ComponentChildren
}

export function Config({
  api,
  onAuthRequired,
  onDirtyChange,
  retryToken,
  children,
}: ConfigProps) {
  const [loading, setLoading] = useState(false)
  const [loadError, setLoadError] = useState('')
  const [loaded, setLoaded] = useState(false)
  const [ro, setRo] = useState<ReadOnlyTop>({ addr: '', http: '', nftset_table: '', ttl: '' })
  const [resolvers, setResolvers] = useState<RawResolver[]>([])
  const [version, setVersion] = useState('')
  const [selected, setSelected] = useState(-1)
  const [dirty, setDirty] = useState(false)
  const [busy, setBusy] = useState(false)
  const [justSaved, setJustSaved] = useState(false)
  const [status, setStatus] = useState<Status>({ kind: '' })
  const [cacheBusy, setCacheBusy] = useState(false)
  const [cacheStatus, setCacheStatus] = useState<Status>({ kind: '' })
  // 上次加载时（即当前运行中）每个 resolver 的 type 与 name，按前端 id 记。清 preloader
  // 缓存要用运行中的名字：草稿里改了名或改了 type，后端那条 preloader 还是旧的。
  const [savedById, setSavedById] = useState<Map<number, { type: string; name: string }>>(
    () => new Map()
  )
  const [addOpen, setAddOpen] = useState(false)
  const [mobileView, setMobileView] = useState<'list' | 'detail'>('list')
  // resolver 对象是原地修改的（保留未知字段与键序），Preact 认不出来，靠这个计数器强制重渲染。
  const [, forceRender] = useState(0)
  const bump = useCallback(() => forceRender((n) => n + 1), [])

  const [dragIndex, setDragIndex] = useState(-1)
  const [dragOverIndex, setDragOverIndex] = useState(-1)
  const addWrapRef = useRef<HTMLDivElement>(null)
  const addTriggerRef = useRef<HTMLButtonElement>(null)
  const addMenuRef = useRef<HTMLDivElement>(null)
  const openFocusLastRef = useRef(false)
  const addMenuId = 'add-resolver-menu'

  useEffect(() => {
    onDirtyChange?.(dirty)
  }, [dirty, onDirtyChange])

  const clearStatus = useCallback(() => setStatus({ kind: '' }), [])

  const markDirty = useCallback(() => {
    setDirty(true)
    setJustSaved(false)
    // 内容一改，之前那条「校验通过 / 已保存」就不再成立；错误与冲突提示保留。
    setStatus((s) => (s.kind === 'ok' ? { kind: '' } : s))
    bump()
  }, [bump])

  const applyLoaded = useCallback((data: any, keepSel?: number) => {
    const cfg = data?.config || {}
    setVersion(data?.version || '')
    setRo({
      addr: cfg.addr || '',
      http: cfg.http || '',
      nftset_table: cfg.nftset_table || '',
      ttl: cfg.ttl || '',
    })
    const list: RawResolver[] = Array.isArray(cfg.resolvers) ? cfg.resolvers : []
    list.forEach((r) => {
      r[ID_FIELD] = ++idSeq
    })
    setSavedById(
      new Map(list.map((r) => [r[ID_FIELD], { type: String(r.type || ''), name: String(r.name || '') }]))
    )
    setResolvers(list)
    setSelected(
      keepSel != null && keepSel >= 0 && keepSel < list.length ? keepSel : list.length ? 0 : -1
    )
    setDirty(false)
    setJustSaved(false)
  }, [])

  const loadConfig = useCallback(
    async (keepSel?: number) => {
      setLoading(true)
      setLoadError('')
      clearStatus()
      try {
        const { status: st, data } = await api.get('/config')
        if (st !== 200) throw new Error(`HTTP ${st}${data?.error ? ' — ' + data.error : ''}`)
        applyLoaded(data, keepSel)
        setLoaded(true)
      } catch (err) {
        if (err instanceof AuthError) {
          onAuthRequired()
          return
        }
        setLoadError(err instanceof Error ? err.message : String(err))
      } finally {
        setLoading(false)
      }
    },
    [api, applyLoaded, clearStatus, onAuthRequired]
  )

  // 挂载时拉一次；retryToken 变化（刚填完 key）时，只在从未加载成功的情况下补拉。
  // 已经加载过就什么都不做——那种情况下用户可能正攥着未保存的草稿。
  useEffect(() => {
    if (!loaded && !loading && !loadError) void loadConfig()
    // loadConfig 的依赖是稳定的；这里刻意只在 retryToken 变化时重跑。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [retryToken])

  // 「+ 添加 ▾」菜单：打开时焦点移入菜单项，支持方向键/Home/End 导航、Escape/Tab 关闭并恢复焦点，
  // 以及点击外部关闭（事件是 composed 的，用 composedPath 才能穿透 shadow root）。
  useEffect(() => {
    if (!addOpen) return
    const getItems = () =>
      Array.from(
        addMenuRef.current?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]') ?? []
      )
    const items = getItems()
    const initialIdx = openFocusLastRef.current ? items.length - 1 : 0
    openFocusLastRef.current = false
    items[initialIdx]?.focus()

    const onDocClick = (e: Event) => {
      const el = addWrapRef.current
      if (el && !e.composedPath().includes(el)) setAddOpen(false)
    }
    const onKeyDown = (e: KeyboardEvent) => {
      const menuItems = getItems()
      if (menuItems.length === 0) return
      const root = addWrapRef.current?.getRootNode() as Document | ShadowRoot | undefined
      const active = root && 'activeElement' in root ? root.activeElement : document.activeElement
      const curIdx = menuItems.indexOf(active as HTMLButtonElement)

      switch (e.key) {
        case 'ArrowDown':
          e.preventDefault()
          menuItems[curIdx >= 0 ? (curIdx + 1) % menuItems.length : 0]?.focus()
          break
        case 'ArrowUp':
          e.preventDefault()
          menuItems[
            curIdx >= 0 ? (curIdx - 1 + menuItems.length) % menuItems.length : menuItems.length - 1
          ]?.focus()
          break
        case 'Home':
          e.preventDefault()
          menuItems[0]?.focus()
          break
        case 'End':
          e.preventDefault()
          menuItems[menuItems.length - 1]?.focus()
          break
        case 'Escape':
          e.preventDefault()
          e.stopPropagation()
          setAddOpen(false)
          addTriggerRef.current?.focus()
          break
        case 'Tab':
          addTriggerRef.current?.focus()
          setAddOpen(false)
          break
      }
    }
    window.addEventListener('click', onDocClick)
    window.addEventListener('keydown', onKeyDown)
    return () => {
      window.removeEventListener('click', onDocClick)
      window.removeEventListener('keydown', onKeyDown)
    }
  }, [addOpen])

  const cur = selected >= 0 && selected < resolvers.length ? resolvers[selected] : null

  // 版本冲突后 Save 必须锁死：此时本地版本号已经过期，再存就是覆盖别人的写。
  // 唯一出路是冲突提示里的「重新加载」。
  const saveDisabled = busy || !dirty || status.kind === 'conflict'

  function selectResolver(i: number) {
    setSelected(i)
    setMobileView('detail')
  }

  function addResolver(type: string) {
    setAddOpen(false)
    const r = blankResolver(type)
    r[ID_FIELD] = ++idSeq
    resolvers.push(r)
    setSelected(resolvers.length - 1)
    setMobileView('detail')
    markDirty()
  }

  function deleteResolver() {
    if (selected < 0) return
    resolvers.splice(selected, 1)
    if (resolvers.length === 0) setSelected(-1)
    else if (selected >= resolvers.length) setSelected(resolvers.length - 1)
    setMobileView(resolvers.length ? 'detail' : 'list')
    markDirty()
  }

  function moveResolver(i: number, dir: number) {
    if (i < 0) return
    const j = i + dir
    if (j < 0 || j >= resolvers.length) return
    const tmp = resolvers[i]
    resolvers[i] = resolvers[j]
    resolvers[j] = tmp
    setSelected(j)
    markDirty()
  }

  function onDrop(target: number) {
    if (dragIndex < 0) {
      setDragOverIndex(-1)
      return
    }
    if (dragIndex !== target) {
      const moved = resolvers.splice(dragIndex, 1)[0]
      resolvers.splice(target, 0, moved)
      setSelected(target)
      markDirty()
    }
    setDragIndex(-1)
    setDragOverIndex(-1)
  }

  function errText(j: any): string {
    if (!j) return ''
    if (j.error) {
      if (typeof j.error === 'string') return j.error
      try {
        return JSON.stringify(j.error)
      } catch {
        return String(j.error)
      }
    }
    return ''
  }

  // 全局缓存与 preloader 缓存互不包含（preloader 的应答不进全局缓存）：全局的按钮在
  // 服务概览区块头，preloader 的按钮在各自的详情里。返回 null 表示撞了 401，已切到 key 输入。
  async function requestClearCache(
    body: { target: 'global' } | { target: 'preloader'; name: string }
  ): Promise<Status | null> {
    try {
      const { status: st, data } = await api.postJSON('/cache/clear', body)
      if (st === 200 && data?.ok) {
        return {
          kind: 'ok',
          msg: body.target === 'global' ? '全局缓存已清空。' : `preloader ${body.name} 的缓存已清空。`,
        }
      }
      return { kind: 'error', msg: '清空缓存失败', detail: errText(data) || `HTTP ${st}` }
    } catch (err) {
      if (err instanceof AuthError) {
        onAuthRequired()
        return null
      }
      return {
        kind: 'error',
        msg: '清空缓存请求失败',
        detail: err instanceof Error ? err.message : String(err),
      }
    }
  }

  async function clearGlobalCache() {
    setCacheBusy(true)
    setCacheStatus({ kind: '' })
    const s = await requestClearCache({ target: 'global' })
    if (s) setCacheStatus(s)
    setCacheBusy(false)
  }

  const savedCur = cur ? savedById.get(cur[ID_FIELD]) : undefined
  const runningPreloader = savedCur && savedCur.type === 'preloader' ? savedCur.name : ''

  async function doValidate() {
    setBusy(true)
    clearStatus()
    try {
      const { status: st, data } = await api.postJSON('/config/validate', {
        resolvers: buildPayloadResolvers(resolvers),
      })
      if (st === 200 && data?.valid) {
        setStatus({ kind: 'ok', msg: '校验通过。' })
      } else {
        setStatus({
          kind: 'error',
          msg: '校验失败' + (data?.stage ? `（${data.stage}）` : ''),
          detail: errText(data),
        })
      }
    } catch (err) {
      if (err instanceof AuthError) {
        onAuthRequired()
        return
      }
      setStatus({
        kind: 'error',
        msg: '校验请求失败',
        detail: err instanceof Error ? err.message : String(err),
      })
    } finally {
      setBusy(false)
    }
  }

  async function doSave() {
    setBusy(true)
    clearStatus()
    try {
      const { status: st, data } = await api.postJSON('/config', {
        version,
        resolvers: buildPayloadResolvers(resolvers),
      })
      if (st === 200 && data?.ok) {
        // 重新拉一次，拿到后端规范化后的配置与新版本号。
        const keepSel = selected
        const fresh = await api.get('/config')
        if (fresh.status === 200) applyLoaded(fresh.data, keepSel)
        setJustSaved(true)
        setStatus({ kind: 'ok', msg: '已保存，配置已重新加载并热更新生效。' })
      } else if (st === 409 && data?.stage === 'version') {
        // 乐观锁冲突。**不要**采纳服务端返回的新版本号：一旦采纳，用户再点一次
        // Save 就会带着新版本过校验、把别处那次写悄悄覆盖掉，乐观锁等于只挡一次。
        // 保留旧版本号 + 禁用 Save，唯一出路是「重新加载」，让冲突必须被看见。
        setStatus({ kind: 'conflict' })
      } else {
        setStatus({
          kind: 'error',
          msg: '保存失败' + (data?.stage ? `（${data.stage}）` : ''),
          detail: errText(data),
        })
      }
    } catch (err) {
      if (err instanceof AuthError) {
        onAuthRequired()
        return
      }
      setStatus({
        kind: 'error',
        msg: '保存请求失败',
        detail: err instanceof Error ? err.message : String(err),
      })
    } finally {
      setBusy(false)
    }
  }

  return (
    // 单页里本组件出两个区块，中间夹着调用方塞进来的查询区块，所以整体是 fragment
    // 而不是一个 div——多一层 div 会把区块之间的 2rem 节奏割断。
    <>
      {/* 服务概览区块（§6）：顶层字段只读，摘要平铺，不再套一圈框。
          加载与加载失败都在这个区块内部呈现，不再整页替换——单页下把整棵子树换掉
          会连带把查询区块也一起吞了。 */}
      <section class="section">
        <div class="section-head">
          <h2 class="section-title">服务概览</h2>
          <span class="section-actions">
            <span class="head-note">顶层字段只读，改请直接编辑配置文件</span>
            <button class="secondary" disabled={cacheBusy} onClick={() => void clearGlobalCache()}>
              清空全局缓存
            </button>
          </span>
        </div>
        {loading ? <Spinner label="加载配置…" /> : null}
        {loadError ? (
          <div>
            <ErrorBox title="配置加载失败" detail={loadError} />
            <button class="secondary" style="margin-top:.75rem" onClick={() => void loadConfig()}>
              重试
            </button>
          </div>
        ) : null}
        {!loading && !loadError ? (
          <div class="ro-grid">
            <span>
              <span class="k">addr</span>
              <span class="v">{ro.addr || '—'}</span>
            </span>
            <span>
              <span class="k">http</span>
              <span class="v">{ro.http || '—'}</span>
            </span>
            <span>
              <span class="k">nftset_table</span>
              <span class="v">{ro.nftset_table || '(default)'}</span>
            </span>
            <span>
              <span class="k">ttl</span>
              <span class="v">{ro.ttl || '—'}</span>
            </span>
            <span>
              <span class="k">version</span>
              <span class="v">{version ? version.slice(0, 8) : '—'}</span>
            </span>
          </div>
        ) : null}
        {cacheStatus.kind ? (
          <div style="margin-top:1rem">
            {cacheStatus.kind === 'ok' ? (
              <OkBox text={cacheStatus.msg || ''} />
            ) : (
              <ErrorBox title={cacheStatus.msg || '出错了'} detail={cacheStatus.detail} />
            )}
          </div>
        ) : null}
      </section>

      {children}

      {/* 解析器区块：状态徽章与两个动作按钮都收进区块头（§6），
          保存是本区块唯一的实心主操作（§1）。
          加载失败时整块不出：重试入口在概览区块里，这里再摆一遍只是重复。 */}
      {loadError ? null : (
        <section class="section section-resolvers">
          <div class="section-head">
            <h2 class="section-title">解析器</h2>
            <span class="section-actions">
              {dirty && !justSaved ? <span class="badge badge-warn">未保存</span> : null}
              {justSaved ? <span class="badge badge-ok">已保存</span> : null}
              <button class="secondary" disabled={busy || !loaded} onClick={() => void doValidate()}>
                校验
              </button>
              <button disabled={saveDisabled} aria-busy={busy} onClick={() => void doSave()}>
                {busy ? '保存中…' : '保存'}
              </button>
            </span>
          </div>

          {loading ? <Spinner label="加载配置…" /> : null}
          {!loading && !loaded ? (
            <Empty title="配置还没加载" hint="填入上方的 API key 后会自动加载" />
          ) : null}

          {!loading && loaded ? (
            <div class="master-detail" data-view={mobileView}>
              <div class="master">
                <div class="master-head">顺序即优先级，第一条命中的生效</div>
                {resolvers.length === 0 ? (
                  <div class="r-list">
                    <Empty title="还没有 resolver" hint="用下方「+ 添加」新建一个" />
                  </div>
                ) : (
                  <ul class="r-list">
                    {resolvers.map((r, i) => (
                      <li
                        key={r[ID_FIELD]}
                        class={`r-row${dragIndex === i ? ' dragging' : ''}${dragOverIndex === i ? ' dragover' : ''}`}
                        draggable
                        onDragStart={(e) => {
                          setDragIndex(i)
                          if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
                        }}
                        onDragOver={(e) => {
                          e.preventDefault()
                          setDragOverIndex(i)
                        }}
                        onDragLeave={() => setDragOverIndex((v) => (v === i ? -1 : v))}
                        onDrop={(e) => {
                          e.preventDefault()
                          onDrop(i)
                        }}
                        onDragEnd={() => {
                          setDragIndex(-1)
                          setDragOverIndex(-1)
                        }}
                      >
                        <button
                          type="button"
                          class="r-item"
                          aria-current={i === selected ? 'true' : undefined}
                          onClick={() => selectResolver(i)}
                        >
                          <span class="r-handle" aria-hidden="true" title="拖动排序">
                            ∷
                          </span>
                          <span class="r-idx">{i + 1}</span>
                          <span class={`r-label${r.name ? '' : ' unnamed'}`}>
                            {resolverLabel(r)}
                          </span>
                          <span class="badge">{r.type || '?'}</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
                <div class="master-foot">
                  <div class="add-wrap" ref={addWrapRef}>
                    <button
                      ref={addTriggerRef}
                      type="button"
                      class="secondary"
                      aria-haspopup="menu"
                      aria-expanded={addOpen}
                      aria-controls={addMenuId}
                      onClick={() => setAddOpen((v) => !v)}
                      onKeyDown={(e) => {
                        if (!addOpen && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
                          e.preventDefault()
                          openFocusLastRef.current = e.key === 'ArrowUp'
                          setAddOpen(true)
                        }
                      }}
                    >
                      + 添加 ▾
                    </button>
                    {addOpen ? (
                      <div
                        id={addMenuId}
                        ref={addMenuRef}
                        class="add-menu"
                        role="menu"
                        aria-label="添加解析器类型"
                      >
                        {RESOLVER_TYPES.map((t) => (
                          <button
                            key={t}
                            type="button"
                            role="menuitem"
                            tabIndex={-1}
                            onClick={() => addResolver(t)}
                          >
                            {t}
                          </button>
                        ))}
                      </div>
                    ) : null}
                  </div>
                  <span class="spacer" />
                  <button
                    class="secondary"
                    title="上移"
                    aria-label="上移"
                    disabled={selected <= 0}
                    onClick={() => moveResolver(selected, -1)}
                  >
                    ↑
                  </button>
                  <button
                    class="secondary"
                    title="下移"
                    aria-label="下移"
                    disabled={selected < 0 || selected === resolvers.length - 1}
                    onClick={() => moveResolver(selected, 1)}
                  >
                    ↓
                  </button>
                </div>
              </div>
  
              <div class="detail">
                {cur ? (
                  <ResolverForm
                    // 按 resolver id 重挂：表单里有随选中项走的局部状态（extraConfig 行、
                    // 拖拽下标），不重挂会把上一个 resolver 的编辑态串到下一个上。
                    key={cur[ID_FIELD]}
                    resolver={cur}
                    onChange={markDirty}
                    onBack={() => setMobileView('list')}
                    onDelete={deleteResolver}
                    runningPreloader={runningPreloader}
                    onClearCache={() =>
                      requestClearCache({ target: 'preloader', name: runningPreloader })
                    }
                  />
                ) : (
                  <Empty
                    title={resolvers.length ? '还没有选中 resolver' : '还没有 resolver'}
                    hint={resolvers.length ? '在左侧列表里点一个来编辑' : '用左侧「+ 添加」新建一个'}
                  />
                )}
              </div>
            </div>
          ) : null}

          <div style="margin-top:1rem">
            {status.kind === 'ok' ? <OkBox text={status.msg || ''} /> : null}
            {status.kind === 'error' ? (
              <ErrorBox title={status.msg || '出错了'} detail={status.detail} />
            ) : null}
            {status.kind === 'conflict' ? (
              <div class="notice notice-err">
                <strong>配置已在别处变更</strong>
                <code>加载之后配置被别处改过了。重新加载会丢弃你本地未保存的改动。</code>
                <div style="margin-top:.6rem">
                  <button
                    onClick={() => {
                      clearStatus()
                      void loadConfig()
                    }}
                  >
                    重新加载（丢弃本地改动）
                  </button>
                </div>
              </div>
            ) : null}
          </div>
        </section>
      )}
    </>
  )
}
