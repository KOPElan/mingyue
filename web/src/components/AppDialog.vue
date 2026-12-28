<template>
  <MyConfirmDialog :close-label="t('common.close')" :z-index="180" />
</template>

<script setup lang="ts">
import { MyConfirmDialog } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

const { t } = useI18n()
</script>
