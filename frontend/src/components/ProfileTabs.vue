<script setup lang="ts">
defineProps<{
  active: 'profile' | 'suggestions' | 'audit'
}>()

const emit = defineEmits<{
  select: [tab: 'profile' | 'suggestions' | 'audit']
}>()

const tabs = [
  { id: 'profile', label: 'Профиль' },
  { id: 'suggestions', label: 'Заявки' },
  { id: 'audit', label: 'Аудит' },
] as const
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
