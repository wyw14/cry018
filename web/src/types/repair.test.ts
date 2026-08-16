import { describe, expect, it } from 'vitest'
import type { Repair } from './index'

describe('idea repair contract', () => {
  it('keeps visibility explicit', () => {
    const repair: Repair = { id: '1', community_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(repair.visibility).toBe('private')
  })
})
