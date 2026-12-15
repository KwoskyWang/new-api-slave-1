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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { handleServerError } from '@/lib/handle-server-error'
import { requireServerSuccess } from '@/lib/server-error-message'

import {
  discardUpstreamSyncJob,
  listUpstreamSyncJobs,
  listUpstreamSyncLinks,
  retryUpstreamSyncJob,
  type UpstreamSyncJob,
  type UpstreamSyncLink,
} from './upstream-sync-api'

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const
const DEFAULT_PAGE_SIZE = 20

function UpstreamSyncPagination(props: {
  page: number
  pageSize: number
  total: number
  disabled?: boolean
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}) {
  const { t } = useTranslation()
  const totalPages = Math.max(1, Math.ceil(props.total / props.pageSize) || 1)

  return (
    <div className='flex shrink-0 flex-wrap items-center justify-between gap-3'>
      <div className='text-muted-foreground flex flex-wrap items-center gap-3 text-sm'>
        <span>
          {t('Total:')} {props.total}
        </span>
        <span>
          {t('Page {{current}} of {{total}}', {
            current: props.page,
            total: totalPages,
          })}
        </span>
        <div className='flex items-center gap-2'>
          <span>{t('Rows per page')}</span>
          <Select
            value={String(props.pageSize)}
            onValueChange={(value) => {
              if (!value) return
              props.onPageSizeChange(Number(value))
            }}
            disabled={props.disabled}
          >
            <SelectTrigger size='sm' className='w-20'>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {PAGE_SIZE_OPTIONS.map((size) => (
                <SelectItem key={size} value={String(size)}>
                  {size}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>
      <div className='flex gap-2'>
        <Button
          variant='outline'
          size='sm'
          onClick={() => props.onPageChange(props.page - 1)}
          disabled={props.disabled || props.page <= 1}
        >
          {t('Previous')}
        </Button>
        <Button
          variant='outline'
          size='sm'
          onClick={() => props.onPageChange(props.page + 1)}
          disabled={props.disabled || props.page >= totalPages}
        >
          {t('Next')}
        </Button>
      </div>
    </div>
  )
}

export function ChannelsUpstreamSync() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [tab, setTab] = useState<'jobs' | 'links'>('jobs')
  const [jobsPage, setJobsPage] = useState(1)
  const [jobsPageSize, setJobsPageSize] = useState(DEFAULT_PAGE_SIZE)
  const [linksPage, setLinksPage] = useState(1)
  const [linksPageSize, setLinksPageSize] = useState(DEFAULT_PAGE_SIZE)

  const jobsQuery = useQuery({
    queryKey: ['channel-upstream-sync-jobs', jobsPage, jobsPageSize],
    queryFn: async () =>
      requireServerSuccess(
        await listUpstreamSyncJobs({
          p: jobsPage,
          page_size: jobsPageSize,
          status: 'dead',
        })
      ),
  })

  const linksQuery = useQuery({
    queryKey: ['channel-upstream-sync-links', linksPage, linksPageSize],
    queryFn: async () =>
      requireServerSuccess(
        await listUpstreamSyncLinks({
          p: linksPage,
          page_size: linksPageSize,
        })
      ),
    enabled: tab === 'links',
  })

  const retryMutation = useMutation({
    mutationFn: (id: number) => retryUpstreamSyncJob(id),
    onSuccess: async (result) => {
      if (!result.success) {
        handleServerError(result, t('Retry failed'))
        return
      }
      toast.success(t('Queued for retry'))
      await queryClient.invalidateQueries({
        queryKey: ['channel-upstream-sync-jobs'],
      })
    },
    onError: (error) => handleServerError(error, t('Retry failed')),
  })

  const discardMutation = useMutation({
    mutationFn: (id: number) => discardUpstreamSyncJob(id),
    onSuccess: async (result) => {
      if (!result.success) {
        handleServerError(result, t('Discard failed'))
        return
      }
      toast.success(t('Discarded'))
      await queryClient.invalidateQueries({
        queryKey: ['channel-upstream-sync-jobs'],
      })
    },
    onError: (error) => handleServerError(error, t('Discard failed')),
  })

  const jobs = (jobsQuery.data?.data?.items ?? []) as UpstreamSyncJob[]
  const links = (linksQuery.data?.data?.items ?? []) as UpstreamSyncLink[]
  const jobsTotal = jobsQuery.data?.data?.total ?? 0
  const linksTotal = linksQuery.data?.data?.total ?? 0

  return (
    <SectionPageLayout fixedContent>
      <SectionPageLayout.Title>
        <span className='flex min-w-0 flex-wrap items-center gap-3'>
          <span className='truncate'>{t('Upstream Sync')}</span>
          <div className='flex items-center gap-2'>
            <Button size='sm' variant='outline' render={<Link to='/channels' />}>
              {t('Channels')}
            </Button>
            <Button size='sm' variant='secondary'>
              {t('Upstream Sync')}
            </Button>
          </div>
        </span>
      </SectionPageLayout.Title>
      <SectionPageLayout.Content>
        <div className='flex h-full min-h-0 flex-col gap-4'>
          <Tabs
            value={tab}
            onValueChange={(value) => setTab(value as 'jobs' | 'links')}
          >
            <TabsList>
              <TabsTrigger value='jobs'>{t('Failed Jobs')}</TabsTrigger>
              <TabsTrigger value='links'>{t('Channel Links')}</TabsTrigger>
            </TabsList>
          </Tabs>

          {tab === 'jobs' ? (
            <>
              <div className='min-h-0 flex-1 overflow-auto rounded-md border'>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t('ID')}</TableHead>
                      <TableHead>{t('Local Channel')}</TableHead>
                      <TableHead>{t('Upstream Name')}</TableHead>
                      <TableHead>{t('Operation')}</TableHead>
                      <TableHead>{t('Attempts')}</TableHead>
                      <TableHead>{t('Last Error')}</TableHead>
                      <TableHead>{t('Actions')}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {jobs.length === 0 ? (
                      <TableRow>
                        <TableCell
                          colSpan={7}
                          className='text-muted-foreground'
                        >
                          {t('No failed upstream sync jobs')}
                        </TableCell>
                      </TableRow>
                    ) : (
                      jobs.map((job) => (
                        <TableRow key={job.id}>
                          <TableCell>{job.id}</TableCell>
                          <TableCell>
                            #{job.local_channel_id} {job.local_name}
                          </TableCell>
                          <TableCell>{job.upstream_name || '—'}</TableCell>
                          <TableCell>{job.operation}</TableCell>
                          <TableCell>{job.attempt_count}</TableCell>
                          <TableCell className='max-w-xs truncate'>
                            {job.last_error || '—'}
                          </TableCell>
                          <TableCell className='space-x-2'>
                            <Button
                              size='sm'
                              variant='outline'
                              disabled={retryMutation.isPending}
                              onClick={() => retryMutation.mutate(job.id)}
                            >
                              {t('Retry')}
                            </Button>
                            <Button
                              size='sm'
                              variant='ghost'
                              disabled={discardMutation.isPending}
                              onClick={() => discardMutation.mutate(job.id)}
                            >
                              {t('Discard')}
                            </Button>
                          </TableCell>
                        </TableRow>
                      ))
                    )}
                  </TableBody>
                </Table>
              </div>
              <UpstreamSyncPagination
                page={jobsPage}
                pageSize={jobsPageSize}
                total={jobsTotal}
                disabled={jobsQuery.isFetching}
                onPageChange={setJobsPage}
                onPageSizeChange={(size) => {
                  setJobsPageSize(size)
                  setJobsPage(1)
                }}
              />
            </>
          ) : (
            <>
              <div className='min-h-0 flex-1 overflow-auto rounded-md border'>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t('Local Channel')}</TableHead>
                      <TableHead>{t('Upstream Channel')}</TableHead>
                      <TableHead>{t('Local Name')}</TableHead>
                      <TableHead>{t('Upstream Name')}</TableHead>
                      <TableHead>{t('Status')}</TableHead>
                      <TableHead>{t('Last Error')}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {links.length === 0 ? (
                      <TableRow>
                        <TableCell
                          colSpan={6}
                          className='text-muted-foreground'
                        >
                          {t('No upstream channel links')}
                        </TableCell>
                      </TableRow>
                    ) : (
                      links.map((link) => (
                        <TableRow key={link.id}>
                          <TableCell>#{link.local_channel_id}</TableCell>
                          <TableCell>
                            {link.upstream_channel_id
                              ? `#${link.upstream_channel_id}`
                              : '—'}
                          </TableCell>
                          <TableCell>{link.local_name}</TableCell>
                          <TableCell>{link.upstream_name}</TableCell>
                          <TableCell>{link.sync_status}</TableCell>
                          <TableCell className='max-w-xs truncate'>
                            {link.last_error || '—'}
                          </TableCell>
                        </TableRow>
                      ))
                    )}
                  </TableBody>
                </Table>
              </div>
              <UpstreamSyncPagination
                page={linksPage}
                pageSize={linksPageSize}
                total={linksTotal}
                disabled={linksQuery.isFetching}
                onPageChange={setLinksPage}
                onPageSizeChange={(size) => {
                  setLinksPageSize(size)
                  setLinksPage(1)
                }}
              />
            </>
          )}
        </div>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
