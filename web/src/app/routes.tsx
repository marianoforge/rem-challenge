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
      {
        path: '/candidates/new',
        lazy: () =>
          import('../features/candidates/pages/CandidateFormPage').then((m) => ({
            Component: () => <m.CandidateFormPage mode="create" />,
          })),
      },
      {
        path: '/candidates/:id',
        lazy: () =>
          import('../features/candidates/pages/CandidateDetailPage').then((m) => ({
            Component: m.CandidateDetailPage,
          })),
      },
      {
        path: '/candidates/:id/edit',
        lazy: () =>
          import('../features/candidates/pages/CandidateFormPage').then((m) => ({
            Component: () => <m.CandidateFormPage mode="edit" />,
          })),
      },
    ],
  },
])
