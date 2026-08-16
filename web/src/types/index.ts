export type RepairVisibility = 'public' | 'community' | 'private'
export type RepairStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface Repair {
  id: string
  community_id: string
  title: string
  body: string
  type: string
  visibility: RepairVisibility
  status: RepairStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }
