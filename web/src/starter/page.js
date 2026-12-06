import { computed, onUnmounted, watch } from 'vue'
import { ElMessageBox } from 'element-plus'
import { epochs, session } from './session'
import { application } from './context'
// A page receives only the committed application context; selection is never
// inferred again from a separate /me request or a private tenant dropdown.
export function usePageContext() {
  return {
    memberships: computed(() => application.context?.memberships || []),
    principal: computed(() => application.context?.principal.subject || ''),
    tenant: computed(() => application.tenant),
    capabilities: computed(() => application.context?.capabilities || {}),
    available: computed(() => application.status === 'ready' && epochs.status === 'ready')
  }
}
export function useDirty(value) {
  watch(value, (dirty) => { application.dirty = dirty }, { flush: 'sync' })
  onUnmounted(() => { application.dirty = false })
}
export const errorText = (err) => err.stale ? '' : err.response?.status === 409 ? '版本已变化。输入已保留，请刷新并重新确认后操作。' : !err.response && !err.stale ? '请求结果未知，请刷新确认；系统不会自动重试写入。' : err.response?.data?.msg || err.message || '请求失败，请重试'

export function usePageLoader(load) {
  watch(() => application.status, (status, before) => { if (status === 'ready' && before !== 'ready') load() })
}

// Confirmations are UI actions scoped before the await, not just HTTP requests
// stamped afterwards. A departed view must never start a new mutation.
export async function confirmAction(message, title, options) {
  const stamp = session.capture()
  await ElMessageBox.confirm(message, title, options)
  if (!session.current(stamp)) throw Object.assign(new Error('操作所属视图已离开'), { stale: true })
}
