// API client for the Skills Repository backend

export interface SkillMeta {
  id: string
  title: string
  description: string
  category: string
  tags: string[]
  compatibility: string[]
  rating: number
  usageCount: number
  version: string
  createdAt: string
  updatedAt: string
  files: string[]
}

export type SkillInput = Omit<SkillMeta, 'id' | 'createdAt' | 'updatedAt' | 'version' | 'usageCount' | 'files'>

export interface SearchParams {
  keyword?: string
  category?: string
  tags?: string[]
}

const BASE = '/api'

async function handleResponse<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error ?? res.statusText)
  }
  return res.json() as Promise<T>
}

export async function listSkills(): Promise<SkillMeta[]> {
  const res = await fetch(`${BASE}/skills`)
  return handleResponse<SkillMeta[]>(res)
}

export async function getSkill(id: string): Promise<SkillMeta> {
  const res = await fetch(`${BASE}/skills/${id}`)
  return handleResponse<SkillMeta>(res)
}

export async function createSkill(data: SkillInput): Promise<SkillMeta> {
  const res = await fetch(`${BASE}/skills`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  return handleResponse<SkillMeta>(res)
}

export async function updateSkill(id: string, data: Partial<SkillInput>): Promise<SkillMeta> {
  const res = await fetch(`${BASE}/skills/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  return handleResponse<SkillMeta>(res)
}

export async function deleteSkill(id: string): Promise<void> {
  const res = await fetch(`${BASE}/skills/${id}`, { method: 'DELETE' })
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error ?? res.statusText)
  }
}

export async function searchSkills(params: SearchParams): Promise<SkillMeta[]> {
  const query = new URLSearchParams()
  if (params.keyword) query.set('keyword', params.keyword)
  if (params.category) query.set('category', params.category)
  if (params.tags?.length) query.set('tags', params.tags.join(','))
  const res = await fetch(`${BASE}/skills/search?${query}`)
  return handleResponse<SkillMeta[]>(res)
}

export function exportSkillUrl(id: string): string {
  return `${BASE}/skills/${id}/export`
}

export async function getShareLink(id: string): Promise<{ url: string; filename: string }> {
  const res = await fetch(`${BASE}/skills/${id}/share`)
  return handleResponse<{ url: string; filename: string }>(res)
}

export function exportAllUrl(): string {
  return `${BASE}/export`
}

export interface ImportResult {
  imported: SkillMeta[]
  skipped?: string[]
  errors?: string[]
}

export async function importSkills(file: File): Promise<ImportResult> {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch(`${BASE}/import`, { method: 'POST', body: form })
  return handleResponse<ImportResult>(res)
}

export async function triggerDownload(url: string, filename: string): Promise<void> {
  const res = await fetch(url, { method: url.includes('/export') && !url.includes('/skills/') ? 'GET' : 'POST' })
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error ?? res.statusText)
  }
  const blob = await res.blob()
  const objectUrl = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = objectUrl
  a.download = filename
  a.click()
  URL.revokeObjectURL(objectUrl)
}
