<template>
  <div>
    <div v-if="loading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="loadError" class="text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">{{ loadError }}</p>
      <button @click="$router.push('/')" class="btn-primary">Back to Decks</button>
    </div>

    <div v-else-if="deck">
      <div class="mb-6">
        <button @click="$router.push('/')" class="text-primary-600 dark:text-primary-400 hover:underline mb-4">
          ← Back to Decks
        </button>
        <div class="flex flex-col gap-4 lg:flex-row lg:justify-between lg:items-start">
          <div>
            <h1 class="text-4xl font-bold text-gray-900 dark:text-white mb-2">{{ deck.name }}</h1>
            <p class="text-gray-600 dark:text-gray-300 mb-4">{{ deck.description || 'No description' }}</p>
            <span class="inline-block px-3 py-1 bg-primary-100 dark:bg-primary-900 text-primary-700 dark:text-primary-300 rounded-full text-sm font-medium">
              {{ deck.language || 'Language' }}
            </span>
          </div>
          <div class="flex flex-wrap gap-2">
            <button @click="$router.push(`/decks/${deck.id}/quiz`)" class="btn-primary">
              📝 Start Quiz
            </button>
            <button @click="$router.push(`/decks/${deck.id}/flashcards`)" class="btn-primary">
              🎴 Flashcards
            </button>
            <button @click="$router.push(`/decks/${deck.id}/associations`)" class="btn-secondary">
              🔗 Associations
            </button>
          </div>
        </div>
      </div>

      <div class="card mb-6">
        <div class="flex justify-between items-center mb-4">
          <h2 class="text-2xl font-bold">Words</h2>
          <button @click="showAddWordModal = true" class="btn-primary">
            + Add Word
          </button>
        </div>

        <div v-if="!words || words.length === 0" class="text-center py-8 text-gray-500 dark:text-gray-400">
          No words yet. Add your first word to get started!
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="word in words"
            :key="word.id"
            class="p-4 bg-gray-50 dark:bg-gray-700 rounded-lg flex justify-between items-start"
          >
            <div class="flex-1">
              <div class="flex items-center space-x-3 mb-2">
                <span class="text-xl font-bold text-gray-900 dark:text-white">{{ word.word }}</span>
                <span class="text-gray-400">→</span>
                <span class="text-lg text-gray-700 dark:text-gray-300">{{ word.translation }}</span>
              </div>
              <p v-if="word.example" class="text-sm text-gray-600 dark:text-gray-400 italic">
                {{ word.example }}
              </p>
              <div v-if="word.associations && word.associations.length > 0" class="mt-2 flex flex-wrap gap-2">
                <span
                  v-for="assoc in word.associations"
                  :key="assoc.id"
                  class="text-xs px-2 py-1 bg-primary-100 dark:bg-primary-900 text-primary-700 dark:text-primary-300 rounded"
                >
                  {{ assoc.type === 'emoji' ? assoc.value : `${assoc.type}: ${assoc.value}` }}
                </span>
              </div>
            </div>
            <div class="flex space-x-2 ml-4">
              <button @click="editWord(word)" class="text-primary-600 dark:text-primary-400 hover:underline">
                Edit
              </button>
              <button @click="deleteWord(word.id)" class="text-red-600 dark:text-red-400 hover:underline">
                Delete
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="flex justify-end space-x-2">
        <button @click="showEditModal = true" class="btn-secondary">Edit Deck</button>
        <button @click="deleteDeck" class="btn-secondary text-red-600 dark:text-red-400">Delete Deck</button>
      </div>
    </div>

    <!-- Add/Edit Word Modal -->
    <div
      v-if="showAddWordModal || showEditWordModal"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
      @click.self="closeWordModal"
    >
      <div class="card max-w-md w-full mx-4">
        <h2 class="text-2xl font-bold mb-4">{{ showEditWordModal ? 'Edit Word' : 'Add New Word' }}</h2>
        <form @submit.prevent="saveWord">
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Word</label>
            <input v-model="currentWord.word" type="text" class="input" required />
          </div>
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Translation</label>
            <input v-model="currentWord.translation" type="text" class="input" required />
          </div>
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Example (optional)</label>
            <textarea v-model="currentWord.example" class="input" rows="2"></textarea>
          </div>
          <div class="flex space-x-3">
            <button type="submit" class="btn-primary flex-1">Save</button>
            <button type="button" @click="closeWordModal" class="btn-secondary">Cancel</button>
          </div>
        </form>
      </div>
    </div>

    <!-- Edit Deck Modal -->
    <div
      v-if="showEditModal"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
      @click.self="showEditModal = false"
    >
      <div class="card max-w-md w-full mx-4">
        <h2 class="text-2xl font-bold mb-4">Edit Deck</h2>
        <form @submit.prevent="updateDeck">
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Deck Name</label>
            <input v-model="deck.name" type="text" class="input" required />
          </div>
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Description</label>
            <textarea v-model="deck.description" class="input" rows="3"></textarea>
          </div>
          <div class="mb-4">
            <label class="block text-sm font-medium mb-2">Language</label>
            <input v-model="deck.language" type="text" class="input" />
          </div>
          <div class="flex space-x-3">
            <button type="submit" class="btn-primary flex-1">Update</button>
            <button type="button" @click="showEditModal = false" class="btn-secondary">Cancel</button>
          </div>
        </form>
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
const deck = ref(null)
const words = ref([])
const loading = ref(true)
const loadError = ref('')
const showAddWordModal = ref(false)
const showEditWordModal = ref(false)
const showEditModal = ref(false)
const currentWord = ref({
  word: '',
  translation: '',
  example: ''
})
const editingWordId = ref(null)

const loadDeck = async () => {
  try {
    loading.value = true
    loadError.value = ''
    const response = await api.get(`/decks/${route.params.id}`)
    deck.value = response.data
  } catch (error) {
    console.error('Failed to load deck:', error)
    deck.value = null
    loadError.value = error.response?.status === 404 ? 'Deck not found.' : 'Could not load this deck.'
  } finally {
    loading.value = false
  }
}

const loadWords = async () => {
  try {
    const response = await api.get(`/decks/${route.params.id}/words`)
    words.value = Array.isArray(response.data) ? response.data : []
  } catch (error) {
    console.error('Failed to load words:', error)
    words.value = []
  }
}

const saveWord = async () => {
  try {
    if (editingWordId.value) {
      await api.put(`/words/${editingWordId.value}`, currentWord.value)
    } else {
      await api.post(`/decks/${route.params.id}/words`, currentWord.value)
    }
    await loadWords()
    closeWordModal()
  } catch (error) {
    console.error('Failed to save word:', error)
    alert('Failed to save word. Please try again.')
  }
}

const editWord = (word) => {
  currentWord.value = { ...word }
  editingWordId.value = word.id
  showEditWordModal.value = true
}

const deleteWord = async (id) => {
  if (!confirm('Are you sure you want to delete this word?')) return
  try {
    await api.delete(`/words/${id}`)
    await loadWords()
  } catch (error) {
    console.error('Failed to delete word:', error)
    alert('Failed to delete word. Please try again.')
  }
}

const updateDeck = async () => {
  try {
    await api.put(`/decks/${route.params.id}`, deck.value)
    showEditModal.value = false
  } catch (error) {
    console.error('Failed to update deck:', error)
    alert('Failed to update deck. Please try again.')
  }
}

const deleteDeck = async () => {
  if (!confirm('Are you sure you want to delete this deck? All words will be deleted.')) return
  try {
    await api.delete(`/decks/${route.params.id}`)
    router.push('/')
  } catch (error) {
    console.error('Failed to delete deck:', error)
    alert('Failed to delete deck. Please try again.')
  }
}

const closeWordModal = () => {
  showAddWordModal.value = false
  showEditWordModal.value = false
  currentWord.value = { word: '', translation: '', example: '' }
  editingWordId.value = null
}

onMounted(() => {
  loadDeck()
  loadWords()
})
</script>

