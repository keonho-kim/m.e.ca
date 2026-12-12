// Purpose: Preserve complete Markdown syntax when a streamed document becomes final.
// Pattern: Public Astryx parser contract tests.
// Usage: bun test src/shared/ui/markdown/parser-finalization.test.ts.
// Related: webui/patches/@astryxdesign%2Fcore@0.7.23.patch, webui/e2e/chat/thinking-presentation.cross.spec.ts.
import { expect, test } from 'bun:test';
import {
  createIncrementalState,
  parseMarkdown,
  parseMarkdownIncremental,
} from '@astryxdesign/core/Markdown/parser';
import {
  createMarkdownPlugin,
  type MarkdownExtensionNode,
} from '@astryxdesign/core/Markdown/plugins';

const cases = [
  ['literal brackets', 'Review [TODO]'],
  ['unclosed link', 'Review [link'],
  ['unclosed emphasis', '**unfinished'],
  ['empty list item', 'paragraph\n\n- '],
  ['ordered list tail', '1. first\n2. '],
  ['open fence', '```js\nconst a = 1;\n'],
  ['closed fence', '```js\nconst a = 1;\n```'],
  ['table tail', '| a | b |\n| --- | --- |\n| value |'],
  ['table candidate', 'head\n\n| a | b |'],
  ['references', '[link][id]\n\n[id]: https://example.com'],
  ['Unicode and CRLF', '# 한글\r\n\r\n이모지 👩‍💻와 **강조**\r\n'],
] as const;

for (const [name, source] of cases) {
  test(`final streaming snapshot preserves ${name}`, () => {
    const state = createIncrementalState();
    const options = { sourceRanges: true };
    for (let end = 1; end <= source.length; end += 7) {
      parseMarkdownIncremental(source.slice(0, end), state, options);
    }
    const result = parseMarkdownIncremental(source, state, { ...options, isFinal: true });
    expect(result).toEqual(parseMarkdown(source, options));
  });
}

test('a finalized parser accepts a replacement document without retaining earlier blocks', () => {
  const state = createIncrementalState();
  const options = { sourceRanges: true, isFinal: true };
  parseMarkdownIncremental('## Original\n\nOld **content**.\n\n- item', state, options);
  const replacement = '## Replaced\n\nDifferent **content**.';
  expect(parseMarkdownIncremental(replacement, state, options)).toEqual(
    parseMarkdown(replacement, options)
  );
});

test('finalization retains settled built-in blocks for long document projections', () => {
  const source = 'First **settled** paragraph.\n\nSecond settled paragraph.\n\nTail';
  const state = createIncrementalState();
  const streaming = parseMarkdownIncremental(source, state);
  const final = parseMarkdownIncremental(`${source} complete.`, state, { isFinal: true });
  expect(final).toEqual(parseMarkdown(`${source} complete.`));
  expect(final[0]).toBe(streaming[0]);
  expect(final[1]).toBe(streaming[1]);
});

test('finalization gives syntax extensions the complete final document', () => {
  type Node = MarkdownExtensionNode<'completion-probe', 'marker', { final: boolean }, 'inline'>;
  const plugin = createMarkdownPlugin<'completion-probe', Node>({
    name: 'completion-probe',
    apiVersion: 1,
    parseKey: 'marker',
    syntax: {
      inline: [
        {
          startsWith: ['@'],
          maxSpan: 1,
          tokenize: ({ offset, isFinal }) => ({
            status: 'match',
            end: offset + 1,
            node: {
              type: 'extension',
              plugin: 'completion-probe',
              name: 'marker',
              display: 'inline',
              data: { final: isFinal },
            },
          }),
        },
      ],
    },
    renderers: { marker: { render: () => null, toText: (node) => String(node.data.final) } },
  });
  const source = '@ early marker\n\nsecond paragraph\n\nlast paragraph';
  const state = createIncrementalState();
  const options = { plugins: [plugin] as const };
  const streaming = parseMarkdownIncremental<typeof options.plugins>(source, state, options);
  const final = parseMarkdownIncremental<typeof options.plugins>(source, state, {
    ...options,
    isFinal: true,
  });
  expect(final).toEqual(parseMarkdown(source, options));
  expect(final).not.toEqual(streaming);
});
