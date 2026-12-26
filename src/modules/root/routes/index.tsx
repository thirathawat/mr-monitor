import type { RouteObject } from 'react-router';
import QueuePage from 'modules/queue/pages/QueuePage';
import Shell from 'modules/root/components/Shell';
import ErrorPage from 'modules/root/pages/ErrorPage';
import NotFoundPage from 'modules/root/pages/NotFoundPage';
import { SitePath } from 'modules/root/paths';

const routes: RouteObject[] = [
  {
    element: <Shell />,
    children: [
      {
        errorElement: <ErrorPage />,
        children: [
          { path: SitePath.Queue, element: <QueuePage /> },
          { path: '*', element: <NotFoundPage /> },
        ],
      },
    ],
  },
];

export default routes;
