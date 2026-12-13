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
import { CherryStudio } from '@lobehub/icons'
import { Link } from '@tanstack/react-router'
import { ArrowRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

import { HeroTerminalDemo } from '../hero-terminal-demo'

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

// Stylized three-dots indicator representing "More"
const MoreIcon = () => (
  <svg
    className='text-muted-foreground/60 group-hover:text-foreground size-6 shrink-0 transition-colors'
    viewBox='0 0 24 24'
    fill='none'
    xmlns='http://www.w3.org/2000/svg'
  >
    <circle cx='6' cy='12' r='2' fill='currentColor' />
    <circle cx='12' cy='12' r='2' fill='currentColor' />
    <circle cx='18' cy='12' r='2' fill='currentColor' />
  </svg>
)

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const primary = props.isAuthenticated ? (
    <Button
      size='lg'
      className='group h-11 gap-2 px-6 text-[15px] font-medium'
      render={<Link to='/dashboard' />}
    >
      {t('Go to Dashboard')}
      <ArrowRight className='size-4 transition-transform duration-150 group-hover:translate-x-0.5' />
    </Button>
  ) : (
    <Button
      size='lg'
      className='group h-11 gap-2 px-6 text-[15px] font-medium'
      render={<Link to='/sign-up' />}
    >
      {t('Get Started')}
      <ArrowRight className='size-4 transition-transform duration-150 group-hover:translate-x-0.5' />
    </Button>
  )

  const chip =
    'group flex items-center gap-2 rounded-lg border border-border/70 bg-background px-3.5 py-2 text-[13px] font-medium text-foreground/80 transition-colors hover:text-foreground'

  return (
    <section className='relative overflow-hidden border-b border-border/60'>
      <div className='pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(ellipse_60%_50%_at_70%_0%,color-mix(in_oklch,var(--primary)_10%,transparent)_0%,transparent_70%)]' />
      <div className='mx-auto grid max-w-[1200px] items-center gap-14 px-6 pt-20 pb-16 lg:grid-cols-[1.05fr_1fr] lg:gap-10 lg:pt-24 lg:pb-24'>
        <div className='flex flex-col items-start text-left'>
          <span className='border-primary/25 bg-primary/5 text-primary mb-5 inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-medium'>
            <span className='bg-primary size-1.5 rounded-full' />
            {t('AI Application Infrastructure Foundation')}
          </span>

          <h1 className='text-[clamp(2.6rem,5.4vw,4.25rem)] leading-[1.02] font-extrabold tracking-[-0.045em]'>
            {t('Unified API Gateway for')}
            <br />
            <span className='text-primary'>{t('Vast Range of AI Models')}</span>
          </h1>

          <p className='text-muted-foreground mt-5 max-w-xl text-[17px] leading-relaxed'>
            {t(
              'Access a vast selection of models via a standard, unified API protocol. Power AI applications, manage digital assets, and connect the Future.'
            )}
          </p>

          <div className='mt-8 flex flex-wrap items-center gap-3'>
            {primary}
            {!props.isAuthenticated && (
              <Button
                size='lg'
                variant='outline'
                className='h-11 px-6 text-[15px] font-medium'
                render={<Link to='/pricing' />}
              >
                {t('View Pricing')}
              </Button>
            )}
          </div>

        </div>

        <div className='flex w-full justify-center lg:justify-end'>
          <HeroTerminalDemo className='w-full max-w-xl' />
        </div>
      </div>

      <div className='mx-auto flex max-w-[1200px] flex-wrap items-center gap-2.5 px-6 pb-16'>
        <span className='text-muted-foreground me-2 text-xs font-medium'>
          {t('Supported Applications')}
        </span>
        <a
          href='https://cherry-ai.com'
          target='_blank'
          rel='noopener noreferrer'
          className={chip}
        >
          <CherryStudio.Color size={18} className='shrink-0' />
          <span>Cherry Studio</span>
        </a>
        <a
          href='https://ccswitch.io'
          target='_blank'
          rel='noopener noreferrer'
          className={chip}
        >
          <img
            src='https://ccswitch.io/favicon.png'
            alt='CC Switch'
            className='size-[18px] shrink-0 rounded object-contain'
            onError={(e) => {
              e.currentTarget.style.display = 'none'
              const fallback = e.currentTarget.nextSibling as HTMLElement
              if (fallback) fallback.style.display = 'flex'
            }}
          />
          <span
            style={{ display: 'none' }}
            className='bg-primary/10 text-primary size-[18px] shrink-0 items-center justify-center rounded text-[9px] font-bold'
          >
            CC
          </span>
          <span>CC Switch</span>
        </a>
        <div className={chip + 'cursor-default text-muted-foreground'}>
          <MoreIcon />
          <span>{t('More Apps')}</span>
        </div>
      </div>
    </section>
  )
}
