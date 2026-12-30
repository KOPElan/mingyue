import type { FileEntry } from '@/api/client'

export type ServerFile = Pick<FileEntry, 'path' | 'name' | 'size' | 'mod_time' | 'version'>

export const serverFileLimit = 64

export function isRegularServerFile(file: FileEntry) {
  return !file.is_dir && !file.is_symlink && /^(-|[alTugt]+)[rwx-]{9}$/.test(file.mode)
}
