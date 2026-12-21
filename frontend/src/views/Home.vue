<template>
  <div>
    <div class="text-center mb-12">
      <h1 class="text-5xl font-bold text-gray-900 dark:text-white mb-4">
        Learn Languages Playfully
      </h1>
      <p class="text-xl text-gray-600 dark:text-gray-300 mb-8">
        Build decks, take quizzes, practice with flashcards, and track your progress
      </p>
      <button @click="showCreateModal = true" class="btn-primary text-lg px-6 py-3">
        + Create New Deck
      </button>
    </div>

    <div v-if="loading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="loadError" class="text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">{{ loadError }}</p>
      <button @click="loadDecks" class="btn-primary">Try again</button>
    </div>

    <div v-else-if="!decks || decks.length === 0" class="text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">
        No decks yet. Create your first deck to get started!
      </p>
    </div>


    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div
        v-for="deck in decks"
        :key="deck.id"
        class="card hover:shadow-xl transition-shadow"
      >
        <router-link :to="`/decks/${deck.id}`" class="block">
          <div class="flex justify-between items-start mb-4">
            <h3 class="text-xl font-bold text-gray-900 dark:text-white">{{ deck.name }}</h3>
            <span class="text-sm text-gray-500 dark:text-gray-400">{{ deck.word_count || 0 }} words</span>
          </div>
          <p class="text-gray-600 dark:text-gray-300 mb-2">{{ deck.description || 'No description' }}</p>
          <span class="text-sm text-primary-600 dark:text-primary-400 font-medium">{{ deck.language || 'Language' }}</span>
        </router-link>
        <div class="flex justify-end space-x-2 mt-4">
          <router-link
            :to="`/decks/${deck.id}/quiz`"
            class="text-sm px-3 py-1 bg-primary-100 dark:bg-primary-900 text-primary-700 dark:text-primary-300 rounded-lg hover:bg-primary-200 dark:hover:bg-primary-800"
          >
            Quiz
          </router-link>
          <router-link
            :to="`/decks/${deck.id}/flashcards`"
            class="text-sm px-3 py-1 bg-primary-100 dark:bg-primary-900 text-primary-700 dark:text-primary-300 rounded-lg hover:bg-primary-200 dark:hover:bg-primary-800"
          >
            Cards
          </router-link>
        </div>
      </div>
    </div>

    <!-- Create Deck Modal -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
      @click.self="showCreateModal = false"
    >
      <div class="card max-w-md w-full mx-4">
        <h2 class="text-2xl font-bold mb-4">Create New Deck</h2>
        <form @submit.prevent="createDeck">
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Deck Name</label>
            <input v-model="newDeck.name" type="text" class="input" required />
          </div>
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Description</label>
            <textarea v-model="newDeck.description" class="input" rows="3"></textarea>
          </div>
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Language</label>
            <input v-model="newDeck.language" type="text" class="input" placeholder="e.g., Spanish, French" />
          </div>
          <div class="flex space-x-3">
            <button type="submit" class="btn-primary flex-1">Create</button>
            <button type="button" @click="showCreateModal = false" class="btn-secondary">Cancel</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '../services/api'

const router = useRouter()
const decks = ref([])
const loading = ref(true)
const loadError = ref('')
const showCreateModal = ref(false)
const newDeck = ref({
  name: '',
  description: '',
  language: ''
})

const loadDecks = async () => {
  try {
    loading.value = true
    loadError.value = ''
    const response = await api.get('/decks')
    decks.value = Array.isArray(response.data) ? response.data : []
  } catch (error) {
    console.error('Failed to load decks:', error)
    decks.value = []
    loadError.value = 'Could not load decks. Check that the API is running.'
  } finally {
    loading.value = false
  }
}

const createDeck = async () => {
  try {
    const response = await api.post('/decks', newDeck.value)
    decks.value.unshift(response.data)
    showCreateModal.value = false
    newDeck.value = { name: '', description: '', language: '' }
    router.push(`/decks/${response.data.id}`)
  } catch (error) {
    console.error('Failed to create deck:', error)
    alert('Failed to create deck. Please try again.')
  }
}

onMounted(() => {
  loadDecks()
})
</script>
