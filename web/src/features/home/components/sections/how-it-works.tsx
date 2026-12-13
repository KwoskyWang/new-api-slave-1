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
import { Settings, Zap, BarChart3 } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'

export function HowItWorks() {
  const { t } = useTranslation()

  const steps = [
    {
      num: '1',
      title: t('Configure'),
      desc: t(
        'Add your API keys, set up channels and configure access permissions'
      ),
      icon: <Settings className='size-8' strokeWidth={1.25} />,
    },
    {
      num: '2',
      title: t('Connect'),
      desc: t(
        'Connect through OpenAI, Claude, Gemini, and other compatible API routes'
      ),
      icon: <Zap className='size-8' strokeWidth={1.25} />,
    },
    {
      num: '3',
      title: t('Monitor'),
      desc: t('Track usage, costs and performance with real-time analytics'),
      icon: <BarChart3 className='size-8' strokeWidth={1.25} />,
    },
  ]

  return (
    <section className='relative z-10 border-b border-border/60 px-6 py-20 md:py-28'>
      <div className='mx-auto max-w-[1200px]'>
        <AnimateInView className='mb-12 text-center md:mb-16'>
          <p className='text-primary mb-2 text-xs font-semibold tracking-wide uppercase'>
            {t('How It Works')}
          </p>
          <h2 className='text-3xl leading-[1.1] font-bold tracking-[-0.035em] md:text-5xl'>
            {t('Three steps to get started')}
          </h2>
        </AnimateInView>

        <div className='grid gap-4 md:grid-cols-3'>
          {steps.map((step, i) => (
            <AnimateInView
              key={step.num}
              delay={i * 150}
              animation='fade-up'
              className='border-border/70 bg-card flex flex-col items-start rounded-xl border p-6 md:p-7'
            >
              <div className='text-primary mb-6 flex items-center gap-3'>
                {step.icon}
                <span className='text-muted-foreground text-sm font-medium tabular-nums'>
                  {step.num}
                </span>
              </div>
              <h3 className='mb-2 text-lg font-semibold tracking-[-0.02em]'>
                {step.title}
              </h3>
              <p className='text-muted-foreground text-sm leading-relaxed'>
                {step.desc}
              </p>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
