import prettier from 'eslint-config-prettier/flat'
import vue from 'eslint-plugin-vue'
import { defineConfig } from 'eslint/config'
import tseslint from 'typescript-eslint'

const layers = ['atoms', 'molecules', 'organisms', 'templates', 'pages']

const onlyUseLowerLayers = layers.map((layer, i) => ({
  files: [`src/components/${layer}/**`, `src/${layer}/**`],
  rules: {
    'no-restricted-imports': [
      'error',
      {
        patterns: layers
          .slice(i + 1)
          .map((higher) => ({ group: [`**/${higher}/*`], message: `${layer} cannot use ${higher}` })),
      },
    ],
  },
}))

export default defineConfig(
  { ignores: ['dist', 'coverage'] },
  tseslint.configs.strictTypeChecked,
  vue.configs['flat/recommended'],
  {
    languageOptions: {
      parserOptions: { parser: tseslint.parser, projectService: true, extraFileExtensions: ['.vue'] },
    },
    rules: {
      complexity: ['error', 10],
      eqeqeq: 'error',
      'max-depth': ['error', 3],
      'max-lines': ['error', { max: 250, skipBlankLines: true }],
      'max-lines-per-function': ['error', { max: 60, skipBlankLines: true }],
      'no-console': 'error',
      'vue/block-lang': ['error', { script: { lang: 'ts' } }],
      'vue/no-v-html': 'error',
      'vue/no-undef-components': ['error', { ignorePatterns: ['RouterLink', 'RouterView'] }],
      'vue/no-unused-properties': 'error',
      'vue/no-unused-refs': 'error',
    },
  },
  ...onlyUseLowerLayers,
  prettier,
)
