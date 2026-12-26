const ITEMS = [
  'GOBRIDGE',
  'LOCAL WIRELESS FILE TRANSFER',
  'NO CLOUD',
  'NO USB',
  'SAME NETWORK ONLY',
  'PORT 8787',
]

function Strip({ hidden = false }: { hidden?: boolean }) {
  return (
    <span aria-hidden={hidden} className="flex shrink-0 items-center gap-6 pr-6">
      {ITEMS.map((item) => (
        <span key={item} className="flex shrink-0 items-center gap-6">
          {item}
          <span aria-hidden="true">///</span>
        </span>
      ))}
    </span>
  )
}

export default function SafetyMarquee() {
  return (
    <div className="w-full overflow-hidden border-b-[3px] border-ink bg-primary py-2 font-mono text-base font-bold uppercase text-ink">
      <div className="marquee-track">
        <Strip />
        <Strip hidden />
      </div>
    </div>
  )
}
