import { Outlet } from 'react-router-dom'
import { Users } from 'lucide-react'

export function Layout() {
  return (
    <div className="min-h-screen bg-slate-50">
      <header className="sticky top-0 z-40 border-b border-indigo-700/20 bg-gradient-to-r from-indigo-700 via-indigo-600 to-violet-600 shadow-lg">
        <div className="container mx-auto flex h-16 items-center justify-between px-6">
          <div className="flex items-center gap-3">
            <div className="flex size-9 items-center justify-center rounded-lg bg-white/15 backdrop-blur ring-1 ring-white/20">
              <Users className="size-5 text-white" />
            </div>
            <div>
              <p className="font-semibold text-white tracking-tight leading-none">
                Candidates
              </p>
              <p className="text-[11px] text-indigo-100/80 mt-0.5">
                Talent pipeline
              </p>
            </div>
          </div>
        </div>
      </header>
      <main className="container mx-auto px-6 py-8">
        <Outlet />
      </main>
    </div>
  )
}
