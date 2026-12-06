// Purpose: Bind native metadata searches and localized command descriptions to Astryx triggers.
// Pattern: UI-owned Astryx trigger adapter with cancellable metadata searches.
// Usage: Composer supplies these trigger definitions to ChatComposerInput.
// Related: webui/src/shared/api/client.ts, webui/src/pages/workspace/ui/composer/composer.tsx.

import type { ChatComposerTrigger } from '@astryxdesign/core/Chat';
import { VStack } from '@astryxdesign/core/Layout';
import {
  createStaticSource,
  type SearchableItem,
  type SearchSource,
  TypeaheadItem,
} from '@astryxdesign/core/Typeahead';
import { useQuery } from '@tanstack/react-query';
import { useEffect, useMemo } from 'react';
import { reportError } from '@/entities/server-session';
import { call } from '@/shared/api';
import { type CopyKey, useLocale } from '@/shared/i18n';
import { referenceToken } from '@/shared/ui/reference-token';

const commandDescriptions: Partial<Record<string, CopyKey>> = {
  '!model': 'commandModel',
  '!language': 'commandLanguage',
  '!permission': 'commandPermission',
  '!dir': 'commandFiles',
  '!team': 'commandTeam',
  '!skills': 'commandSkills',
  '!compact': 'commandCompact',
};

export function useComposerTriggers(workspace: string): ChatComposerTrigger[] {
  const catalog = useQuery({
    queryKey: ['command-catalog'],
    queryFn: async ({ signal }) =>
      (await call('', { commandCatalog: {} }, signal)).commandCatalog?.items ?? [],
  });
  const commands = useMemo(
    () =>
      createStaticSource(
        (catalog.data ?? []).map((item) => {
          const name = item.name ?? '';
          return { id: name, label: name, auxiliaryData: item.description };
        })
      ),
    [catalog.data]
  );
  const skills = useMemo<SearchSource>(() => {
    let controller: AbortController | null = null;
    const search = async (prefix: string) => {
      controller?.abort();
      const owned = new AbortController();
      controller = owned;
      try {
        const reply = await call(workspace, { suggestSkills: { prefix } }, owned.signal);
        return (reply.skills?.items ?? []).slice(0, 8).map((skill) => ({
          id: skill.id || skill.name || '',
          label: skill.name ?? '',
          auxiliaryData: skill.description,
        }));
      } catch (error) {
        if (!owned.signal.aborted) reportError(error);
        return [];
      }
    };
    return { search, bootstrap: () => search(''), cancel: () => controller?.abort() };
  }, [workspace]);
  useEffect(() => () => skills.cancel?.(), [skills]);
  return useMemo(() => {
    return [
      {
        character: '!',
        searchSource: commands,
        renderItem: (item) => <CommandSuggestion item={item} />,
        onSelect: (item) => (item.label.startsWith('!') ? item.label : `!${item.label}`),
      },
      {
        character: '#',
        searchSource: skills,
        renderItem: (item) => suggestion(item, originalDescription(item)),
        onSelect: (item) => referenceToken(`#${item.id}`, `#${item.label}`),
      },
    ];
  }, [commands, skills]);
}

function originalDescription(item: SearchableItem) {
  return typeof item.auxiliaryData === 'string' ? item.auxiliaryData : undefined;
}

function suggestion(item: SearchableItem, description: string | undefined) {
  return (
    <VStack width="100%" gap={0}>
      <TypeaheadItem item={item} description={description} />
    </VStack>
  );
}

function CommandSuggestion({ item }: { item: SearchableItem }) {
  const t = useLocale();
  const key = commandDescriptions[item.id];
  return suggestion(item, key ? t(key) : originalDescription(item));
}
