// ESLint cannot read the types of .vue files itself. vue-tsc can, and checks the real ones.
declare module '*.vue' {
  import type { DefineComponent } from 'vue'

  const component: DefineComponent
  export default component
}
