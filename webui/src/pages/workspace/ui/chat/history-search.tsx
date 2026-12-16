// Purpose: Search server-owned narrative pages and navigate directly to a matching record.
// Pattern: Cancellable, bounded result dialog using Astryx controls.
// Usage: Chat keeps matching detail offsets when opening results in its own transcript.
// Related: internal/serverapi/history_search.go, webui/src/pages/workspace/ui/chat/chat.tsx.
import { Banner } from '@astryxdesign/core/Banner';
import { Button } from '@astryxdesign/core/Button';
import { Dialog, DialogHeader } from '@astryxdesign/core/Dialog';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { List, ListItem } from '@astryxdesign/core/List';
import { ScrollableArea } from '@astryxdesign/core/ScrollableArea';
import { Text } from '@astryxdesign/core/Text';
import { TextInput } from '@astryxdesign/core/TextInput';
import { useInfiniteQuery } from '@tanstack/react-query';
import { useState } from 'react';
import type { Target } from '@/pages/workspace/model/store';
import { call, type DetailRequestJson, type HistoryMatchJson } from '@/shared/api';
import { useLocale } from '@/shared/i18n';
import { describeError } from '@/shared/lib/errors';

export function HistorySearch({
  target,
  select,
  close,
}: {
  target: Target;
  select: (source: DetailRequestJson) => void;
  close: () => void;
}) {
  const t = useLocale(),
    [input, setInput] = useState(''),
    [query, setQuery] = useState('');
  const results = useInfiniteQuery({
    queryKey: ['history-search', target.workspace, target.session, query],
    initialPageParam: { cursor: '', hits: [] as HistoryMatchJson[] },
    enabled: !!query,
    maxPages: 1,
    refetchOnReconnect: false,
    gcTime: 0,
    queryFn: async ({ pageParam, signal }) => {
      const page = (
        await call(
          target.workspace,
          { searchHistory: { sessionId: target.session, query, cursor: pageParam.cursor } },
          signal
        )
      ).historyMatches;
      // The scan cursor advances even on empty pages. Retain only the latest hits.
      const items = page.items?.length
        ? [...pageParam.hits, ...page.items].slice(-128)
        : pageParam.hits;
      return { cursor: page.cursor, items };
    },
    getNextPageParam: (page) =>
      page.cursor ? { cursor: page.cursor, hits: page.items } : undefined,
  });
  const items = results.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <Dialog
      isOpen
      width={720}
      purpose="form"
      onOpenChange={(open) => {
        if (!open) close();
      }}
    >
      <DialogHeader title={t('searchConversation')} onOpenChange={close} />
      <VStack gap={4} padding={4}>
        <HStack
          as="form"
          gap={3}
          onSubmit={(event) => {
            event.preventDefault();
            setQuery(input.trim());
          }}
        >
          <TextInput
            type="search"
            label={t('searchConversation')}
            value={input}
            onChange={setInput}
            hasAutoFocus
            isRequired
            width="100%"
          />
          <Button type="submit" label={t('search')} isDisabled={!input.trim()} />
        </HStack>
        <Text type="supporting" color="secondary">
          {t('searchScope')}
        </Text>
        {results.error && <Banner status="error" title={describeError(results.error, t)} />}
        <ScrollableArea label={t('searchResults')} height="min(45dvh, 28rem)">
          <List>
            {items.map((item) => (
              <ListItem
                key={`${item.sequence}:${item.thinking}`}
                label={<Text data-content="literal">{item.excerpt}</Text>}
                onClick={() => {
                  select({
                    historySequence: item.sequence,
                    view: item.thinking ? 'THINKING' : 'TEXT',
                    offset: item.offset,
                    revision: item.revision,
                  });
                  close();
                }}
              />
            ))}
          </List>
        </ScrollableArea>
        {!!query && !results.isFetching && !items.length && (
          <Text>{t(results.hasNextPage ? 'searchContinue' : 'searchEmpty')}</Text>
        )}
        <HStack justify="end" gap={3}>
          {results.error && (
            <Button
              label={t('retry')}
              onClick={() => {
                if (results.isFetchNextPageError) void results.fetchNextPage();
                else void results.refetch();
              }}
            />
          )}
          <Button
            label={t('searchContinue')}
            isLoading={results.isFetching}
            isDisabled={!results.hasNextPage || results.isFetching}
            onClick={() => results.fetchNextPage()}
          />
        </HStack>
      </VStack>
    </Dialog>
  );
}
