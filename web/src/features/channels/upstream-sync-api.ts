/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { api } from '@/lib/api'

export type UpstreamSyncJob = {
  id: number
  local_channel_id: number
  operation: string
  payload?: string
  attempt_count: number
  last_error: string
  status: string
  local_name: string
  upstream_name: string
  upstream_id: number
  created_at: string
  updated_at: string
}

export type UpstreamSyncLink = {
  id: number
  local_channel_id: number
  upstream_channel_id: number
  local_name: string
  upstream_name: string
  sync_status: string
  last_error: string
  last_synced_at: number
  created_at: string
  updated_at: string
}

type PageResult<T> = {
  success: boolean
  message?: string
  data?: {
    page: number
    page_size: number
    total: number
    items: T[]
  }
}

export async function listUpstreamSyncJobs(params: {
  p?: number
  page_size?: number
  status?: string
}): Promise<PageResult<UpstreamSyncJob>> {
  const query = new URLSearchParams()
  query.set('p', String(params.p ?? 1))
  query.set('page_size', String(params.page_size ?? 20))
  if (params.status) query.set('status', params.status)
  const res = await api.get(`/api/channel/upstream_sync/jobs?${query}`)
  return res.data
}

export async function retryUpstreamSyncJob(id: number) {
  const res = await api.post(`/api/channel/upstream_sync/jobs/${id}/retry`)
  return res.data
}

export async function discardUpstreamSyncJob(id: number) {
  const res = await api.delete(`/api/channel/upstream_sync/jobs/${id}`)
  return res.data
}

export async function listUpstreamSyncLinks(params: {
  p?: number
  page_size?: number
}): Promise<PageResult<UpstreamSyncLink>> {
  const query = new URLSearchParams()
  query.set('p', String(params.p ?? 1))
  query.set('page_size', String(params.page_size ?? 20))
  const res = await api.get(`/api/channel/upstream_sync/links?${query}`)
  return res.data
}
