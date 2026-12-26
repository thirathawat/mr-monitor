import js from '@eslint/js';
import { defineConfig } from 'eslint/config';
import reactHooks from 'eslint-plugin-react-hooks';
import globals from 'globals';
import tseslint from 'typescript-eslint';

const PARENT_FOLDER = {
  regex: '^\\.\\./',
  message: 'Import by absolute path from outside the script folder.',
};

const APP = {
  regex: '^client/',
  message: 'Only the entry point may use the app.',
};

const forbidImports = (...patterns) => ({
  'no-restricted-imports': [
    'error',
    { patterns: [PARENT_FOLDER, ...patterns] },
  ],
});

const forbidOtherModules = (module) => ({
  files: [`src/modules/${module}/**/*.{ts,tsx}`],
  rules: forbidImports(APP, {
    regex: `^modules/(?!(${module}|api)/)`,
    message: `The ${module} module must not import a module other than api.`,
  }),
});

export default defineConfig(
  { ignores: ['dist'] },
  js.configs.recommended,
  tseslint.configs.strict,
  {
    files: ['src/**/*.{ts,tsx}'],
    languageOptions: { globals: globals.browser },
    plugins: { 'react-hooks': reactHooks },
    rules: {
      ...reactHooks.configs.flat.recommended.rules,
      ...forbidImports(),
      'react-hooks/exhaustive-deps': 'error',
      curly: 'error',
    },
  },
  {
    files: ['src/common/**/*.{ts,tsx}'],
    rules: forbidImports({
      regex: '^(client|modules)/',
      message: 'Shared code must not import the app or a module.',
    }),
  },
  ...['api', 'flow', 'queue'].map(forbidOtherModules),
  {
    files: ['src/modules/root/**/*.{ts,tsx}'],
    rules: forbidImports(APP),
  },
  {
    // Playwright wants to see which fixtures a function takes, also when none.
    files: ['e2e/**/*.ts'],
    rules: {
      'no-empty-pattern': ['error', { allowObjectPatternsAsParameters: true }],
    },
  },
  { files: ['*.config.{js,ts}'], languageOptions: { globals: globals.node } },
);
