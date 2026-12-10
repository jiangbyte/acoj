/**
 * Monaco 环境装配：仅注册 editor worker（C/C++/Go 仅需语法高亮，无语言服务 worker）。
 * 依赖 Vite `?worker`，需在 admin/portal 等 Vite 应用中引用。
 */
import * as monaco from 'monaco-editor'
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker'

type MonacoGlobal = typeof self & {
  MonacoEnvironment: { getWorker: () => Worker }
}

;(self as MonacoGlobal).MonacoEnvironment = {
  getWorker: () => new EditorWorker(),
}

export { monaco }
