export interface PublicConfig {
  accountUrl: string
  accountHost: string
  nextcloudUrl: string
  mailUrl: string
  adminUrl: string
  monitoringUrl: string
  repositoriesUrl?: string
  inventoryUrl?: string
  internalDocsUrl?: string
  websiteUrl?: string
  supportEmail?: string
}

export type StateTone = 'active' | 'restricted' | 'planned' | 'public'
export type ServiceGroup = 'membros' | 'infraestrutura' | 'modulos'

export interface HubService {
  slug: string
  title: string
  summary: string
  category: string
  group: ServiceGroup
  software: string
  icon: string
  state: string
  stateTone: StateTone
  effectiveState: string
  effectiveTone: StateTone
  access: string
  source: string
  linkKey: string
  targetUrl: string
  hostname: string
  configured: boolean
  contentMarkdown?: string
  sortOrder?: number
  visible?: boolean
}

export interface HubDocument {
  slug: string
  title: string
  summary: string
  category: string
  state: string
  access: string
  source: string
  contentMarkdown?: string
  sortOrder?: number
}

export interface ChapterOfficer {
  role: string
  name: string
}

export interface HubChapter {
  slug: string
  acronym: string
  name: string
  state: string
  logo: string
  sortOrder?: number
  officers: ChapterOfficer[]
}

export interface SearchResult {
  kind: 'servico' | 'documento' | 'capitulo'
  kindLabel: string
  title: string
  summary: string
  category: string
  badge: string
  hostname?: string
  route: string
  targetUrl?: string
}

export interface BootstrapPayload {
  config: PublicConfig
  services: HubService[]
  documents: HubDocument[]
  chapters: HubChapter[]
}

export interface AdminUser {
  username: string
  displayName: string
}

export interface AdminSettings {
  supportEmail: string
  accountUrl: string
  websiteUrl: string
}

export interface AuditLog {
  id: number
  username: string
  action: string
  entityType: string
  entitySlug: string
  summary: string
  createdAt: string
}
