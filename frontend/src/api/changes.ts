import { ref } from 'vue'

// Everything on the page that was loaded with useRequest loads again after this.
export const changes = ref(0)
export const changed = () => {
  changes.value++
}
