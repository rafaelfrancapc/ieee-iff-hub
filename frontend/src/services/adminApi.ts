import type {
  AdminSettings,
  AdminUser,
  AuditLog,
  HubChapter,
  HubDocument,
  HubService,
} from '@/types/hub'

let csrfToken = ''

async function request<T>(url: string, init: RequestInit = {}): Promise<T> {
  const method = (init.method || 'GET').toUpperCase()
  const headers = new Headers(init.headers)
  headers.set('Accept', 'application/json')
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (method !== 'GET' && method !== 'HEAD' && csrfToken) {
    headers.set('X-CSRF-Token', csrfToken)
  }

  const res = await fetch(url, {
    ...init,
    headers,
    credentials: 'same-origin',
  })

  if (!res.ok) {
    let msg = `Erro HTTP ${res.status}`
    try {
      const errBody = (await res.json()) as { error?: string }
      if (errBody.error) msg = errBody.error
    } catch {
      // ignore non-json error
    }
    throw new Error(msg)
  }

  return (await res.json()) as T
}

export const adminApi = {
  async me(): Promise<{ user: AdminUser; csrfToken: string }> {
    const data = await request<{ user: AdminUser; csrfToken: string }>('/api/v1/admin/me')
    csrfToken = data.csrfToken
    return data
  },
  async login(username: string, password: string): Promise<{ user: AdminUser; csrfToken: string }> {
    const data = await request<{ user: AdminUser; csrfToken: string }>('/api/v1/admin/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    })
    csrfToken = data.csrfToken
    return data
  },
  async logout(): Promise<void> {
    await request('/api/v1/admin/logout', { method: 'POST' })
    csrfToken = ''
  },

  listServices(): Promise<{ items: HubService[] }> {
    return request('/api/v1/admin/services')
  },
  getService(slug: string): Promise<{ service: HubService; bodyHtml: string }> {
    return request(`/api/v1/admin/services/${encodeURIComponent(slug)}`)
  },
  createService(svc: Partial<HubService>): Promise<{ service: HubService }> {
    return request('/api/v1/admin/services', {
      method: 'POST',
      body: JSON.stringify(svc),
    })
  },
  updateService(slug: string, svc: Partial<HubService>): Promise<{ service: HubService }> {
    return request(`/api/v1/admin/services/${encodeURIComponent(slug)}`, {
      method: 'PUT',
      body: JSON.stringify(svc),
    })
  },
  deleteService(slug: string): Promise<void> {
    return request(`/api/v1/admin/services/${encodeURIComponent(slug)}`, { method: 'DELETE' })
  },
  reorderServices(slugs: string[]): Promise<void> {
    return request('/api/v1/admin/services/reorder', {
      method: 'PUT',
      body: JSON.stringify({ slugs }),
    })
  },

  listDocuments(): Promise<{ items: HubDocument[] }> {
    return request('/api/v1/admin/documents')
  },
  getDocument(slug: string): Promise<{ document: HubDocument; bodyHtml: string }> {
    return request(`/api/v1/admin/documents/${encodeURIComponent(slug)}`)
  },
  createDocument(doc: Partial<HubDocument>): Promise<{ document: HubDocument }> {
    return request('/api/v1/admin/documents', {
      method: 'POST',
      body: JSON.stringify(doc),
    })
  },
  updateDocument(slug: string, doc: Partial<HubDocument>): Promise<{ document: HubDocument }> {
    return request(`/api/v1/admin/documents/${encodeURIComponent(slug)}`, {
      method: 'PUT',
      body: JSON.stringify(doc),
    })
  },
  deleteDocument(slug: string): Promise<void> {
    return request(`/api/v1/admin/documents/${encodeURIComponent(slug)}`, { method: 'DELETE' })
  },

  listChapters(): Promise<{ items: HubChapter[] }> {
    return request('/api/v1/admin/chapters')
  },
  createChapter(ch: Partial<HubChapter>): Promise<{ chapter: HubChapter }> {
    return request('/api/v1/admin/chapters', {
      method: 'POST',
      body: JSON.stringify(ch),
    })
  },
  updateChapter(slug: string, ch: Partial<HubChapter>): Promise<{ chapter: HubChapter }> {
    return request(`/api/v1/admin/chapters/${encodeURIComponent(slug)}`, {
      method: 'PUT',
      body: JSON.stringify(ch),
    })
  },
  deleteChapter(slug: string): Promise<void> {
    return request(`/api/v1/admin/chapters/${encodeURIComponent(slug)}`, { method: 'DELETE' })
  },

  getSettings(): Promise<{ settings: AdminSettings }> {
    return request('/api/v1/admin/settings')
  },
  updateSettings(settings: AdminSettings): Promise<{ settings: AdminSettings }> {
    return request('/api/v1/admin/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    })
  },

  listAuditLogs(): Promise<{ items: AuditLog[] }> {
    return request('/api/v1/admin/audit')
  },

  previewMarkdown(markdown: string): Promise<{ html: string }> {
    return request('/api/v1/admin/preview-markdown', {
      method: 'POST',
      body: JSON.stringify({ markdown }),
    })
  },
}
