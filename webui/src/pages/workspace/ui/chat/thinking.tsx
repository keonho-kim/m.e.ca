// Purpose: Present manually expandable reasoning and report when following content can appear.
// Pattern: Shared Astryx content composition.
// Usage: HistoryRow composes streamed and durable reasoning with the same hierarchy.
// Related: webui/src/shared/ui/markdown/index.tsx, webui/src/app/styles/theme.ts.
import { Collapsible } from '@astryxdesign/core/Collapsible';
import { Text } from '@astryxdesign/core/Text';
import { memo, type ReactNode, useEffect, useState } from 'react';
import { useLocale } from '@/shared/i18n';
import { MarkdownText } from '@/shared/ui/markdown';

export const Thinking = memo(function Thinking({
  text,
  streaming = false,
  children,
  onReady,
}: {
  text: string;
  streaming?: boolean;
  children?: ReactNode;
  onReady?: (text: string) => void;
}) {
  const t = useLocale();
  const [open, setOpen] = useState(true);
  useEffect(() => {
    // Closed reasoning and static detail readers have no reveal to wait for.
    if (!open || children != null) onReady?.(text);
  }, [open, children, text, onReady]);
  return (
    <Collapsible
      className="thinking w-full min-w-0"
      data-tone="thinking"
      isOpen={open}
      onOpenChange={setOpen}
      trigger={
        <Text type="supporting" color="secondary">
          {t('thinkingLabel')}
        </Text>
      }
    >
      {open &&
        (children ?? (
          <MarkdownText
            text={text}
            streaming={streaming}
            tone="thinking"
            onRevealComplete={onReady}
          />
        ))}
    </Collapsible>
  );
});
