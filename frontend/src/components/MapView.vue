<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api } from '../api/client'
import { errorMessage } from '../api/error'
import { auth } from '../auth'
import { label, placeCategories, placeCategoryLabels } from '../labels'
import type { Comment, LikeSummary, Location, Place, PlaceTag, Suggestion, SuggestionInput, Tag, Tip, TipInput } from '../types'
import MapCanvas from './MapCanvas.vue'
import PlacePopup from './PlacePopup.vue'
import SuggestPlaceForm from './SuggestPlaceForm.vue'
import SuggestionPopup from './SuggestionPopup.vue'
import TasksPanel from './TasksPanel.vue'
import TipComposer from './TipComposer.vue'
import ThemeToggle from './ThemeToggle.vue'

const emit = defineEmits<{
  login: []
  profile: []
  'close-preview': []
  panel: ['places' | 'tasks']
}>()

const props = defineProps<{
  preview?: Suggestion | null
  panel?: 'places' | 'tasks'
}>()

const locations = ref<Location[]>([])
const selectedLocationId = ref('')
const places = ref<Place[]>([])
const selectedPlaceId = ref<string | null>(null)
const place = ref<Place | null>(null)
const allTags = ref<Tag[]>([])
const comments = ref<Comment[]>([])
const tips = ref<Tip[]>([])
const category = ref('')
const sort = ref<'wilson' | 'avg_stars' | 'votes_count' | 'name'>('wilson')
const search = ref('')
const anchor = ref<{ x: number; y: number } | null>(null)
const myRating = ref<number | null>(null)
const tipLikes = ref<Record<string, LikeSummary>>({})
const commentLikes = ref<Record<string, LikeSummary>>({})
const tipComposerOpen = ref(false)
const suggestionOpen = ref(false)
const suggestionPicking = ref(false)
const suggestionPoint = ref<{ lat: number; lng: number } | null>(null)
const previewCardOpen = ref(false)
const loadingLocations = ref(false)
const loadingPlaces = ref(false)
const error = ref('')
const activeTaskCount = ref(0)

const categories = placeCategories
const selectedLocation = computed(
  () => locations.value.find((item) => item.id === selectedLocationId.value) ?? null,
)
const center = computed(
  () => selectedLocation.value?.coordinates ?? { lat: 53.9006, lng: 27.559 },
)
const preview = computed(() =>
  props.preview
    ? {
        lat: props.preview.coordinates.lat,
        lng: props.preview.coordinates.lng,
        name: props.preview.name,
      }
    : null,
)
const filteredPlaces = computed(() => {
  const query = search.value.trim().toLocaleLowerCase('ru')
  if (!query) {
    return places.value
  }

  return places.value.filter((item) =>
    [
      item.name,
      item.address,
      item.description,
      ...(item.tags ?? []).map((entry) => entry.name),
    ].some((value) => value?.toLocaleLowerCase('ru').includes(query)),
  )
})
const popupStyle = computed<Record<string, string> | undefined>(() => {
  if (!anchor.value) {
    return undefined
  }
  return {
    '--anchor-x': `${anchor.value.x}px`,
    '--anchor-y': `${anchor.value.y}px`,
  }
})
const activePanel = computed(() => props.panel ?? 'places')

function setPanel(next: 'places' | 'tasks'): void {
  if (next !== activePanel.value) {
    emit('panel', next)
  }
}

function resetSelection(): void {
  selectedPlaceId.value = null
  place.value = null
  comments.value = []
  tips.value = []
  anchor.value = null
  myRating.value = null
  tipLikes.value = {}
  commentLikes.value = {}
  tipComposerOpen.value = false
}

function closePlace(): void {
  resetSelection()
  if (props.preview) {
    previewCardOpen.value = true
  }
}

function selectPreview(): void {
  if (!props.preview) {
    return
  }
  resetSelection()
  previewCardOpen.value = true
}

function exitPreview(): void {
  previewCardOpen.value = false
  emit('close-preview')
}

function setAnchor(point: { x: number; y: number } | null): void {
  anchor.value = point
}

async function loadLocations(): Promise<void> {
  loadingLocations.value = true
  error.value = ''

  const { data, error: requestError } = await api.GET('/locations')
  loadingLocations.value = false

  if (requestError || !data) {
    error.value = errorMessage(requestError)
    return
  }

  locations.value = data
  if (data.length && !data.some((item) => item.id === selectedLocationId.value)) {
    selectedLocationId.value = data[0].id
  } else if (selectedLocationId.value) {
    await loadPlaces()
  }
}

async function loadPlaces(): Promise<void> {
  if (!selectedLocationId.value) {
    places.value = []
    return
  }

  loadingPlaces.value = true
  error.value = ''

  const { data, error: requestError } = await api.GET('/locations/{id}/places', {
    params: {
      path: { id: selectedLocationId.value },
      query: { category: category.value || undefined, sort: sort.value },
    },
  })
  loadingPlaces.value = false

  if (requestError || !data) {
    error.value = errorMessage(requestError)
    places.value = []
    return
  }

  places.value = data
  if (selectedPlaceId.value && !data.some((item) => item.id === selectedPlaceId.value)) {
    resetSelection()
  }
}

async function loadTags(): Promise<void> {
  const { data, error: requestError } = await api.GET('/tags')
  if (requestError || !data) {
    allTags.value = []
    return
  }

  allTags.value = data
}

async function loadPlace(id: string): Promise<void> {
  error.value = ''

  const [placeResult, commentsResult, tipsResult, ratingResult] = await Promise.all([
    api.GET('/places/{id}', { params: { path: { id } } }),
    api.GET('/places/{id}/comments', { params: { path: { id } } }),
    api.GET('/places/{id}/tips', { params: { path: { id } } }),
    auth.user
      ? api.GET('/places/{id}/rating', { params: { path: { id } } })
      : Promise.resolve(null),
  ])

  if (selectedPlaceId.value !== id) {
    return
  }

  if (placeResult.error || !placeResult.data) {
    error.value = errorMessage(placeResult.error)
    place.value = null
    return
  }

  place.value = placeResult.data
  comments.value = commentsResult.data ?? []
  tips.value = tipsResult.data ?? []
  myRating.value = ratingResult?.data?.stars ?? null

  const [nextTipLikes, nextCommentLikes] = await Promise.all([
    loadTipLikes(tips.value.map((item) => item.id)),
    loadCommentLikes(comments.value.map((item) => item.id)),
  ])
  if (selectedPlaceId.value !== id) {
    return
  }
  tipLikes.value = nextTipLikes
  commentLikes.value = nextCommentLikes
}

async function selectPlace(id: string): Promise<void> {
  if (selectedPlaceId.value === id && place.value) {
    return
  }

  previewCardOpen.value = false
  selectedPlaceId.value = id
  place.value = null
  comments.value = []
  tips.value = []
  myRating.value = null
  tipLikes.value = {}
  commentLikes.value = {}
  tipComposerOpen.value = false
  await loadPlace(id)
}

async function loadTipLikes(ids: string[]): Promise<Record<string, LikeSummary>> {
  const entries = await Promise.all(
    ids.map(async (id) => {
      const result = auth.user
        ? await api.GET('/tips/{id}/likes/me', { params: { path: { id } } })
        : await api.GET('/tips/{id}/likes', { params: { path: { id } } })
      return result.data ? ([id, result.data] as const) : null
    }),
  )

  const result: Record<string, LikeSummary> = {}
  for (const entry of entries) {
    if (entry) {
      result[entry[0]] = entry[1]
    }
  }
  return result
}

async function loadCommentLikes(ids: string[]): Promise<Record<string, LikeSummary>> {
  const entries = await Promise.all(
    ids.map(async (id) => {
      const result = auth.user
        ? await api.GET('/comments/{id}/likes/me', { params: { path: { id } } })
        : await api.GET('/comments/{id}/likes', { params: { path: { id } } })
      return result.data ? ([id, result.data] as const) : null
    }),
  )

  const result: Record<string, LikeSummary> = {}
  for (const entry of entries) {
    if (entry) {
      result[entry[0]] = entry[1]
    }
  }
  return result
}

async function likeTip(id: string, liked: boolean): Promise<void> {
  const { data, error: requestError } = liked
    ? await api.DELETE('/tips/{id}/like', { params: { path: { id } } })
    : await api.PUT('/tips/{id}/like', { params: { path: { id } } })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }
  if (data) {
    tipLikes.value = { ...tipLikes.value, [id]: data }
  }
}

async function likeComment(id: string, liked: boolean): Promise<void> {
  const { data, error: requestError } = liked
    ? await api.DELETE('/comments/{id}/like', { params: { path: { id } } })
    : await api.PUT('/comments/{id}/like', { params: { path: { id } } })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }
  if (data) {
    commentLikes.value = { ...commentLikes.value, [id]: data }
  }
}

async function rate(stars: number): Promise<void> {
  if (!place.value) {
    return
  }

  const id = place.value.id
  const { error: requestError } = await api.PUT('/places/{id}/rating', {
    params: { path: { id } },
    body: { stars },
  })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }

  myRating.value = stars
  await Promise.all([loadPlace(id), loadPlaces()])
}

function setPlaceTags(id: string, tags: PlaceTag[]): void {
  if (place.value?.id === id) {
    place.value = { ...place.value, tags }
  }
  places.value = places.value.map((item) => (item.id === id ? { ...item, tags } : item))
}

async function addPlaceTag(tagId: string): Promise<void> {
  if (!place.value) {
    return
  }

  const id = place.value.id
  const { data, error: requestError } = await api.POST('/places/{id}/tags', {
    params: { path: { id } },
    body: { tag_id: tagId },
  })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }

  if (data?.tags) {
    setPlaceTags(id, data.tags)
  } else {
    await loadPlace(id)
  }
}

async function removePlaceTag(tagId: string): Promise<void> {
  if (!place.value) {
    return
  }

  const id = place.value.id
  const { error: requestError } = await api.DELETE('/places/{id}/tags/{tag_id}', {
    params: { path: { id, tag_id: tagId } },
  })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }

  setPlaceTags(
    id,
    (place.value.tags ?? []).filter((item) => item.id !== tagId),
  )
}

async function createTag(input: { name: string }): Promise<Tag> {
  const { data, error: requestError } = await api.POST('/tags', { body: input })
  if (requestError || !data) {
    throw new Error(errorMessage(requestError))
  }

  allTags.value = [...allTags.value.filter((item) => item.id !== data.id), data].sort((a, b) =>
    a.name.localeCompare(b.name, 'ru'),
  )
  return data
}

async function addComment(content: string): Promise<void> {
  if (!place.value) {
    return
  }

  const id = place.value.id
  const { error: requestError } = await api.POST('/comments', {
    body: { place_id: id, content },
  })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }

  await loadPlace(id)
}

async function addTip(payload: TipInput): Promise<void> {
  if (!place.value) {
    return
  }

  const id = place.value.id
  const { error: requestError } = await api.POST('/tips', {
    body: { place_id: id, ...payload },
  })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }

  await loadPlace(id)
}

function openSuggestion(): void {
  if (!auth.user) {
    emit('login')
    return
  }
  resetSelection()
  suggestionOpen.value = false
  suggestionPicking.value = true
  suggestionPoint.value = null
}

function cancelSuggestion(): void {
  suggestionOpen.value = false
  suggestionPicking.value = false
  suggestionPoint.value = null
}

function handleMapClick(point: { lat: number; lng: number }): void {
  if (suggestionPicking.value) {
    suggestionPoint.value = point
    suggestionPicking.value = false
    suggestionOpen.value = true
    return
  }
  closePlace()
}

async function submitSuggestion(payload: SuggestionInput): Promise<void> {
  if (!selectedLocation.value) {
    throw new Error('Сначала выберите локацию')
  }

  const { error: requestError } = await api.POST('/place-suggestions', {
    body: {
      location_id: selectedLocation.value.id,
      name: payload.name,
      category: payload.category,
      address: payload.address,
      description: payload.description,
      coordinates: payload.coordinates,
    },
  })
  if (requestError) {
    throw new Error(errorMessage(requestError))
  }
}

async function retry(): Promise<void> {
  if (!locations.value.length) {
    await loadLocations()
  }
  await loadPlaces()
  if (selectedPlaceId.value) {
    await loadPlace(selectedPlaceId.value)
  }
}

async function openPlaceFromTask(placeId: string): Promise<void> {
  error.value = ''
  const { data, error: requestError } = await api.GET('/places/{id}', {
    params: { path: { id: placeId } },
  })
  if (requestError || !data) {
    error.value = errorMessage(requestError)
    return
  }

  emit('panel', 'places')
  search.value = ''
  category.value = ''
  if (selectedLocationId.value !== data.location_id) {
    selectedLocationId.value = data.location_id
    await nextTick()
  } else {
    resetSelection()
    await loadPlaces()
  }
  await selectPlace(placeId)
}

watch(
  () => props.preview,
  (value) => {
    previewCardOpen.value = !!value
    if (!value) {
      return
    }
    selectedLocationId.value = value.location_id
    selectedPlaceId.value = null
    place.value = null
  },
  { immediate: true },
)

watch(selectedLocationId, async () => {
  resetSelection()
  cancelSuggestion()
  await loadPlaces()
})

watch([category, sort], async () => {
  if (selectedLocationId.value) {
    await loadPlaces()
  }
})

watch(filteredPlaces, (current) => {
  if (selectedPlaceId.value && !current.some((item) => item.id === selectedPlaceId.value)) {
    resetSelection()
    if (props.preview) {
      previewCardOpen.value = true
    }
  }
})

onMounted(() => {
  void loadTags()
  void loadLocations()
})
</script>

<template>
  <section class="map-page" :class="{ 'is-picking': suggestionPicking }">
    <MapCanvas
      :places="filteredPlaces"
      :selected-id="selectedPlaceId"
      :center="center"
      :picking="suggestionPicking"
      :preview="preview"
      @select="selectPlace"
      @anchor="setAnchor"
      @map-click="handleMapClick"
      @preview-click="selectPreview"
    />

    <button
      type="button"
      class="map-profile-btn"
      :aria-label="auth.user ? 'Профиль' : 'Войти'"
      :title="auth.user ? 'Профиль' : 'Войти'"
      @click="auth.user ? emit('profile') : emit('login')"
    >
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="8" r="3.5" />
        <path d="M4.5 20a7.5 7.5 0 0 1 15 0" />
      </svg>
    </button>

    <aside class="map-sidebar" aria-label="Карта и списки">
      <div class="sidebar-head">
        <div class="brand">
          <span class="brand-mark" aria-hidden="true">R</span>
          <div>
            <h1>Relper</h1>
            <span>Карта переезда</span>
          </div>
        </div>
        <div class="sidebar-actions">
          <ThemeToggle />
        </div>
      </div>

      <nav class="sidebar-tabs" role="tablist" aria-label="Разделы карты">
        <button
          type="button"
          class="sidebar-tab"
          :class="{ active: activePanel === 'places' }"
          role="tab"
          :aria-selected="activePanel === 'places'"
          @click="setPanel('places')"
        >
          Места
        </button>
        <button
          type="button"
          class="sidebar-tab"
          :class="{ active: activePanel === 'tasks' }"
          role="tab"
          :aria-selected="activePanel === 'tasks'"
          @click="setPanel('tasks')"
        >
          Задачи
          <span v-if="activeTaskCount" class="sidebar-tab-count">{{ activeTaskCount }}</span>
        </button>
      </nav>

      <template v-if="activePanel === 'places'">
        <label class="field sidebar-search">
        <span>Поиск</span>
        <input
          v-model="search"
          type="search"
          placeholder="Название, адрес или тег"
          aria-label="Поиск мест"
        />
      </label>

      <div class="sidebar-filters">
        <label class="field">
          <span>Категория</span>
          <select v-model="category">
            <option value="">Все</option>
            <option v-for="item in categories" :key="item" :value="item">
              {{ label(placeCategoryLabels, item) }}
            </option>
          </select>
        </label>

        <label class="field">
          <span>Сортировка</span>
          <select v-model="sort">
            <option value="wilson">Рекомендации</option>
            <option value="avg_stars">Средняя оценка</option>
            <option value="votes_count">Число оценок</option>
            <option value="name">Название</option>
          </select>
        </label>
      </div>

      <label v-if="locations.length > 1" class="field">
        <span>Локация</span>
        <select v-model="selectedLocationId">
          <option v-for="location in locations" :key="location.id" :value="location.id">
            {{ location.city }}, {{ location.country }}
          </option>
        </select>
      </label>

      <div class="sidebar-meta">
        <span>{{ filteredPlaces.length }} мест</span>
      </div>

      <button type="button" class="btn ghost small sidebar-suggest" @click="openSuggestion">
        Предложить место
      </button>

      <div v-if="loadingLocations || loadingPlaces" class="state">Загрузка мест…</div>
      <div v-else-if="!locations.length" class="state">Пока нет локаций.</div>
      <div v-else-if="!filteredPlaces.length" class="state">
        {{ search || category ? 'Ничего не найдено.' : 'В этой локации пока нет мест.' }}
      </div>
      <ul v-else class="place-list sidebar-list">
        <li v-for="item in filteredPlaces" :key="item.id">
          <button
            type="button"
            class="place-row"
            :class="{ selected: item.id === selectedPlaceId }"
            :aria-pressed="item.id === selectedPlaceId"
            @click="selectPlace(item.id)"
          >
            <span class="place-row-main">
              <strong>{{ item.name }}</strong>
              <span class="place-row-meta">
                <span class="muted">{{ label(placeCategoryLabels, item.category) }}</span>
                <span
                  v-for="placeTag in item.tags ?? []"
                  :key="placeTag.id"
                  class="badge place-row-tag"
                >
                  {{ placeTag.name }}
                </span>
              </span>
            </span>
            <span class="rating-inline">
              {{ item.rating.votes_count ? item.rating.avg_stars.toFixed(1) : '—' }}
              <span aria-hidden="true">★</span>
            </span>
          </button>
        </li>
      </ul>
      </template>

      <TasksPanel
        v-show="activePanel === 'tasks'"
        :locations="locations"
        @count="activeTaskCount = $event"
        @open-place="openPlaceFromTask"
        @login="emit('login')"
      />
    </aside>

    <div v-if="suggestionPicking" class="banner map-pick-hint" role="status">
      <span>Нажмите на карту, чтобы выбрать место.</span>
      <button type="button" class="link" @click="cancelSuggestion">Отмена</button>
    </div>

    <SuggestPlaceForm
      v-if="suggestionOpen && selectedLocation && auth.user && suggestionPoint"
      :location="selectedLocation"
      :coordinates="suggestionPoint"
      :action="submitSuggestion"
      @close="cancelSuggestion"
    />

    <div v-if="error" class="banner error map-error" role="alert">
      <span>{{ error }}</span>
      <button type="button" class="btn ghost small" @click="retry">Повторить</button>
    </div>

    <div v-if="props.preview && previewCardOpen && anchor" class="place-popup" :style="popupStyle">
      <SuggestionPopup :suggestion="props.preview" @close="exitPreview" />
    </div>

    <div
      v-if="place && anchor && !previewCardOpen"
      class="place-popup"
      :class="{ 'has-composer': tipComposerOpen }"
      :style="popupStyle"
    >
      <PlacePopup
        :place="place"
        :comments="comments"
        :tips="tips"
        :authed="!!auth.user"
        :my-rating="myRating"
        :rate-action="rate"
        :comment-action="addComment"
        :tip-likes="tipLikes"
        :comment-likes="commentLikes"
        :viewer-id="auth.user?.id ?? null"
        :like-tip-action="likeTip"
        :like-comment-action="likeComment"
        :all-tags="allTags"
        :add-tag-action="addPlaceTag"
        :remove-tag-action="removePlaceTag"
        :create-tag-action="createTag"
        @add-tip="tipComposerOpen = true"
        @tab-change="tipComposerOpen = false"
        @close="closePlace"
        @login="emit('login')"
      />
      <TipComposer
        v-if="tipComposerOpen"
        :tip-action="addTip"
        @close="tipComposerOpen = false"
        @created="tipComposerOpen = false"
      />
    </div>
  </section>
</template>
