import { useState } from 'react';
import { createBrowserRouter } from 'react-router';
import { RouterProvider } from 'react-router/dom';
import routes from 'modules/root/routes';

export default function App() {
  const [router] = useState(() => createBrowserRouter(routes));

  return <RouterProvider router={router} />;
}
