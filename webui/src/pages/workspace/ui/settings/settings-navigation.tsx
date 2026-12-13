// Purpose: Present the settings sections as a desktop list or compact top selector.
// Pattern: Responsive Astryx navigation composition.
// Usage: Settings owns the selected section and its edit state.
// Related: webui/src/pages/workspace/ui/settings/settings.tsx, webui/src/shared/i18n/index.ts.

import { Icon } from '@astryxdesign/core/Icon';
import { List, ListItem } from '@astryxdesign/core/List';
import { Selector } from '@astryxdesign/core/Selector';
import { Text } from '@astryxdesign/core/Text';
import { Package, Play, Plug } from 'lucide-react';
import { useLocale } from '@/shared/i18n';

type Section = 'model' | 'execution' | 'mcp';
const sections = [
  { id: 'model', icon: Package },
  { id: 'execution', icon: Play },
  { id: 'mcp', icon: Plug },
] as const;

export function SettingsNavigation({
  compact = false,
  tab,
  onChange,
}: {
  compact?: boolean;
  tab: Section;
  onChange: (value: Section) => void;
}) {
  const t = useLocale();
  if (compact)
    return (
      <Selector
        label={t('settingsSection')}
        value={tab}
        options={[...sections.map(({ id }) => ({ value: id, label: t(id) }))]}
        onChange={(value) => {
          if (value === 'model' || value === 'execution' || value === 'mcp') onChange(value);
        }}
      />
    );
  return (
    <List aria-label={t('settings')}>
      {sections.map(({ id, icon }) => (
        <ListItem
          key={id}
          label={<Text>{t(id)}</Text>}
          startContent={<Icon icon={icon} />}
          isSelected={tab === id}
          onClick={() => onChange(id)}
        />
      ))}
    </List>
  );
}
