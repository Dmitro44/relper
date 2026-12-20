<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api/client'
import { errorMessage } from '../api/error'
import { formatDate } from '../labels'
import type { Suggestion } from '../types'

const suggestions = ref<Suggestion[]>([])
const error = ref('')

const statusLabels: Record<string, string> = {
  pending: 'На проверке',
  approved: 'Одобрено',
  rejected: 'Отклонено',
}

async function load(): Promise<void> {
  const { data, error: requestError } = await api.GET('/place-suggestions/mine')
  if (requestError || !data) {
    error.value = errorMessage(requestError)
    return
  }
  suggestions.value = data
}

onMounted(load)
</script>

<template>
  <section class="audit-view my-suggestions">
    <header class="audit-head">
      <div>
        <h2>Мои предложения</h2>
        <p class="muted">Места, которые вы отправили на проверку.</p>
      </div>
    </header>

    <p v-if="error" class="form-error" role="alert">{{ error }}</p>
    <div v-else-if="!suggestions.length" class="panel state">Пока нет предложений.</div>
    <ul v-else class="suggestion-list compact">
      <li v-for="item in suggestions" :key="item.id" class="suggestion-mini">
        <div class="suggestion-mini-head">
          <strong>{{ item.name }}</strong>
          <span class="badge" :class="`status-${item.status}`">
            {{ statusLabels[item.status] ?? item.status }}
          </span>
        </div>
        <p class="muted">{{ formatDate(item.created_at) }}</p>
        <p v-if="item.rejection_reason" class="form-error">
          {{ item.rejection_reason }}
        </p>
      </li>
    </ul>
  </section>
</template>
