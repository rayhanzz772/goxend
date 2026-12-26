import { cva, type VariantProps } from 'class-variance-authority'
import * as React from 'react'

import { cn } from '../../lib/utils'

const cardVariants = cva(
  'border-[3px] border-ink shadow-brutal transition-[translate,box-shadow] duration-100 hover:translate-x-[3px] hover:translate-y-[3px] hover:shadow-brutal-sm',
  {
    variants: {
      tone: {
        paper: 'bg-surface text-ink',
        orange: 'bg-primary text-ink',
        blue: 'bg-accent text-surface',
      },
    },
    defaultVariants: {
      tone: 'paper',
    },
  },
)

function Card({
  className,
  tone,
  ...props
}: React.ComponentProps<'section'> & VariantProps<typeof cardVariants>) {
  return <section data-slot="card" className={cn(cardVariants({ tone }), className)} {...props} />
}

function CardHeader({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="card-header" className={cn('flex items-start justify-between gap-3', className)} {...props} />
}

function CardTitle({ className, ...props }: React.ComponentProps<'h2'>) {
  return (
    <h2
      data-slot="card-title"
      className={cn('font-display text-xl leading-[1.05] font-black uppercase', className)}
      {...props}
    />
  )
}

function CardDescription({ className, ...props }: React.ComponentProps<'p'>) {
  return <p data-slot="card-description" className={cn('font-mono text-xs text-ink/80', className)} {...props} />
}

function CardContent({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="card-content" className={cn('', className)} {...props} />
}

function CardFooter({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="card-footer" className={cn('flex items-center gap-3', className)} {...props} />
}

export { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter, cardVariants }
