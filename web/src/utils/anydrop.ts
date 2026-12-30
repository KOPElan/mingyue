import type { AnydropMessage } from '@/api/client'

export function isAnydropAttachment(message: AnydropMessage) {
  return message.is_reference || message.kind === 'file' || message.kind === 'image' || message.kind === 'video'
}

export function formatAnydropTime(iso: string) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}
