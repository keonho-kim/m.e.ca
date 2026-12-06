// Purpose: Present MECA's geometric lettering as an accessible connection-screen heading.
// Pattern: Shared brand presentation with font-independent vector artwork.
// Usage: Login and connection loading share this accessible heading.
// Related: webui/src/pages/connect/ui/connect-page.tsx, webui/src/pages/connect/ui/connection-loading.tsx.

import { Heading } from '@astryxdesign/core/Heading';
import { Icon } from '@astryxdesign/core/Icon';
import WordmarkGlyph from '@/shared/ui/wordmark/wordmark.svg?react';

export function Wordmark() {
  return (
    <Heading level={1} aria-label="MECA">
      <Icon icon={WordmarkGlyph} data-brand="wordmark" />
    </Heading>
  );
}
