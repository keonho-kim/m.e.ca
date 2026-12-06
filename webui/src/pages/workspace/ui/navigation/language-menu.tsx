// Purpose: Change the global interface language from a compact work-area toolbar menu.
// Pattern: Astryx action menu with one owned settings write.
// Usage: WorkspaceToolbar and !language open this same control.
// Related: webui/src/pages/workspace/model/commands.ts, webui/src/entities/server-session/model/session.ts.

import { DropdownMenu, DropdownMenuItem } from '@astryxdesign/core/DropdownMenu';
import { Icon } from '@astryxdesign/core/Icon';
import { IconButton } from '@astryxdesign/core/IconButton';
import { useLocale as useAstryxLocale } from '@astryxdesign/core/i18n';
import { Tooltip } from '@astryxdesign/core/Tooltip';
import { Languages } from 'lucide-react';
import { useRef, useState } from 'react';
import {
  dismissNotice,
  reportError,
  setServerLanguage,
  useServerSession,
} from '@/entities/server-session';
import { useWorkspaceStore } from '@/pages/workspace/model/store';
import { call, queries } from '@/shared/api';
import { languageCode, languages, loadCatalog, useLocale } from '@/shared/i18n';
import { ApiError, failure } from '@/shared/lib/errors';

export function LanguageMenu() {
  const t = useLocale();
  const language = useServerSession((state) => state.language);
  const locale = useAstryxLocale();
  const open = useWorkspaceStore((state) => state.languageMenu);
  const target = useWorkspaceStore((state) => state.selection);
  const pending = useRef(false);
  const [busy, setBusy] = useState(false);
  const choose = async (value: string) => {
    if (pending.current || !['auto', ...languages.map((entry) => entry.value)].includes(value))
      return;
    if (value === language && languageCode(value) === locale) return;
    pending.current = true;
    setBusy(true);
    try {
      try {
        await loadCatalog(languageCode(value));
      } catch {
        throw failure('locale_load');
      }
      await call(target.workspace, { setSettings: { language: value } });
      setServerLanguage(value);
      const notice = useServerSession.getState().notice;
      if (notice instanceof ApiError && notice.code === 'locale_load' && !notice.rejected)
        dismissNotice();
      void queries.invalidateQueries({ queryKey: ['capabilities'] });
    } catch (error) {
      reportError(error);
    } finally {
      pending.current = false;
      setBusy(false);
    }
  };
  return (
    <DropdownMenu
      presentation="popover"
      alignment="end"
      menuWidth={192}
      isMenuOpen={open}
      onOpenChange={(value) => useWorkspaceStore.getState().set({ languageMenu: value })}
      renderTrigger={(props) => (
        <Tooltip content={t('language')}>
          <IconButton
            {...props}
            label={t('language')}
            variant="ghost"
            icon={<Icon icon={Languages} />}
          />
        </Tooltip>
      )}
    >
      {[{ value: 'auto', locale, label: t('system') }, ...languages].map(
        ({ value, locale, label }) => (
          <DropdownMenuItem
            key={value}
            label={label}
            ref={(element) => {
              // Astryx exposes its row ref rather than a lang prop.
              if (element) element.lang = locale;
            }}
            aria-current={value === language ? 'true' : undefined}
            endContent={value === language ? <Icon icon="check" size="sm" /> : undefined}
            isDisabled={busy}
            onClick={() => {
              void choose(value);
            }}
          />
        )
      )}
    </DropdownMenu>
  );
}
