import type {
  BootstrapPayload,
  HubChapter,
  HubDocument,
  HubService,
  SearchResult,
} from '@/types/hub'

async function fetchJson<T>(url: string): Promise<T> {
  const res = await fetch(url, {
    headers: { Accept: 'application/json' },
  })
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`)
  }
  return (await res.json()) as T
}

export const hubApi = {
  bootstrap(): Promise<BootstrapPayload> {
    return fetchJson<BootstrapPayload>('/api/v1/bootstrap')
  },
  getService(slug: string): Promise<{ service: HubService; bodyHtml: string }> {
    return fetchJson<{ service: HubService; bodyHtml: string }>(
      `/api/v1/services/${encodeURIComponent(slug)}`,
    )
  },
  getDocument(slug: string): Promise<{ document: HubDocument; bodyHtml: string }> {
    return fetchJson<{ document: HubDocument; bodyHtml: string }>(
      `/api/v1/documents/${encodeURIComponent(slug)}`,
    )
  },
  getChapter(slug: string): Promise<{ chapter: HubChapter }> {
    return fetchJson<{ chapter: HubChapter }>(`/api/v1/chapters/${encodeURIComponent(slug)}`)
  },
  search(q: string, tipo = ''): Promise<{ query: string; results: SearchResult[] }> {
    const params = new URLSearchParams()
    if (q) params.set('q', q)
    if (tipo) params.set('tipo', tipo)
    return fetchJson<{ query: string; results: SearchResult[] }>(`/api/v1/search?${params.toString()}`)
  },
}
