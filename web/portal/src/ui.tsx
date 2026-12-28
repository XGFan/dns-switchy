import type { ComponentChildren } from 'preact'
import { useId, useState } from 'preact/hooks'
import type { Api } from './api'

/** 操作结果提示的状态：ok / error 渲染成提示条，conflict 由保存流程单独处理。 */
export interface Status {
  kind: '' | 'ok' | 'error' | 'conflict'
  msg?: string
  detail?: string
}

export interface FieldProps {
  label: string
  hint?: string
  style?: string
  children: (id: string) => ComponentChildren
}

/** 单个表单字段：自动生成唯一 id 并用 <label for> 绑定控件，避免多个 shadow root 或重复块撞 id。 */
export function Field({ label, hint, style, children }: FieldProps) {
  const id = useId()
  return (
    <div class="field" style={style}>
      <label for={id}>
        {label}
        {hint ? (
          <>
            {' '}
            <span class="hint">{hint}</span>
          </>
        ) : null}
      </label>
      {children(id)}
    </div>
  )
}

export interface FieldGroupProps {
  legend: string
  hint?: string
  style?: string
  children: ComponentChildren
}

/** 成组控件或可重复列表：用语义化 <fieldset>/<legend> 替代裸 <label> 标题。 */
export function FieldGroup({ legend, hint, style, children }: FieldGroupProps) {
  return (
    <fieldset class="field" style={style}>
      <legend>
        {legend}
        {hint ? (
          <>
            {' '}
            <span class="hint">{hint}</span>
          </>
        ) : null}
      </legend>
      {children}
    </fieldset>
  )
}

export function Spinner({ label }: { label?: string }) {
  return (
    <span class="row">
      <span class="spinner" /> {label ? <span class="muted tiny">{label}</span> : null}
    </span>
  )
}

export function ErrorBox({ title, detail }: { title: string; detail?: string }) {
  return (
    <div class="notice notice-err">
      <strong>{title}</strong>
      {detail ? <code>{detail}</code> : null}
    </div>
  )
}

export function OkBox({ text }: { text: string }) {
  return <div class="notice notice-ok">{text}</div>
}

/** 空态（视觉语言 §12）：一句现状 + 一句指引，别留纯空白。 */
export function Empty({ title, hint }: { title: string; hint?: string }) {
  return (
    <div class="empty">
      <p class="empty-title">{title}</p>
      {hint ? <p class="empty-hint">{hint}</p> : null}
    </div>
  )
}

/**
 * 401/403 后的 key 输入界面（面板契约）。提交即写 localStorage 并重试上一个动作。
 * standalone 直连组件时才会出现；经 console 反代时 key 由服务端注入，走不到这里。
 */
export function KeyPrompt({ api, onSubmit }: { api: Api; onSubmit: () => void }) {
  const [value, setValue] = useState(api.key())
  return (
    <form
      class="key-prompt"
      onSubmit={(e) => {
        e.preventDefault()
        api.setKey(value.trim())
        onSubmit()
      }}
    >
      <div class="notice notice-warn" style="margin-bottom:.75rem">
        <strong>需要 API key</strong>
        <code>服务端配置了 api_key，请求需带 X-Api-Key。填入后会存在本浏览器。</code>
      </div>
      <Field label="API key">
        {(id) => (
          <input
            id={id}
            type="password"
            value={value}
            autocomplete="off"
            spellcheck={false}
            onInput={(e) => setValue((e.target as HTMLInputElement).value)}
            placeholder="config.yaml 里的 api_key"
          />
        )}
      </Field>
      <button type="submit">保存并重试</button>
    </form>
  )
}
