import { computed, ref } from 'vue'
import type { AgentTaskPrefill } from '@/utils/agentTasks'

// Both selections stay local until the user confirms. Only managed note
// uploads carry attachment IDs. A live server path never becomes task text.
export function useAgentSources(prefill?: AgentTaskPrefill) {
  const notes = ref([...(prefill?.files ?? [])])
  const references = ref([...(prefill?.references ?? [])])
  const cards = computed(() => notes.value.map(file => {
    const url = '/api/v1/notes/files/' + file.id
    return {
      key: 'note-' + file.id, name: file.name, size: file.size, url,
      image: /^image\/(png|gif|webp|jpeg)$/.test(file.media_type) ? url + '?preview=1' : '',
      remove: () => { notes.value = notes.value.filter(n => n !== file) },
    }
  }))

  function selection() {
    return {
      paths: references.value.map(file => file.path),
      refs: notes.value.map(({ source, id }) => ({ source, id })),
    }
  }

  return { cards, references, selection }
}
