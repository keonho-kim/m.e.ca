// Purpose: Publish complete locale catalogs without allowing stale loads to change the interface.
// Pattern: Presentation resource ownership.
// Usage: Root reads the active catalog; session language changes activate it.
// Related: webui/src/shared/i18n/catalogs.ts, webui/src/entities/server-session/model/session.ts.
import { create } from 'zustand';
import {
  englishCatalog,
  koreanCatalog,
  type LocaleCatalog,
  loadCatalog,
} from '@/shared/i18n/catalogs';
import { languageCode } from '@/shared/i18n/locales';

export const useTranslationCatalog = create<LocaleCatalog>(() =>
  languageCode('auto') === 'ko-KR' ? koreanCatalog : englishCatalog
);
let generation = 0;

export async function activateLanguage(preference: string) {
  const request = ++generation;
  try {
    const next = await loadCatalog(languageCode(preference));
    if (request === generation) useTranslationCatalog.setState(next, true);
  } catch (error) {
    if (request === generation) throw error;
  }
}
