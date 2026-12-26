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
    regex: `^modules/(?!${module}/)`,
    message: `The ${module} module must not import another module.`,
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
  forbidOtherModules('queue'),
  {
    files: ['src/modules/root/**/*.{ts,tsx}'],
    rules: forbidImports(APP),
  },
  { files: ['*.config.{js,ts}'], languageOptions: { globals: globals.node } },
);
