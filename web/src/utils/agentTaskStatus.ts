import type { Schemas } from '@/api/client'
import { t } from '@/i18n'

type AgentTask = Schemas['AgentTask']
type AgentTaskEntry = Schemas['AgentTaskEntry']

export function queueMessage(reason?: string) {
  switch (reason) {
    case undefined:
    case '': return t('agents.queueWait')
    case 'restart': return t('agents.queueRestart')
    case 'directory': return t('agents.queueDirectory')
    case 'project': return t('agents.queueProject')
    case 'profile': return t('agents.queueProfile')
    case 'feature': return t('agents.queueFeature')
    case 'storage': return t('agents.queueStorage')
    default: return t('agents.queueRetry')
  }
}

export function isTaskBusy(status: string) {
  return status === 'running' || status === 'waiting_approval'
}

export function isEntryRunning(entry: AgentTaskEntry) {
  return entry.run_status === 'running' || entry.run_status === 'waiting_approval'
}

export function taskStatusLabel(task: Pick<AgentTask, 'status' | 'queue'>) {
  if (task.queue?.pause_reason) return t('agents.queuePaused')
  if (task.queue) return t('agents.queuePosition', { position: task.queue.position })
  return statusLabel(task.status)
}

function statusLabel(status: string) {
  switch (status) {
    case 'queued':
      return t('agents.statusQueued')
    case 'running':
      return t('agents.statusRunning')
    case 'waiting_approval':
      return t('agents.statusWaitingApproval')
    case 'in_review':
      return t('agents.statusInReview')
    case 'closed':
      return t('agents.statusClosed')
    default:
      return t('agents.statusOpen')
  }
}

export function statusBadgeClass(status: string) {
  switch (status) {
    case 'queued':
      return 'bg-sky-500/10 text-info'
    case 'running':
      return 'bg-violet-500/15 text-violet-400 ring-1 ring-violet-400/30'
    case 'waiting_approval':
      return 'bg-amber-500/15 text-amber-400 ring-1 ring-amber-400/30'
    case 'in_review':
      return 'bg-emerald-500/15 text-emerald-400 ring-1 ring-emerald-400/30'
    case 'closed':
      return 'bg-zinc-500/15 text-zinc-400 ring-1 ring-zinc-400/20'
    default:
      return 'bg-sky-500/15 text-sky-400 ring-1 ring-sky-400/30'
  }
}

export function runStatusLabel(st: string) {
  switch (st) {
    case 'queued':
      return t('agents.statusQueued')
    case 'running':
      return t('agents.statusRunning')
    case 'waiting_approval':
      return t('agents.statusWaitingApproval')
    case 'completed':
      return t('agents.completed')
    case 'failed':
      return t('agents.failed')
    case 'cancelled':
      return t('agents.cancelled')
    case 'interrupted':
      return t('agents.interrupted')
    default:
      return st
  }
}
