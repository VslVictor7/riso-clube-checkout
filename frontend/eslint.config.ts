import js from '@eslint/js'
import { defineConfig, globalIgnores } from 'eslint/config'
import reactHooks from 'eslint-plugin-react-hooks'
import noUnnecessaryEffect from 'eslint-plugin-react-you-might-not-need-an-effect'
import globals from 'globals'
import tseslint from 'typescript-eslint'

export default defineConfig(
  globalIgnores(['dist', 'src/shared/api/generated.ts']),
  {
    files: ['**/*.{ts,tsx}'],
    extends: [js.configs.recommended, tseslint.configs.recommended],
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    extends: [reactHooks.configs.flat.recommended],
    languageOptions: { globals: globals.browser },
    plugins: { 'react-you-might-not-need-an-effect': noUnnecessaryEffect },
    rules: noUnnecessaryEffect.configs.recommended.rules,
  },
  {
    files: ['*.config.ts'],
    languageOptions: { globals: globals.node },
  },
)
