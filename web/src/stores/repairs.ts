import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { Repair, Page } from '../types'

export const useRepairsStore = defineStore('repairs', {
  state: () => ({ items: [] as Repair[], loading: false, query: '' }),
  actions: {
    async search(communityID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<Repair>>(`/communities/${communityID}/repairs`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(communityID: string, repair: Pick<Repair, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/communities/${communityID}/repairs`, repair, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
