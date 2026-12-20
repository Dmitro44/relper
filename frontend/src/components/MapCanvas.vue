<script setup lang="ts">
import * as maplibregl from 'maplibre-gl'
import maplibreWorkerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?url'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { Place } from '../types'

maplibregl.setWorkerUrl(maplibreWorkerUrl)

const props = defineProps<{
  places: Place[]
  selectedId: string | null
  center: { lat: number; lng: number }
  picking: boolean
  preview: { lat: number; lng: number; name: string } | null
}>()

const emit = defineEmits<{
  select: [id: string]
  'map-click': [point: { lat: number; lng: number }]
  anchor: [point: { x: number; y: number } | null]
  'preview-click': []
}>()

const container = ref<HTMLDivElement | null>(null)
let map: maplibregl.Map | null = null
let markers: maplibregl.Marker[] = []
let previewMarker: maplibregl.Marker | null = null

const mapStyle = 'https://tiles.openfreemap.org/styles/bright'

function emitAnchor(): void {
  if (!map) {
    emit('anchor', null)
    return
  }

  if (props.selectedId) {
    const place = props.places.find((item) => item.id === props.selectedId)
    if (place) {
      const point = map.project([place.coordinates.lng, place.coordinates.lat])
      emit('anchor', { x: point.x, y: point.y })
      return
    }
  }

  if (props.preview) {
    const point = map.project([props.preview.lng, props.preview.lat])
    emit('anchor', { x: point.x, y: point.y })
    return
  }

  emit('anchor', null)
}

function renderMarkers(): void {
  if (!map) {
    return
  }

  markers.forEach((marker) => marker.remove())
  markers = props.places.map((place) => {
    const element = document.createElement('button')
    element.type = 'button'
    element.className = place.id === props.selectedId ? 'map-pin is-selected' : 'map-pin'
    element.setAttribute('aria-label', place.name)
    element.addEventListener('click', (event) => {
      event.stopPropagation()
      if (props.picking) {
        emit('map-click', { lat: place.coordinates.lat, lng: place.coordinates.lng })
        return
      }
      emit('select', place.id)
    })

    const dot = document.createElement('span')
    dot.className = 'map-pin-dot'
    element.appendChild(dot)

    return new maplibregl.Marker({ element, anchor: 'center' })
      .setLngLat([place.coordinates.lng, place.coordinates.lat])
      .addTo(map!)
  })
}

function focusSelected(): void {
  if (!map || !props.selectedId) {
    return
  }

  const place = props.places.find((item) => item.id === props.selectedId)
  if (!place) {
    return
  }

  map.flyTo({
    center: [place.coordinates.lng, place.coordinates.lat],
    zoom: Math.max(13, map.getZoom()),
  })
}

function renderPreview(): void {
  previewMarker?.remove()
  previewMarker = null

  if (!map || !props.preview) {
    return
  }

  const element = document.createElement('button')
  element.type = 'button'
  element.className = 'suggestion-pin'
  element.title = props.preview.name
  element.setAttribute('aria-label', `Предложенное место: ${props.preview.name}`)
  element.addEventListener('click', (event) => {
    event.stopPropagation()
    emit('preview-click')
    requestAnimationFrame(emitAnchor)
  })

  previewMarker = new maplibregl.Marker({ element, anchor: 'bottom' })
    .setLngLat([props.preview.lng, props.preview.lat])
    .addTo(map)

  map.flyTo({
    center: [props.preview.lng, props.preview.lat],
    zoom: Math.max(14, map.getZoom()),
  })
}

function resize(): void {
  map?.resize()
  emitAnchor()
}

onMounted(() => {
  if (!container.value) {
    return
  }

  map = new maplibregl.Map({
    container: container.value,
    style: mapStyle,
    center: [props.center.lng, props.center.lat],
    zoom: 11,
  })

  map.addControl(new maplibregl.NavigationControl({ showCompass: false }), 'top-right')
  map.on('load', () => {
    renderMarkers()
    renderPreview()
    focusSelected()
    map?.resize()
    emitAnchor()
  })
  map.on('move', emitAnchor)
  map.on('zoom', emitAnchor)
  map.on('resize', emitAnchor)
  map.on('click', (event) => {
    emit('map-click', { lat: event.lngLat.lat, lng: event.lngLat.lng })
    requestAnimationFrame(emitAnchor)
  })

  renderMarkers()
  requestAnimationFrame(() => map?.resize())
  window.addEventListener('resize', resize)
})

watch(
  () => props.places,
  () => {
    renderMarkers()
    requestAnimationFrame(emitAnchor)
  },
  { deep: true },
)

watch(
  () => props.selectedId,
  () => {
    renderMarkers()
    focusSelected()
    requestAnimationFrame(emitAnchor)
  },
)

watch(
  () => props.center,
  (center) => {
    map?.flyTo({ center: [center.lng, center.lat], zoom: 11 })
  },
  { deep: true },
)

watch(
  () => props.preview,
  () => {
    renderPreview()
    requestAnimationFrame(emitAnchor)
  },
  { deep: true },
)

onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  markers.forEach((marker) => marker.remove())
  markers = []
  previewMarker?.remove()
  previewMarker = null
  map?.remove()
  map = null
})
</script>

<template>
  <div ref="container" class="map-canvas" aria-label="Карта мест"></div>
</template>
