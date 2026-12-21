<template>
  <div>
    <div class="mb-6">
      <button @click="$router.push(`/decks/${deckId}`)" class="text-primary-600 dark:text-primary-400 hover:underline mb-4">
        ← Back to Deck
      </button>
      <h1 class="text-4xl font-bold text-gray-900 dark:text-white mb-2">Association Matching</h1>
      <p class="text-gray-600 dark:text-gray-300">Connect words with emojis, images, or related meanings</p>
    </div>

    <div v-if="loading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="loadError" class="card text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">{{ loadError }}</p>
      <button @click="loadWords" class="btn-primary">Try again</button>
    </div>

    <div v-else>
      <div class="card mb-6">
        <h2 class="text-2xl font-bold mb-4">Add Association</h2>
        <form @submit.prevent="createAssociation" class="space-y-4">
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-sm font-medium mb-2">Word</label>
              <select v-model="newAssociation.word_id" class="input" required>
                <option value="">Select a word</option>
                <option v-for="word in words" :key="word.id" :value="word.id">
                  {{ word.word }} ({{ word.translation }})
                </option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium mb-2">Type</label>
              <select v-model="newAssociation.type" class="input" required>
                <option value="emoji">Emoji</option>
                <option value="related">Related Word</option>
                <option value="image">Image URL</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium mb-2">Value</label>
              <input v-model="newAssociation.value" type="text" class="input" placeholder="e.g., 🍎 or 'fruit'" required />
            </div>
          </div>
          <button type="submit" class="btn-primary">Add Association</button>
        </form>
      </div>

      <div v-if="words.length === 0" class="card text-center py-12">
        <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">No words in this deck yet. Add some words first!</p>
        <button @click="$router.push(`/decks/${deckId}`)" class="btn-primary">Add Words</button>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div
          v-for="word in words"
          :key="word.id"
          class="card"
        >
          <div class="mb-4">
            <h3 class="text-xl font-bold text-gray-900 dark:text-white mb-1">{{ word.word }}</h3>
            <p class="text-gray-600 dark:text-gray-300">{{ word.translation }}</p>
          </div>

          <div v-if="word.associations && word.associations.length > 0" class="space-y-2">
            <div
              v-for="assoc in word.associations"
              :key="assoc.id"
              class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-700 rounded-lg"
            >
              <div class="flex items-center space-x-2">
                <span v-if="assoc.type === 'emoji'" class="text-2xl">{{ assoc.value }}</span>
                <span v-else-if="assoc.type === 'image'" class="text-sm text-primary-600 dark:text-primary-400">🖼️ Image</span>
                <span v-else class="text-sm">{{ assoc.value }}</span>
                <span class="text-xs text-gray-500 dark:text-gray-400">{{ assoc.type }}</span>
              </div>
              <button
                @click="deleteAssociation(assoc.id)"
                class="text-red-600 dark:text-red-400 hover:underline text-sm"
              >
                Delete
              </button>
            </div>
          </div>
          <div v-else class="text-sm text-gray-500 dark:text-gray-400 italic">
            No associations yet
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '../services/api'

const route = useRoute()
const router = useRouter()
const deckId = route.params.id
const words = ref([])
const loading = ref(true)
const loadError = ref('')
const newAssociation = ref({
  word_id: '',
  type: 'emoji',
  value: ''
})

const loadWords = async () => {
  try {
    loading.value = true
    loadError.value = ''
    const response = await api.get(`/decks/${deckId}/words`)
    words.value = Array.isArray(response.data) ? response.data : []
  } catch (error) {
    console.error('Failed to load words:', error)
    words.value = []
    loadError.value = 'Could not load associations.'
  } finally {
    loading.value = false
  }
}

const createAssociation = async () => {
  try {
    await api.post('/associations', {
      word_id: parseInt(newAssociation.value.word_id),
      type: newAssociation.value.type,
      value: newAssociation.value.value
    })
    await loadWords()
    newAssociation.value = { word_id: '', type: 'emoji', value: '' }
  } catch (error) {
    console.error('Failed to create association:', error)
    alert('Failed to create association. Please try again.')
  }
}

const deleteAssociation = async (id) => {
  if (!confirm('Are you sure you want to delete this association?')) return
  try {
    await api.delete(`/associations/${id}`)
    await loadWords()
  } catch (error) {
    console.error('Failed to delete association:', error)
    alert('Failed to delete association. Please try again.')
  }
}

onMounted(() => {
  loadWords()
})
</script>
