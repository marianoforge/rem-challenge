import { createBrowserRouter } from 'react-router-dom'
import { Layout } from './Layout'

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      {
        path: '/',
        lazy: () =>
          import('../features/candidates/pages/CandidatesListPage').then((m) => ({
            Component: m.CandidatesListPage,
          })),
      },
    ],
  },
])
