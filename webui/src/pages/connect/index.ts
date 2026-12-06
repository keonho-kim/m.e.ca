// Purpose: Load the connection form only when authentication requires it.
// Pattern: Lazy FSD page public API with eager startup feedback.
// Usage: App owns the form's Suspense boundary and session restoration.
// Related: webui/src/pages/connect/ui/connect-page.tsx, webui/src/app/routes/application.tsx.

import { lazy } from 'react';

export const Login = lazy(() =>
  import('@/pages/connect/ui/connect-page').then((module) => ({ default: module.Login }))
);
export { ConnectionLoading } from '@/pages/connect/ui/connection-loading';
