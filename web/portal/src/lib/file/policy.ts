import type { AuthConfigItem } from '@/lib/auth/policy'

export type StoragePublicPolicy = {
  allowedExtensions: string
  chunkSize: number
  maxObject: number
  uploadExpire: number
}

export const DEFAULT_STORAGE_PUBLIC_POLICY: StoragePublicPolicy = {
  allowedExtensions:
    'jpg,jpeg,png,gif,webp,bmp,pdf,txt,csv,doc,docx,xls,xlsx,ppt,pptx,zip,7z,mp3,mp4',
  chunkSize: 8388608,
  maxObject: 34359738368,
  uploadExpire: 86400,
}

function parsePositiveInt(raw: string | undefined, fallback: number): number {
  const n = Number(raw)
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : fallback
}

export function parseStoragePublicPolicy(
  items: AuthConfigItem[] | null | undefined,
): StoragePublicPolicy {
  const map: Record<string, string> = {}
  for (const it of items || []) {
    if (it?.config_key) map[it.config_key] = String(it.config_value ?? '')
  }
  const allowed = (map['storage.allowed_extensions'] || '').trim()
  return {
    allowedExtensions: allowed || DEFAULT_STORAGE_PUBLIC_POLICY.allowedExtensions,
    chunkSize: parsePositiveInt(
      map['storage.chunk_size_bytes'],
      DEFAULT_STORAGE_PUBLIC_POLICY.chunkSize,
    ),
    maxObject: parsePositiveInt(
      map['storage.max_object_bytes'],
      DEFAULT_STORAGE_PUBLIC_POLICY.maxObject,
    ),
    uploadExpire: parsePositiveInt(
      map['storage.upload_expire_seconds'],
      DEFAULT_STORAGE_PUBLIC_POLICY.uploadExpire,
    ),
  }
}

export function fileAcceptFromExtensions(raw: string): string {
  const value = raw.trim()
  if (!value || value === '*') return ''
  return value
    .split(',')
    .map((item) => item.trim().replace(/^\./, ''))
    .filter(Boolean)
    .map((item) => `.${item}`)
    .join(',')
}

export function extensionAllowed(filename: string, raw: string): boolean {
  const value = raw.trim()
  if (!value || value === '*') return true
  const ext = filename.includes('.') ? filename.split('.').pop()!.toLowerCase() : ''
  if (!ext) return false
  return value
    .split(',')
    .map((item) => item.trim().replace(/^\./, '').toLowerCase())
    .includes(ext)
}
