// Purpose: Compile the browser SPA, bound initial chunks and emit optional bundle analysis.
// Pattern: Build configuration.
// Usage: bun run dev/build from webui/.
// Related: webui/scripts/package.ts, internal/webui/assets.go.

import { fileURLToPath } from 'node:url';
import babel from '@rolldown/plugin-babel';
import react, { reactCompilerPreset } from '@vitejs/plugin-react';
import { visualizer } from 'rollup-plugin-visualizer';
import { defineConfig } from 'vite';
import svgr from 'vite-plugin-svgr';
import { browserBuildID } from '#build/build-id';
import { runtimeNotices } from '#build/notices';

const astryx = /node_modules[\\/]@astryxdesign[\\/]/;
const tanstack = /node_modules[\\/]@tanstack[\\/]/;

export default defineConfig(({ mode }) => {
  const buildID = browserBuildID();
  return {
    base: '/ui/',
    define: { __MECA_UI_BUILD__: JSON.stringify(buildID) },
    plugins: [
      {
        name: 'meca-build-id',
        generateBundle() {
          this.emitFile({
            type: 'asset',
            fileName: 'build.json',
            source: JSON.stringify({ id: buildID }),
          });
        },
      },
      svgr({ svgrOptions: { svgo: false, dimensions: false, expandProps: 'end' } }),
      react(),
      babel({ presets: [reactCompilerPreset({ target: '19' })] }),
      runtimeNotices(),
      mode === 'analyze' &&
        visualizer({
          filename: '.cache/bundle-analysis.html',
          gzipSize: true,
          open: false,
        }),
    ],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@assets': fileURLToPath(new URL('./public', import.meta.url)),
      },
    },
    server: { proxy: { '/v1': 'http://127.0.0.1:8787' } },
    build: {
      target: 'es2022',
      sourcemap: false,
      assetsInlineLimit: 0,
      rolldownOptions: {
        output: {
          codeSplitting: {
            // Claim React and shared packages before Rolldown follows each library's imports.
            groups: [
              {
                name: 'react',
                test: /node_modules[\\/](?:react|react-dom|scheduler)[\\/]/,
                tags: ['$initial'],
                priority: 2,
              },
              {
                name: 'initial-deps',
                test: (id) =>
                  /node_modules[\\/]/.test(id) && !astryx.test(id) && !tanstack.test(id),
                tags: ['$initial'],
                priority: 1,
              },
              { name: 'astryx', test: astryx, tags: ['$initial'] },
              { name: 'tanstack', test: tanstack, tags: ['$initial'] },
              // Share startup translations, session and recovery code without pulling in lazy views.
              {
                name: 'startup-shared',
                test: /[\\/]src[\\/](?:shared|entities)[\\/]/,
                tags: ['$initial'],
              },
            ],
          },
        },
      },
    },
  };
});
