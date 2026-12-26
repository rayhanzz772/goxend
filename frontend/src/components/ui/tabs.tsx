import * as React from 'react'
import { Tabs as TabsPrimitive } from 'radix-ui'

import { cn } from '../../lib/utils'

const Tabs = TabsPrimitive.Root

function TabsList({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.List>) {
  return (
    <TabsPrimitive.List
      data-slot="tabs-list"
      className={cn(
        'inline-flex h-11 w-fit items-center justify-center gap-1 border-[3px] border-ink bg-paper p-1 shadow-brutal-sm',
        className,
      )}
      {...props}
    />
  )
}

function TabsTrigger({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.Trigger>) {
  return (
    <TabsPrimitive.Trigger
      data-slot="tabs-trigger"
      className={cn(
        'inline-flex h-full items-center justify-center gap-1.5 border-[3px] border-transparent px-3 font-mono text-xs font-bold whitespace-nowrap text-ink/75 transition-[translate,box-shadow,background-color,color] duration-100 hover:text-ink data-[state=active]:border-ink data-[state=active]:bg-primary data-[state=active]:text-ink data-[state=active]:shadow-brutal-sm disabled:pointer-events-none disabled:opacity-50',
        className,
      )}
      {...props}
    />
  )
}

function TabsContent({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.Content>) {
  return <TabsPrimitive.Content data-slot="tabs-content" className={cn('flex-1 outline-none', className)} {...props} />
}

export { Tabs, TabsList, TabsTrigger, TabsContent }
