<template>
  <div>
    <div class="mb-6">
      <button @click="$router.push(`/decks/${deckId}`)" class="text-primary-600 dark:text-primary-400 hover:underline mb-4">
        ← Back to Deck
      </button>
      <h1 class="text-4xl font-bold text-gray-900 dark:text-white mb-2">Flashcards</h1>
    </div>

    <div v-if="loading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="loadError" class="card text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">{{ loadError }}</p>
      <button @click="loadFlashcards" class="btn-primary">Try again</button>
    </div>

    <div v-else-if="cards.length === 0" class="card text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">No words in this deck yet. Add some words to start practicing!</p>
      <button @click="$router.push(`/decks/${deckId}`)" class="btn-primary">Add Words</button>
    </div>

    <div v-else class="max-w-2xl mx-auto">
      <div class="mb-4 flex justify-between items-center">
        <span class="text-sm text-gray-500 dark:text-gray-400">
          Card {{ currentIndex + 1 }} of {{ cards.length }}
        </span>
        <div class="flex space-x-2">
          <button @click="previousCard" :disabled="currentIndex === 0" class="btn-secondary text-sm" :class="{ 'opacity-50 cursor-not-allowed': currentIndex === 0 }">
            ← Previous
          </button>
          <button @click="nextCard" :disabled="currentIndex === cards.length - 1" class="btn-secondary text-sm" :class="{ 'opacity-50 cursor-not-allowed': currentIndex === cards.length - 1 }">
            Next →
          </button>
        </div>
      </div>

      <button
        type="button"
        class="card cursor-pointer min-h-[400px] flex items-center justify-center w-full text-left"
        @click="flipCard"
      >
        <div class="text-center w-full">
          <div v-if="!isFlipped" class="p-8">
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Click or press Enter to reveal</p>
            <h2 class="text-5xl font-bold text-gray-900 dark:text-white">
              {{ cards[currentIndex].word }}
            </h2>
            <p v-if="cards[currentIndex].example" class="text-gray-600 dark:text-gray-300 mt-6 italic">
              {{ cards[currentIndex].example }}
            </p>
          </div>
          <div v-else class="p-8">
            <p class="text-sm text-gray-500 dark:text-gray-400 mb-4">Translation</p>
            <h2 class="text-5xl font-bold text-primary-600 dark:text-primary-400">
              {{ cards[currentIndex].translation }}
            </h2>
            <p v-if="cards[currentIndex].example" class="text-gray-600 dark:text-gray-300 mt-6 italic">
              {{ cards[currentIndex].example }}
            </p>
          </div>
        </div>
      </button>

      <div class="mt-6 flex justify-center space-x-4">
        <button @click="shuffleCards" class="btn-secondary">
          🔀 Shuffle
        </button>
        <button @click="$router.push(`/decks/${deckId}`)" class="btn-secondary">
          Back to Deck
        </button>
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
const cards = ref([])
const currentIndex = ref(0)
const isFlipped = ref(false)
const loading = ref(true)
const loadError = ref('')

const loadFlashcards = async () => {
  try {
    loading.value = true
    loadError.value = ''
    const response = await api.get(`/decks/${deckId}/flashcards`)
    cards.value = Array.isArray(response.data) ? response.data : []
    if (cards.value.length > 0) {
      updateStreak()
    }
  } catch (error) {
    console.error('Failed to load flashcards:', error)
    cards.value = []
    loadError.value = 'Could not load flashcards.'
  } finally {
    loading.value = false
  }
}

const flipCard = () => {
  isFlipped.value = !isFlipped.value
}

const nextCard = () => {
  if (currentIndex.value < cards.value.length - 1) {
    currentIndex.value++
    isFlipped.value = false
  }
}

const previousCard = () => {
  if (currentIndex.value > 0) {
    currentIndex.value--
    isFlipped.value = false
  }
}

const shuffleCards = () => {
  for (let i = cards.value.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [cards.value[i], cards.value[j]] = [cards.value[j], cards.value[i]]
  }
  currentIndex.value = 0
  isFlipped.value = false
}

const updateStreak = async () => {
  try {
    await api.post('/streak')
  } catch (error) {
    console.error('Failed to update streak:', error)
  }
}

onMounted(() => {
  loadFlashcards()
})
</script>
