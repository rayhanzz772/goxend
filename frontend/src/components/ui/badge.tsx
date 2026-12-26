import { cva, type VariantProps } from 'class-variance-authority'
import * as React from 'react'

import { cn } from '../../lib/utils'

const badgeVariants = cva(
  'inline-flex w-fit shrink-0 items-center gap-1 border-[3px] border-ink px-2 py-0.5 font-mono text-[11px] font-bold whitespace-nowrap',
  {
    variants: {
      variant: {
        orange: 'bg-primary text-ink',
        blue: 'bg-accent text-surface',
        paper: 'bg-surface text-ink',
        ink: 'bg-ink text-surface',
        outline: 'bg-surface text-ink',
        muted: 'bg-paper text-ink',
      },
    },
    defaultVariants: {
      variant: 'paper',
    },
  },
)

function Badge({
  className,
  variant,
  ...props
}: React.ComponentProps<'span'> & VariantProps<typeof badgeVariants>) {
  return <span data-slot="badge" className={cn(badgeVariants({ variant }), className)} {...props} />
}

export { Badge, badgeVariants }
