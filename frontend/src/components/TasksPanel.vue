<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { api } from '../api/client'
import { errorMessage } from '../api/error'
import { auth } from '../auth'
import type { Location, Place, Task } from '../types'

const props = defineProps<{
  locations: Location[]
}>()

const emit = defineEmits<{
  count: [count: number]
  'open-place': [id: string]
  login: []
}>()

const tasks = ref<Task[]>([])
const loading = ref(false)
const error = ref('')
const busy = ref<Record<string, boolean>>({})
const placeNames = ref<Record<string, string>>({})
const placeCache = new Map<string, Promise<Place | null>>()

const formOpen = ref(false)
const editingID = ref<string | null>(null)
const title = ref('')
const description = ref('')
const locationID = ref('')
const placeID = ref('')
const places = ref<Place[]>([])
const loadingPlaces = ref(false)
const saving = ref(false)
const formError = ref('')
const showDone = ref(false)
const titleInput = ref<HTMLInputElement | null>(null)
const placeQuery = ref('')
const placeOpen = ref(false)
const placeActiveIndex = ref(-1)
const placeCombo = ref<HTMLElement | null>(null)
let placesRequest = 0

const activeTasks = computed(() => tasks.value.filter((item) => !item.done))
const doneTasks = computed(() => tasks.value.filter((item) => item.done))

type TaskListRow =
  | { key: string; kind: 'task'; task: Task }
  | { key: string; kind: 'done-toggle'; count: number }

const rows = computed<TaskListRow[]>(() => {
  const items: TaskListRow[] = activeTasks.value.map((task) => ({
    key: task.id,
    kind: 'task',
    task,
  }))
  if (doneTasks.value.length) {
    items.push({ key: 'done-toggle', kind: 'done-toggle', count: doneTasks.value.length })
    if (showDone.value) {
      for (const task of doneTasks.value) {
        items.push({ key: task.id, kind: 'task', task })
      }
    }
  }
  return items
})

const filteredPlaceOptions = computed(() => {
  const query = placeQuery.value.trim().toLocaleLowerCase('ru')
  const selected = places.value.find((place) => place.id === placeID.value)
  if (!query || (selected && query === selected.name.toLocaleLowerCase('ru'))) {
    return places.value
  }
  return places.value.filter((place) => place.name.toLocaleLowerCase('ru').includes(query))
})

const placeActiveId = computed(() => {
  const item = filteredPlaceOptions.value[placeActiveIndex.value]
  return item ? `task-place-option-${item.id}` : undefined
})

watch(
  activeTasks,
  (items) => emit('count', items.length),
  { immediate: true },
)

async function fetchPlace(id: string): Promise<Place | null> {
  const cached = placeCache.get(id)
  if (cached) {
    return cached
  }
  const pending = api
    .GET('/places/{id}', { params: { path: { id } } })
    .then(({ data }) => data ?? null)
    .catch(() => null)
  placeCache.set(id, pending)
  const place = await pending
  if (!place) {
    placeCache.delete(id)
  }
  return place
}

async function resolvePlaceNames(ids: string[]): Promise<void> {
  const unique = [...new Set(ids)]
  await Promise.all(
    unique.map(async (id) => {
      if (placeNames.value[id]) {
        return
      }
      const place = await fetchPlace(id)
      const name = place?.name ?? `Место ${id.slice(0, 8)}`
      placeNames.value = { ...placeNames.value, [id]: name }
    }),
  )
}

function rememberPlace(placeId: string): void {
  const known = places.value.find((place) => place.id === placeId)
  if (known) {
    placeNames.value = { ...placeNames.value, [placeId]: known.name }
    return
  }
  void resolvePlaceNames([placeId])
}

function replaceTask(updated: Task): void {
  tasks.value = tasks.value.map((item) => (item.id === updated.id ? updated : item))
}

async function load(): Promise<void> {
  if (!auth.user) {
    return
  }
  loading.value = true
  error.value = ''
  const { data, error: requestError } = await api.GET('/tasks')
  loading.value = false

  if (requestError || !data) {
    error.value = errorMessage(requestError)
    tasks.value = []
    return
  }

  tasks.value = data
  void resolvePlaceNames(data.map((item) => item.place_id))
}

watch(
  () => auth.user?.id,
  (id) => {
    if (id) {
      void load()
      return
    }
    tasks.value = []
    error.value = ''
    formOpen.value = false
    editingID.value = null
  },
  { immediate: true },
)

async function focusTitle(): Promise<void> {
  await nextTick()
  titleInput.value?.focus()
}

function openCreate(): void {
  placesRequest += 1
  editingID.value = null
  title.value = ''
  description.value = ''
  locationID.value = props.locations[0]?.id ?? ''
  placeID.value = ''
  placeQuery.value = ''
  placeOpen.value = false
  placeActiveIndex.value = -1
  places.value = []
  loadingPlaces.value = false
  formError.value = ''
  error.value = ''
  formOpen.value = true
  if (locationID.value) {
    void loadPlacesFor(locationID.value)
  }
  void focusTitle()
}

function closeForm(): void {
  if (saving.value) {
    return
  }
  formOpen.value = false
  editingID.value = null
  placeOpen.value = false
  placeActiveIndex.value = -1
  formError.value = ''
}

async function loadPlacesFor(locationId: string): Promise<void> {
  const request = ++placesRequest
  if (!locationId) {
    places.value = []
    loadingPlaces.value = false
    return
  }

  loadingPlaces.value = true
  const { data, error: requestError } = await api.GET('/locations/{id}/places', {
    params: { path: { id: locationId }, query: { sort: 'name' } },
  })

  if (request !== placesRequest) {
    return
  }
  loadingPlaces.value = false
  if (requestError || !data) {
    formError.value = errorMessage(requestError)
    return
  }
  places.value = data
}

watch(
  () => props.locations,
  (items) => {
    if (!formOpen.value || editingID.value || locationID.value || !items.length) {
      return
    }
    locationID.value = items[0].id
    void loadPlacesFor(locationID.value)
  },
)

function openPlaceList(): void {
  if (!places.value.length) {
    return
  }
  placeOpen.value = true
  placeActiveIndex.value = filteredPlaceOptions.value.findIndex(
    (place) => place.id === placeID.value,
  )
}

function onPlaceInput(): void {
  placeActiveIndex.value = -1
  placeOpen.value = true
  const selected = places.value.find((place) => place.id === placeID.value)
  if (selected && placeQuery.value.trim() !== selected.name) {
    placeID.value = ''
  }
  formError.value = ''
}

function movePlaceActive(delta: number): void {
  const count = filteredPlaceOptions.value.length
  if (!count) {
    return
  }
  if (placeActiveIndex.value < 0) {
    placeActiveIndex.value = delta > 0 ? 0 : count - 1
    return
  }
  placeActiveIndex.value = (placeActiveIndex.value + delta + count) % count
}

function choosePlace(place: Place): void {
  placeID.value = place.id
  placeQuery.value = place.name
  placeOpen.value = false
  placeActiveIndex.value = -1
  formError.value = ''
}

function onPlaceKeydown(event: KeyboardEvent): void {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (!placeOpen.value) {
      openPlaceList()
    }
    movePlaceActive(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (!placeOpen.value) {
      openPlaceList()
    }
    movePlaceActive(-1)
  } else if (event.key === 'Enter') {
    if (!placeOpen.value) {
      return
    }
    event.preventDefault()
    const option = filteredPlaceOptions.value[placeActiveIndex.value] ?? filteredPlaceOptions.value[0]
    if (option) {
      choosePlace(option)
    }
  } else if (event.key === 'Escape') {
    if (placeOpen.value) {
      event.preventDefault()
      placeOpen.value = false
      placeActiveIndex.value = -1
    }
  } else if (event.key === 'Tab') {
    placeOpen.value = false
    placeActiveIndex.value = -1
  }
}

function onPlaceFocusOut(event: FocusEvent): void {
  const next = event.relatedTarget
  if (next instanceof Node && placeCombo.value?.contains(next)) {
    return
  }
  placeOpen.value = false
  placeActiveIndex.value = -1
}

async function startEdit(item: Task): Promise<void> {
  error.value = ''
  formError.value = ''
  busy.value = { ...busy.value, [item.id]: true }
  try {
    const place = await fetchPlace(item.place_id)
    if (!place) {
      error.value = 'Не удалось загрузить место задачи'
      return
    }

    editingID.value = item.id
    title.value = item.title
    description.value = item.description
    locationID.value = place.location_id
    placeID.value = item.place_id
    placeQuery.value = place.name
    placeOpen.value = false
    placeActiveIndex.value = -1
    places.value = [place]
    formOpen.value = true
    void focusTitle()
    void loadPlacesFor(place.location_id)
  } finally {
    busy.value = { ...busy.value, [item.id]: false }
  }
}

async function save(): Promise<void> {
  const text = title.value.trim()
  if (!text) {
    formError.value = 'Укажите название задачи'
    return
  }
  if (!placeID.value) {
    formError.value = 'Выберите место из списка'
    return
  }

  saving.value = true
  formError.value = ''
  error.value = ''
  try {
    if (editingID.value) {
      const { data, error: requestError } = await api.PATCH('/tasks/{id}', {
        params: { path: { id: editingID.value } },
        body: {
          title: text,
          description: description.value.trim(),
          place_id: placeID.value,
        },
      })
      if (requestError || !data) {
        formError.value = errorMessage(requestError)
        return
      }
      replaceTask(data)
      rememberPlace(data.place_id)
    } else {
      const { data, error: requestError } = await api.POST('/tasks', {
        body: {
          title: text,
          description: description.value.trim(),
          place_id: placeID.value,
        },
      })
      if (requestError || !data) {
        formError.value = errorMessage(requestError)
        return
      }
      tasks.value = [data, ...tasks.value]
      rememberPlace(data.place_id)
    }
    formOpen.value = false
    editingID.value = null
  } finally {
    saving.value = false
  }
}

async function toggleDone(item: Task, event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const done = input.checked
  busy.value = { ...busy.value, [item.id]: true }
  error.value = ''
  try {
    const { data, error: requestError } = await api.PATCH('/tasks/{id}', {
      params: { path: { id: item.id } },
      body: { done },
    })
    if (requestError || !data) {
      input.checked = !done
      error.value = errorMessage(requestError)
      return
    }
    replaceTask(data)
  } finally {
    busy.value = { ...busy.value, [item.id]: false }
  }
}

async function remove(item: Task): Promise<void> {
  busy.value = { ...busy.value, [item.id]: true }
  error.value = ''
  try {
    const { error: requestError } = await api.DELETE('/tasks/{id}', {
      params: { path: { id: item.id } },
    })
    if (requestError) {
      error.value = errorMessage(requestError)
      return
    }
    tasks.value = tasks.value.filter((row) => row.id !== item.id)
    if (editingID.value === item.id) {
      formOpen.value = false
      editingID.value = null
    }
  } finally {
    busy.value = { ...busy.value, [item.id]: false }
  }
}
</script>

<template>
  <div class="tasks-panel">
    <template v-if="!auth.user">
      <p class="tasks-guest">Войдите, чтобы вести личные задачи и привязывать их к местам.</p>
      <button type="button" class="btn ghost small tasks-full-btn" @click="emit('login')">
        Войти
      </button>
    </template>

    <form v-else-if="formOpen" class="tasks-side-form" @submit.prevent="save">
      <h3>{{ editingID ? 'Редактировать задачу' : 'Новая задача' }}</h3>
      <label class="field">
        <span>Название</span>
        <input
          ref="titleInput"
          v-model="title"
          type="text"
          maxlength="200"
          placeholder="Например, оформить ВНЖ"
          required
        />
      </label>
      <label class="field">
        <span>Описание</span>
        <textarea
          v-model="description"
          rows="2"
          maxlength="2000"
          placeholder="Что нужно сделать?"
        ></textarea>
      </label>
      <div ref="placeCombo" class="task-place-picker" @focusout="onPlaceFocusOut">
        <label class="field" for="task-place-search">
          <span>Место</span>
          <input
            id="task-place-search"
            v-model="placeQuery"
            type="text"
            role="combobox"
            autocomplete="off"
            aria-autocomplete="list"
            :aria-expanded="placeOpen"
            aria-controls="task-place-options"
            :aria-activedescendant="placeActiveId"
            :placeholder="loadingPlaces ? 'Загрузка мест…' : 'Начните вводить название'"
            :disabled="loadingPlaces || !places.length"
            @focus="openPlaceList"
            @click="openPlaceList"
            @input="onPlaceInput"
            @keydown="onPlaceKeydown"
          />
        </label>
        <ul
          v-if="placeOpen && !loadingPlaces"
          id="task-place-options"
          class="task-place-options"
          role="listbox"
          aria-label="Места"
        >
          <li v-if="!filteredPlaceOptions.length" class="task-place-empty muted">
            Ничего не найдено
          </li>
          <template v-else>
            <li v-for="(item, index) in filteredPlaceOptions" :key="item.id">
              <button
                :id="`task-place-option-${item.id}`"
                type="button"
                class="task-place-option"
                :class="{ active: index === placeActiveIndex }"
                role="option"
                :aria-selected="index === placeActiveIndex"
                tabindex="-1"
                @mouseenter="placeActiveIndex = index"
                @mousedown.prevent
                @click="choosePlace(item)"
              >
                {{ item.name }}
              </button>
            </li>
          </template>
        </ul>
      </div>
      <p v-if="formError" class="form-error" role="alert">{{ formError }}</p>
      <div class="tasks-form-actions">
        <button class="btn primary small" type="submit" :disabled="saving">
          {{ saving ? 'Сохранение…' : editingID ? 'Сохранить' : 'Добавить' }}
        </button>
        <button class="btn ghost small" type="button" :disabled="saving" @click="closeForm">
          Отмена
        </button>
      </div>
    </form>

    <template v-else>
      <button type="button" class="btn ghost small tasks-full-btn" @click="openCreate">
        Новая задача
      </button>
      <div v-if="error" class="banner error tasks-banner" role="alert">{{ error }}</div>
      <div v-if="loading" class="state">Загрузка задач…</div>
      <div v-else-if="!tasks.length && !error" class="state">Пока нет задач.</div>
      <ul v-else-if="rows.length" class="tasks-list">
        <template v-for="row in rows" :key="row.key">
          <li v-if="row.kind === 'done-toggle'" class="tasks-done-row">
            <button
              type="button"
              class="tasks-done-toggle"
              :aria-expanded="showDone"
              @click="showDone = !showDone"
            >
              <span>Выполненные ({{ row.count }})</span>
              <span>{{ showDone ? 'Скрыть' : 'Показать' }}</span>
            </button>
          </li>
          <li v-else-if="row.kind === 'task'" class="task-row" :class="{ 'is-done': row.task.done }">
            <div class="task-row-content">
              <label class="task-check">
                <input
                  type="checkbox"
                  :checked="row.task.done"
                  :disabled="busy[row.task.id]"
                  @change="toggleDone(row.task, $event)"
                />
                <span class="task-row-title">{{ row.task.title }}</span>
              </label>
              <p v-if="row.task.description" class="task-row-desc">{{ row.task.description }}</p>
              <button
                type="button"
                class="task-place"
                title="Открыть место на карте"
                @click="emit('open-place', row.task.place_id)"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M12 21s6-5.2 6-10.2A6 6 0 0 0 6 10.8C6 15.8 12 21 12 21Z" />
                  <circle cx="12" cy="10.7" r="2.2" />
                </svg>
                <span>{{ placeNames[row.task.place_id] ?? 'Загрузка места…' }}</span>
              </button>
            </div>
            <div class="task-row-actions">
              <button
                type="button"
                class="task-icon-btn"
                aria-label="Редактировать задачу"
                title="Редактировать"
                :disabled="busy[row.task.id]"
                @click="startEdit(row.task)"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M4 20h4l10.5-10.5a2.1 2.1 0 0 0-3-3L5 17v3Z" />
                  <path d="m13.5 7.5 3 3" />
                </svg>
              </button>
              <button
                type="button"
                class="task-icon-btn danger"
                aria-label="Удалить задачу"
                title="Удалить"
                :disabled="busy[row.task.id]"
                @click="remove(row.task)"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M4 7h16" />
                  <path d="M10 11v5m4-5v5" />
                  <path d="M6 7l1 13h10l1-13" />
                  <path d="M9 7V4h6v3" />
                </svg>
              </button>
            </div>
          </li>
        </template>
      </ul>
    </template>
  </div>
</template>
