import { t } from '@/i18n'
import createClient from 'openapi-fetch'
import type { paths, components } from './generated/schema'

export type Schemas = components['schemas']
export type User = Schemas['User']
export type PortalApp = Schemas['PortalApp']
export type PortalAppInput = Schemas['PortalAppInput']
export type PortalSettings = Schemas['PortalSettings']
export type PortalWidget = Schemas['PortalWidget']
export type SystemSnapshot = Schemas['SystemSnapshot']
export type DistroInfo = Schemas['DistroInfo']
export type FeatureStatus = Schemas['FeatureStatus']
export type AuditEntry = Schemas['Entry']

export type FileEntry = Schemas['FileEntry']
export type FileBookmark = Schemas['FileBookmark']
export type QuickRoot = Schemas['QuickRoot']
export type WebDAVSettings = Schemas['WebDAVSettings']
export type AnydropTopic = Schemas['AnydropTopic']
export type AnydropTopicInput = Schemas['AnydropTopicInput']
export type AnydropMessage = Schemas['AnydropMessage']
export type DockerContainer = Schemas['DockerContainer']
export type DockerContainerStats = Schemas['DockerContainerStats']
export type DockerComposeStack = Schemas['DockerComposeStack']
export type DockerImage = Schemas['DockerImage']
export type DockerPortBinding = Schemas['DockerPortBinding']
export type APIToken = Schemas['APIToken']
export type MetricPoint = Schemas['MetricPoint']
export type NotificationItem = Schemas['Notification']
export type AlertSettings = Schemas['AlertSettings']
export type BlockDevice = Schemas['BlockDevice']
export type MountInfo = Schemas['MountInfo']
export type SmartInfo = Schemas['SmartInfo']
export type SambaShare = Schemas['SambaShare']
export type SambaUser = Schemas['SambaUser']
export type NFSExport = Schemas['NFSExport']
export type ProcessInfo = Schemas['ProcessInfo']
export type SystemdServiceInfo = Schemas['SystemdServiceInfo']
export type NetworkInterfaceInfo = Schemas['NetworkInterfaceInfo']
export type ListeningPortInfo = Schemas['ListeningPortInfo']
export type NetworkRollbackStatus = Schemas['NetworkRollbackStatus']
export type CronTask = Schemas['CronTask']
export type CronTaskInput = Schemas['CronTaskInput']
export type CronRun = Schemas['CronRun']

export const apiClient = createClient<paths>({
  baseUrl: '',
  credentials: 'same-origin',
})

/**
 * Extracts a human-friendly Chinese error message from Huma RFC 9457 Problem Details.
 */
export function extractApiError(err: unknown, fallback = '请求失败，请稍后重试'): string {
  if (!err) return fallback
  if (typeof err === 'string') return err
  if (typeof err === 'object') {
    const obj = err as Record<string, unknown>
    if (Array.isArray(obj.errors) && obj.errors.length > 0) {
      const first = obj.errors[0] as Record<string, unknown>
      if (typeof first?.message === 'string') return first.message
    }
    if (typeof obj.detail === 'string' && obj.detail.trim() !== '') {
      return obj.detail
    }
    if (typeof obj.title === 'string' && obj.title.trim() !== '') {
      return obj.title
    }
    if (typeof obj.message === 'string' && obj.message.trim() !== '') {
      return obj.message
    }
  }
  return fallback
}

// Keep the localized action visible even when the server returns a technical detail.
export function actionError(error: unknown, message: string): string {
  const detail = extractApiError(error, '')
  return detail && !detail.startsWith(message) ? message + ' · ' + detail : detail || message
}

/**
 * Streams multipart/form-data files with real-time upload progress percentage.
 */
export function uploadMultipartWithProgress<T = unknown>(
  url: string,
  files: FileList | File[],
  onProgress?: (percent: number) => void,
  extraFields?: Record<string, string>,
): Promise<T> {
  return new Promise((resolve, reject) => {
    const formData = new FormData()
    if (extraFields) {
      for (const [k, v] of Object.entries(extraFields)) {
        formData.append(k, v)
      }
    }
    const list = Array.from(files)
    for (const file of list) {
      formData.append('files', file, file.name)
    }

    const xhr = new XMLHttpRequest()
    xhr.open('POST', url, true)
    xhr.withCredentials = true

    xhr.upload.onprogress = (ev) => {
      if (ev.lengthComputable && onProgress) {
        onProgress(Math.round((ev.loaded / ev.total) * 100))
      }
    }

    xhr.onload = () => {
      try {
        const parsed = xhr.responseText ? JSON.parse(xhr.responseText) : {}
        if (xhr.status >= 200 && xhr.status < 300) {
          resolve(parsed as T)
        } else {
          reject(new Error(extractApiError(parsed, `${t('files.uploadFailed')} (HTTP ${xhr.status})`)))
        }
      } catch {
        reject(new Error(`${t('files.uploadFailed')} (HTTP ${xhr.status})`))
      }
    }

    xhr.onerror = () => reject(new Error(t('files.networkError')))
    xhr.send(formData)
  })
}
