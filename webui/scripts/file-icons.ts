// Purpose: Extract selected MUI Material glyphs into SVG source assets.
// Pattern: Build-time asset adapter with a pinned upstream license.
// Usage: The check/build scripts generate the file icon module before TypeScript compilation.
// Related: webui/src/shared/ui/file-icon/index.tsx, webui/scripts/notices.ts.
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { createElement } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';

const names = {
  code: 'CodeOutlined',
  javascript: 'JavascriptOutlined',
  html: 'HtmlOutlined',
  css: 'CssOutlined',
  framework: 'IntegrationInstructionsOutlined',
  coffee: 'CoffeeOutlined',
  data: 'DataObjectOutlined',
  document: 'ArticleOutlined',
  php: 'PhpOutlined',
  schema: 'SchemaOutlined',
  database: 'StorageOutlined',
  terminal: 'TerminalOutlined',
  file: 'DescriptionOutlined',
};
const directory = fileURLToPath(new URL('../src/shared/ui/file-icon/generated/', import.meta.url));
await mkdir(directory, { recursive: true });
async function write(name: string, value: string) {
  const target = `${directory}/${name}`;
  if ((await readFile(target, 'utf8').catch(() => '')) !== value) await writeFile(target, value);
}
const imports: string[] = [];
for (const [name, source] of Object.entries(names)) {
  const module = await import(`@mui/icons-material/${source}`);
  const markup = renderToStaticMarkup(createElement(module.default));
  const svg = markup.match(/<svg\b[^>]*viewBox="([^"]+)"[^>]*>([\s\S]*?)<\/svg>/);
  if (!svg || /<(?!\/?(?:path|g|circle|rect|polygon|polyline|line|ellipse)\b)/.test(svg[2] ?? ''))
    throw Error(`Unsupported SVG shape: ${source}`);
  await write(
    `${name}.svg`,
    `<!-- Generated from @mui/icons-material/${source}; MIT. -->\n` +
      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${svg[1]}" fill="currentColor">${svg[2]}</svg>\n`
  );
  imports.push(`import ${name} from '@/shared/ui/file-icon/generated/${name}.svg?react';`);
}
await write(
  'index.ts',
  `// Purpose: Expose selected upstream Material SVG assets without their styling runtime.
// Pattern: Generated asset catalog; do not edit.
// Usage: FileIcon renders these build-time SVG components through Astryx Icon.
// Related: webui/scripts/file-icons.ts, webui/src/shared/ui/file-icon/index.tsx.
// Source: @mui/icons-material; MIT license is included in distributed browser notices.
${imports.sort().join('\n')}
export const fileGlyphs = {
${Object.keys(names)
  .map((name) => `  ${name},`)
  .join('\n')}
};\n`
);
