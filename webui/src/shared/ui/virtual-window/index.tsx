// Purpose: Place visible and retained virtual rows in document flow with measured gaps.
// Pattern: Sparse presentation window with no positioning layer or extra row wrapper.
// Usage: Workspace conversation, file, skill and follow-up lists supply their own rows.
// Related: webui/src/pages/workspace/ui/focused-range.ts, webui/src/app/styles/layout-theme.ts.
import { VStack } from '@astryxdesign/core/Layout';
import type { VirtualItem } from '@tanstack/react-virtual';
import { Fragment, type ReactNode } from 'react';

export function VirtualWindow({
  window,
  total,
  spacerAs = 'div',
  children,
}: {
  window: readonly VirtualItem[];
  total: number;
  spacerAs?: 'div' | 'li';
  children: (row: VirtualItem) => ReactNode;
}) {
  return (
    <>
      {window.map((row, index) => {
        const gap = Math.max(0, row.start - (window[index - 1]?.end ?? 0));
        return (
          <Fragment key={row.key}>
            {gap > 0 && <Spacer as={spacerAs} height={gap} />}
            {children(row)}
          </Fragment>
        );
      })}
      <Spacer as={spacerAs} height={Math.max(0, total - (window.at(-1)?.end ?? 0))} />
    </>
  );
}

function Spacer({ as, height }: { as: 'div' | 'li'; height: number }) {
  return (
    <VStack
      as={as}
      height={height}
      gap={0}
      aria-hidden
      data-virtual-spacer
      role={as === 'li' ? 'presentation' : undefined}
    />
  );
}
