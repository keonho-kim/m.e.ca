// Purpose: Retain focused, edited and dragged rows by identity during native virtual scrolling.
// Pattern: Synchronous focus admission with React publication and stable virtual keys.
// Usage: Workspace virtualizers share this range owner; each view releases it on unmount.
// Related: webui/src/shared/ui/virtual-window/index.tsx, webui/src/pages/workspace/ui/navigation/session-list.tsx.
import { defaultRangeExtractor, type Range } from '@tanstack/react-virtual';
import { useCallback, useRef, useState } from 'react';

type Key = string | number;
const none: readonly Key[] = [];

export function useFocusedRange(keys: readonly Key[], pinned: readonly Key[] = none) {
  const current = useRef<Key | null>(null);
  const [published, publish] = useState<Key | null>(null);
  const setFocused = useCallback((key: Key | null) => {
    if (current.current === key) return;
    // WebKit can deliver scrolling before React commits the focus event.
    current.current = key;
    publish(key);
  }, []);
  const rangeExtractor = useCallback(
    (range: Range) => {
      const values = defaultRangeExtractor(range);
      for (const key of [current.current, ...pinned]) {
        const index = key === null ? -1 : keys.indexOf(key);
        if (index >= 0 && index < range.count && !values.includes(index)) values.push(index);
      }
      return values.sort((left, right) => left - right);
      // Publication also invalidates the virtualizer's memoized range without a scroll event.
    },
    [keys, pinned, published]
  );
  return { rangeExtractor, setFocused };
}
