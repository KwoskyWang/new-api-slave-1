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
import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'

type AuthLayoutProps = {
  children: React.ReactNode
}

export function AuthLayout({ children }: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()

  return (
    <div className='bg-muted flex min-h-svh flex-col items-center justify-center px-4 py-10'>
      <Link
        to='/'
        className='mb-8 flex flex-col items-center gap-3 transition-opacity hover:opacity-80'
      >
        <div className='relative size-14'>
          {loading ? (
            <Skeleton className='absolute inset-0 rounded-2xl' />
          ) : (
            <img
              src={logo}
              alt={t('Logo')}
              className='size-14 rounded-2xl object-cover shadow-[0_4px_16px_rgba(0,0,0,0.12)]'
            />
          )}
        </div>
        {loading ? (
          <Skeleton className='h-6 w-24' />
        ) : (
          <h1 className='text-xl font-semibold tracking-tight'>{systemName}</h1>
        )}
      </Link>
      <div className='bg-card w-full max-w-[440px] rounded-xl p-8 shadow-[0_8px_40px_rgba(0,0,0,0.08)] sm:p-10'>
        {children}
      </div>
    </div>
  )
}
