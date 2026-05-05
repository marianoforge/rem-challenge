import { RouterProvider } from 'react-router-dom'
import { ErrorBoundary } from '@/components/shared/ErrorBoundary'
import { Providers } from './providers'
import { router } from './routes'

export function App() {
  return (
    <ErrorBoundary>
      <Providers>
        <RouterProvider router={router} />
      </Providers>
    </ErrorBoundary>
  )
}
