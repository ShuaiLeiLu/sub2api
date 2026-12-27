import type {
  GroupMonitorCounts,
  GroupMonitorGroup,
  GroupMonitorPlazaChannelSync,
} from '@/api/admin/groupMonitor'

export function shortGroupName(name: string): string {
  return name.split('⭐')[0].trim()
}

export function isGroupReady(g: GroupMonitorGroup): boolean {
  return Boolean(g.key_id && g.options.model)
}

export function formatMonitorRate(c: GroupMonitorCounts, emptyLabel: string): string {
  if (!c.valid || c.rate === null) return emptyLabel
  return `${(c.rate * 100).toLocaleString(undefined, { maximumFractionDigits: 1 })}%`
}

export function formatBeijingTime(ts?: number, full = false): string {
  if (!ts) return '—'
  const bj = (ms: number) => new Date(ms + 8 * 3600000).toISOString()
  const d = bj(ts * 1000)
  const prefix = full || d.slice(0, 10) !== bj(Date.now()).slice(0, 10) ? `${d.slice(5, 10)} ` : ''
  return prefix + d.slice(11, 19)
}

export function statusBadgeClass(status?: string): string {
  switch (status) {
    case 'ok':
      return 'badge-success'
    case 'degraded':
      return 'badge-danger'
    case 'error':
      return 'badge-warning'
    case 'running':
      return 'badge-primary'
    default:
      return 'badge-gray'
  }
}

export function plazaDeltaText(ch: GroupMonitorPlazaChannelSync, noDeltaLabel: string): string {
  const parts: string[] = []
  if (ch.added.length) parts.push(`+${ch.added.length}`)
  if (ch.removed.length) parts.push(`-${ch.removed.length}`)
  return parts.join(' / ') || noDeltaLabel
}

export function plazaStatusClass(ch: GroupMonitorPlazaChannelSync, dryRun: boolean): string {
  if (ch.error) return statusBadgeClass('error')
  if (ch.action === 'unchanged' || ch.action === 'skip') return statusBadgeClass('')
  return dryRun ? statusBadgeClass('running') : statusBadgeClass('ok')
}

export function extractErrMessage(err: any, fallback: string): string {
  return err?.response?.data?.message || err?.message || fallback
}
