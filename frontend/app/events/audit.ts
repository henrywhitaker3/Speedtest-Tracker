import { useEventBus, type EventBusKey } from '@vueuse/core'

export type RefreshAuditLog = boolean

const refreshAuditLogKey: EventBusKey<RefreshAuditLog> = Symbol('audit:refresh')

export function useRefreshAduitLog() {
  return useEventBus(refreshAuditLogKey)
}
