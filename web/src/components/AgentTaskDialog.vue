<template>
  <MyModal :open="true" :title="t('agents.newTask')" :close-label="t('common.close')"
    width="42rem" :z-index="60" :close-disabled="busy" @update:open="close">
    <MyForm native-validation :id="formId" class="gap-3.5" @submit="submit">
      <p v-if="prefill?.source" class="text-xs text-muted" role="status">
        {{ t('agents.taskSource', { source: prefill.source }) }}
        <span v-if="sourceFiles.length"> · {{ t('agents.includedFiles', { count: sourceFiles.length }) }}</span>
      </p>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <label class="space-y-1">
          <span class="block text-xs text-muted">{{ t('agents.projects') }}</span>
          <MySelect v-model="projectId" required class="w-full" :disabled="busy">
            <option v-if="prefill" disabled value="">{{ t('agents.chooseProject') }}</option>
            <option v-for="p in choices" :key="p.id" :value="p.id">
              {{ p.name }}{{ p.archived ? ' (' + t('agents.archived') + ')' : '' }}
            </option>
          </MySelect>
        </label>
        <label class="space-y-1">
          <span class="block text-xs text-muted">{{ t('agents.dispatchTarget') }}</span>
          <MySelect v-model="recipient" class="w-full" required :disabled="busy">
            <option v-if="prefill" disabled value="">{{ t('agents.chooseRecipient') }}</option>
            <option value=":draft">{{ t('agents.dispatchNone') }}</option>
            <option v-for="p in profiles" :key="p.slug" :value="p.slug">@{{ p.slug }} · {{ p.name }}</option>
          </MySelect>
        </label>
        <p v-if="unavailable" role="alert" class="sm:col-span-2 text-xs text-warning">@{{ recipient }} · {{ t('agents.unavailable') }}</p>
        <p v-else-if="dispatch" class="sm:col-span-2 text-xs text-muted">{{ t('agents.queueOrder') }}</p>
        <p v-else-if="!profiles.length" class="sm:col-span-2 text-xs text-muted">{{ t('agents.draftOnly') }}</p>
      </div>
      <label class="space-y-1">
        <span class="block text-xs text-muted">{{ t('agents.taskTitle') }}</span>
        <MyInput v-model="title" required class="w-full" :disabled="creating" :placeholder="t('agents.titlePlaceholder')" />
        <span v-if="longTitle" class="block text-xs text-warning" role="alert">{{ t('agents.titleLength') }}</span>
      </label>
      <div class="space-y-1">
        <span class="block text-xs text-muted">{{ t('agents.taskBody') }}</span>
        <AgentMentionEditor v-model="body" :profiles="profiles" :attachments="attachments" :disabled="creating"
          :uploading="uploading" min-height-class="min-h-[120px]" :placeholder="t('agents.bodyPlaceholder')"
          @submit="submit" @upload-files="upload" @remove-attachment="removeAttachmentFrom(attachments, $event)" />
      </div>
      <div v-if="sourceFiles.length" class="min-w-0 space-y-2">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 overflow-y-auto max-h-40">
          <div v-for="(file, index) in sourceFiles" :key="file.source + file.id"
            class="my-panel flex min-w-0 items-center rounded-xl px-2 py-1.5 gap-2">
            <button v-if="imageURL(file)" type="button" class="shrink-0 cursor-zoom-in" @click="preview = file">
              <img :src="imageURL(file)" :alt="file.name" loading="lazy" class="size-8 rounded-lg object-cover" />
            </button>
            <Paperclip v-else class="size-4 my-accent-text shrink-0" />
            <a class="min-w-0 flex-1" :href="fileURL(file)" :download="file.name" :title="file.name">
              <span class="block truncate text-xs hover:underline">{{ file.name }}</span>
              <span class="block text-muted text-[11px]">{{ formatBytes(file.size) }}</span>
            </a>
            <MyButton type="button" variant="ghost" size="icon-sm" :disabled="busy"
              :aria-label="t('agents.excludeFile', { name: file.name })" @click="sourceFiles.splice(index, 1)">
              <X class="size-3.5" />
            </MyButton>
          </div>
        </div>
        <p class="text-xs text-muted">{{ t('agents.sharedFilesHint') }}</p>
      </div>
      <label class="space-y-1">
        <span class="block text-xs text-muted">{{ t('agents.defaultApprovalMode') }}</span>
        <MySelect v-model="approval" class="w-full" :disabled="creating">
          <option value="">{{ t('agents.projectPolicy') }}</option>
          <option value="approval">{{ t('agents.modeApproval') }}</option>
          <option value="unattended">{{ t('agents.modeUnattended') }}</option>
        </MySelect>
      </label>
    </MyForm>
    <template #footer>
      <MyButton variant="secondary" size="sm" :disabled="busy" @click="close">{{ t('common.cancel') }}</MyButton>
      <MyButton type="submit" :form="formId" variant="primary" size="sm" :disabled="!canSubmit">
        <Send class="size-3.5" />
        {{ t(creating ? 'common.submitting' : dispatch ? 'agents.createAndDispatch' : recipient ? 'agents.createDraft' : 'common.create') }}
      </MyButton>
    </template>
  </MyModal>
  <AppImagePreview v-if="preview" :src="imageURL(preview)" :title="preview.name" @close="preview = undefined" />
</template>

<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import { MyButton, MyForm, MyInput, MyModal, MySelect } from '@mingyue-ui/vue'
import { Send, Paperclip, X } from 'lucide-vue-next'
import AppImagePreview from './AppImagePreview.vue'
import { formatBytes } from '@/utils/format'
import { apiClient, actionError, type Schemas } from '@/api/client'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import {
  plainMentions, removeAttachmentFrom, structuredMentionRe, uploadFilesTo,
  type AgentTaskPrefill, type TaskSourceFile,
} from '@/utils/agentTasks'
import AgentMentionEditor from './AgentMentionEditor.vue'

const props = defineProps<{
  projects: Schemas['AgentProject'][]
  profiles: Schemas['AgentProfile'][]
  initialProject?: number
  prefill?: AgentTaskPrefill
}>()
const emit = defineEmits<{
  close: []
  created: [result: Schemas['AgentTaskCreateOutputBody']]
}>()

const { t } = useI18n()
const toast = useToastStore()
const formId = useId()
const choices = computed(() => {
  const active = props.projects.filter(p => !p.archived)
  return props.prefill ? active : [...active, ...props.projects.filter(p => p.archived)]
})
// Keep source references separate from new Agent uploads, even for identical numeric IDs.
const sourceFiles = ref<TaskSourceFile[]>([...(props.prefill?.files ?? [])])
const preview = ref<TaskSourceFile>()
const fileURL = (file: TaskSourceFile) => '/api/v1/notes/files/' + file.id
const imageURL = (file: TaskSourceFile) => /^image\/(png|gif|webp|jpeg)$/.test(file.media_type) ? fileURL(file) + '?preview=1' : ''

const projectId = ref<number | ''>(props.prefill ? '' : props.initialProject || choices.value[0]?.id || '')
const title = ref(props.prefill?.title ?? '')
const body = ref(plainMentions(props.prefill?.content ?? ''))
const approval = ref('')
const selected = ref('')
const attachments = ref<Schemas['AgentAttachment'][]>([])
const uploading = ref(false)
const creating = ref(false)
const busy = computed(() => uploading.value || creating.value)
const longTitle = computed(() => Array.from(title.value.trim()).length > 160)
const recipient = computed({
  get: () => selected.value || body.value.match(structuredMentionRe)?.[1] || (props.prefill ? '' : ':draft'),
  set(value: string) {
    // The server also dispatches on structured mentions. A draft must contain none.
    if (value === ':draft') body.value = plainMentions(body.value)
    selected.value = value
  },
})
const dispatch = computed(() => recipient.value && recipient.value !== ':draft' ? recipient.value : undefined)
const unavailable = computed(() => !!dispatch.value && !props.profiles.some(p => p.slug === dispatch.value))
const canSubmit = computed(() => !busy.value && !!title.value.trim() && !longTitle.value &&
  choices.value.some(p => p.id === projectId.value) && !!recipient.value && !unavailable.value)

function close() {
  if (!busy.value) emit('close')
}

function upload(files: File[]) {
  if (!busy.value) void uploadFilesTo(files, attachments.value, value => { uploading.value = value })
}

async function submit() {
  if (!canSubmit.value || !projectId.value) return
  creating.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/agents/tasks', {
      body: {
        project_id: projectId.value,
        title: title.value,
        body: dispatch.value ? body.value : plainMentions(body.value),
        approval_mode: approval.value || undefined,
        dispatch_agent: dispatch.value,
        attachment_ids: attachments.value.map(a => a.id),
        ...(sourceFiles.value.length && { attachment_refs: sourceFiles.value.map(({ source, id }) => ({ source, id })) }),
      },
    })
    if (error || !data) {
      toast.error(actionError(error, t('agents.createTaskFailed')))
      return
    }
    emit('created', data)
  } catch {
    toast.error(t('agents.createTaskFailed'))
  } finally {
    creating.value = false
  }
}
</script>
