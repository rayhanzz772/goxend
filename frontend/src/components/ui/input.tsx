import * as React from 'react'

import { cn } from '../../lib/utils'

function Input({ className, type, ...props }: React.ComponentProps<'input'>) {
  return (
    <input
      type={type}
      data-slot="input"
      className={cn(
        'flex h-11 w-full min-w-0 border-[3px] border-ink bg-surface px-3 py-2 text-base text-ink shadow-brutal-sm transition-[box-shadow,translate] duration-100 placeholder:text-ink/50 selection:bg-primary selection:text-ink focus-visible:translate-x-[3px] focus-visible:translate-y-[3px] focus-visible:shadow-none disabled:cursor-not-allowed disabled:opacity-50 file:border-0 file:bg-transparent file:text-sm file:font-bold file:text-ink md:text-sm',
        className,
      )}
      {...props}
    />
  )
}

export { Input }
