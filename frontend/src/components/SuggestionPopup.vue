<script setup lang="ts">
import { computed } from 'vue'
import { formatDate, label, placeCategoryLabels } from '../labels'
import type { Suggestion } from '../types'

const props = defineProps<{
  suggestion: Suggestion
}>()

const emit = defineEmits<{
  close: []
}>()

const statusLabels: Record<string, string> = {
  pending: 'На проверке',
  approved: 'Одобрено',
  rejected: 'Отклонено',
}

const statusLabel = computed(
  () => statusLabels[props.suggestion.status] ?? props.suggestion.status,
)
</script>

<template>
  <article class="panel place-popup-card suggestion-place-card">
    <header class="popup-head">
      <div class="popup-title">
        <p class="eyebrow suggestion-eyebrow">Предложенное место</p>
        <h2>{{ suggestion.name }}</h2>
        <p class="muted">{{ suggestion.address || 'Адрес не указан' }}</p>
      </div>

      <div class="popup-head-side">
        <span class="badge" :class="`status-${suggestion.status}`">{{ statusLabel }}</span>
        <button
          type="button"
          class="popup-close"
          aria-label="Выйти из просмотра заявки"
          title="Выйти из просмотра"
          @click="emit('close')"
        >
          ×
        </button>
      </div>
    </header>

    <div class="popup-body">
      <section class="popup-section">
        <p v-if="suggestion.description" class="place-description">
          {{ suggestion.description }}
        </p>
        <p v-else class="muted">Описание пока не добавлено.</p>

        <dl class="place-facts">
          <div>
            <dt>Категория</dt>
            <dd>{{ label(placeCategoryLabels, suggestion.category) }}</dd>
          </div>
          <div>
            <dt>Статус</dt>
            <dd>{{ statusLabel }}</dd>
          </div>
          <div>
            <dt>Автор</dt>
            <dd>{{ suggestion.nickname || suggestion.user_id.slice(0, 8) }}</dd>
          </div>
          <div>
            <dt>Отправлено</dt>
            <dd>{{ formatDate(suggestion.created_at) }}</dd>
          </div>
        </dl>

        <p v-if="suggestion.rejection_reason" class="form-error">
          Причина отказа: {{ suggestion.rejection_reason }}
        </p>
      </section>
    </div>
  </article>
</template>
