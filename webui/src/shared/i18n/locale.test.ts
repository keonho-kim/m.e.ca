// Purpose: Verify supported interface preferences and ordered browser locale negotiation.
// Pattern: Deterministic locale boundary tests.
// Usage: Bun runs this with shared interface tests.
// Related: webui/src/shared/i18n/index.ts, webui/src/app/main.tsx.
import { expect, test } from 'bun:test';
import { languageCode } from '@/shared/i18n';

test('interface preferences resolve to the catalog and formatting locale', () => {
  for (const [preference, locale] of [
    ['en', 'en'],
    ['ko', 'ko-KR'],
    ['zh-CN', 'zh-CN'],
    ['ja', 'ja-JP'],
    ['fr', 'fr-FR'],
    ['de', 'de-DE'],
    ['es', 'es-ES'],
    ['pt-BR', 'pt-BR'],
  ] as const)
    expect(languageCode(preference)).toBe(locale);
});

test('automatic language selection respects browser preference order and falls back safely', () => {
  expect(languageCode('auto', ['ru-RU', 'fr-CA', 'ko-KR'])).toBe('fr-FR');
  expect(languageCode('auto', ['ja-JP', 'en-US'])).toBe('ja-JP');
  expect(languageCode('auto', ['zh-Hans-SG'])).toBe('zh-CN');
  expect(languageCode('auto', ['pt-PT'])).toBe('pt-BR');
  expect(languageCode('auto', ['invalid_tag', 'ru-RU'])).toBe('en');
  expect(languageCode('auto', [])).toBe('en');
});
