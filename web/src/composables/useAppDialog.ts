import { useConfirm, type MyConfirmTone } from '@mingyue-ui/vue'
import { ref } from 'vue'
import { t } from '@/i18n'

const confirm = useConfirm()
const input = ref<string | null>(null)

export function confirmAction(message: string, tone: MyConfirmTone = 'danger') {
  input.value = null
  return confirm.ask({
    title: t('common.confirm'),
    message,
    tone,
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
  })
}

export async function promptText(title: string, initial = '') {
  input.value = initial
  const accepted = await confirm.ask({
    title,
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
  })
  return accepted ? input.value : null
}

export function useAppDialog() {
  return { ...confirm, input }
}
