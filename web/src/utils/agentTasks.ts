import { actionError, type FileEntry, type Schemas } from '@/api/client'
import { t } from '@/i18n'
import { useToastStore } from '@/stores/toast'

type AgentAttachment = Schemas['AgentAttachment']

export const structuredMentionRe = /@\{agent:([a-z0-9][a-z0-9_-]{0,31})\}/

export type TaskSourceFile = Schemas['AttachmentRef'] & {
  name: string
  media_type: string
  size: number
}

export type ServerFile = Pick<FileEntry, 'path' | 'name' | 'size' | 'mod_time' | 'version'>

export const serverFileLimit = 64

export function isAgentSourceFile(file: FileEntry) {
  return !file.is_dir && !file.is_symlink && /^(-|[alTugt]+)[rwx-]{9}$/.test(file.mode)
}

export interface AgentTaskPrefill {
  serverFiles?: ServerFile[]
  files?: TaskSourceFile[]
  title: string
  content: string
  source?: string
}

// A literal token copied from another app must never select an Agent.
export function plainMentions(text: string) {
  return text.replace(new RegExp(structuredMentionRe.source, 'g'), '@$1')
}

export function taskCreatedMessage(result: Schemas['AgentTaskCreateOutputBody']) {
  if (result.dispatch_error) return actionError(result.dispatch_error, t('agents.dispatchFailed'))
  if (result.entry?.run_status === 'queued') return t('agents.queueAdded')
  return t(result.entry ? 'agents.createdRunning' : 'agents.createdDraft')
}

export function engineIssue(profile: Schemas['AgentProfile'], engines: Schemas['AgentInfo'][]) {
  const engine = engines.find((item) => item.id === profile.cli_type)
  if (engine?.error) return engine.error
  return engine?.installed && !engine.planned ? '' : t('agents.notInstalled')
}

export async function uploadFilesTo(
  files: File[],
  targetList: AgentAttachment[],
  setLoading: (v: boolean) => void,
) {
  const toast = useToastStore()
  setLoading(true)
  try {
    for (const file of files) {
      const fd = new FormData()
      fd.append('file', file)
      const resp = await fetch('/api/v1/agents/attachments', {
        method: 'POST',
        body: fd,
        credentials: 'same-origin',
      }).catch(() => null)
      if (!resp?.ok) {
        let msg = t('agents.attachmentFailed', { name: file.name })
        try {
          const j = await resp?.json() as { detail?: string } | undefined
          if (j?.detail) msg = actionError(j, msg)
        } catch {
          // ignore
        }
        toast.error(msg)
        continue
      }
      const att = (await resp.json()) as AgentAttachment
      targetList.push(att)
    }
  } finally {
    setLoading(false)
  }
}

export function removeAttachmentFrom(targetList: AgentAttachment[], id: number) {
  const idx = targetList.findIndex((a) => a.id === id)
  if (idx >= 0) targetList.splice(idx, 1)
}
