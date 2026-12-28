import { useConfirm, type MyConfirmTone } from '@mingyue-ui/vue'
import { t } from '@/i18n'

const confirm = useConfirm()

export function confirmAction(message: string, tone: MyConfirmTone = 'danger') {
  return confirm.ask({
    title: t('common.confirm'),
    message,
    tone,
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
  })
}

export function promptText(title: string, initial = '') {
  return confirm.prompt({
    title,
    initial,
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
  })
}
