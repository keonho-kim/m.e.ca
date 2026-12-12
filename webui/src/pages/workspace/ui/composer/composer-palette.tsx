// Purpose: Search browser commands and workspace skill mentions without changing the draft.
// Pattern: On-demand Astryx command palette with a dialog-owned search source.
// Usage: Composer mounts this for its shortcut and menu until selection or dismissal.
// Related: webui/src/pages/workspace/ui/composer/use-composer-triggers.tsx, webui/src/pages/workspace/ui/composer/composer.tsx.
import { CommandPalette, CommandPaletteInput } from '@astryxdesign/core/CommandPalette';
import type { SearchSource } from '@astryxdesign/core/Typeahead';
import { useMemo } from 'react';
import {
  renderSuggestion,
  useSkillSuggestions,
} from '@/pages/workspace/ui/composer/use-composer-triggers';
import { useLocale } from '@/shared/i18n';

export default function ComposerPalette({
  workspace,
  commands,
  select,
  close,
}: {
  workspace: string;
  commands: SearchSource;
  select: (value: string) => void;
  close: () => void;
}) {
  const t = useLocale();
  const skills = useSkillSuggestions(workspace, true);
  const source = useMemo<SearchSource>(() => {
    const search = async (text: string) => {
      const query = text.trim();
      if (query.startsWith('!')) return commands.search(query.slice(1));
      if (query.startsWith('#')) return skills.search(query.slice(1));
      const [actions, mentions] = await Promise.all([commands.search(query), skills.search(query)]);
      return [...actions, ...mentions];
    };
    return { search, bootstrap: () => search(''), cancel: skills.cancel };
  }, [commands, skills]);
  return (
    <CommandPalette
      isOpen
      label={t('commandPalette')}
      input={
        <CommandPaletteInput
          label={t('commandPalette')}
          placeholder={`! ${t('toolCommand')} · # ${t('skills')}`}
        />
      }
      searchSource={source}
      emptySearchText={t('searchEmpty')}
      emptyBootstrapText={t('searchEmpty')}
      renderItem={renderSuggestion}
      onValueChange={select}
      onOpenChange={(open) => {
        if (!open) close();
      }}
    />
  );
}
