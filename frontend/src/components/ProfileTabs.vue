<script setup lang="ts">
import { computed } from 'vue'
import { isAdmin } from '../auth'

const props = defineProps<{
  active: 'profile' | 'suggestions' | 'audit'
}>()

const emit = defineEmits<{
  select: [tab: 'profile' | 'suggestions' | 'audit']
}>()

const tabs = computed(() => [
  { id: 'profile' as const, label: 'Профиль' },
  { id: 'suggestions' as const, label: 'Заявки' },
  ...(isAdmin() ? [{ id: 'audit' as const, label: 'Аудит' }] : []),
])
</script>

<template>
  <nav class="profile-tabs" role="tablist" aria-label="Разделы профиля">
    <button
      v-for="tab in tabs"
      :key="tab.id"
      type="button"
      class="profile-tab"
      :class="{ active: active === tab.id }"
      role="tab"
      :aria-selected="active === tab.id"
      @click="emit('select', tab.id)"
    >
      {{ tab.label }}
    </button>
  </nav>
</template>
