<template>
  <div>
    <div class="mb-6">
      <button @click="$router.push(`/decks/${deckId}`)" class="text-primary-600 dark:text-primary-400 hover:underline mb-4">
        ← Back to Deck
      </button>
      <h1 class="text-4xl font-bold text-gray-900 dark:text-white mb-2">Quiz</h1>
    </div>

    <div v-if="loading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="questions.length === 0" class="card text-center py-12">
      <p class="text-gray-500 dark:text-gray-400 text-lg mb-4">{{ quizError || 'No words in this deck yet. Add some words to start a quiz!' }}</p>
      <button @click="$router.push(`/decks/${deckId}`)" class="btn-primary">Add Words</button>
    </div>

    <div v-else-if="currentQuestionIndex < questions.length">
      <div class="card">
        <div class="mb-4 flex justify-between items-center">
          <span class="text-sm text-gray-500 dark:text-gray-400">
            Question {{ currentQuestionIndex + 1 }} of {{ questions.length }}
          </span>
          <span class="text-sm font-semibold text-primary-600 dark:text-primary-400">
            Score: {{ score }}/{{ questions.length }}
          </span>
        </div>

        <div class="mb-6">
          <h2 class="text-3xl font-bold text-gray-900 dark:text-white mb-4">
            What is the translation of "<span class="text-primary-600 dark:text-primary-400">{{ questions[currentQuestionIndex].word }}</span>"?
          </h2>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <button
            v-for="(option, index) in questions[currentQuestionIndex].options"
            :key="index"
            @click="selectAnswer(option)"
            :disabled="selectedAnswer !== null"
            :class="[
              'p-4 rounded-lg text-left font-medium transition-all',
              selectedAnswer === null
                ? 'bg-primary-100 dark:bg-primary-900 hover:bg-primary-200 dark:hover:bg-primary-800 cursor-pointer'
                : option === questions[currentQuestionIndex].correct_answer
                ? 'bg-green-500 text-white'
                : option === selectedAnswer && option !== questions[currentQuestionIndex].correct_answer
                ? 'bg-red-500 text-white'
                : 'bg-gray-200 dark:bg-gray-700 opacity-50'
            ]"
          >
            {{ option }}
          </button>
        </div>

        <div v-if="selectedAnswer !== null" class="mt-6">
          <button @click="nextQuestion" class="btn-primary w-full">
            {{ currentQuestionIndex < questions.length - 1 ? 'Next Question' : 'View Results' }}
          </button>
        </div>
      </div>
    </div>

    <div v-else class="card text-center py-12">
      <h2 class="text-3xl font-bold text-gray-900 dark:text-white mb-4">Quiz Complete! 🎉</h2>
      <p class="text-2xl mb-6">
        Your score: <span class="text-primary-600 dark:text-primary-400 font-bold">{{ score }}/{{ questions.length }}</span>
      </p>
      <p class="text-lg text-gray-600 dark:text-gray-300 mb-8">
        {{ score === questions.length ? 'Perfect! 🌟' : score >= questions.length * 0.7 ? 'Great job! 👏' : 'Keep practicing! 💪' }}
      </p>
      <div class="flex space-x-4 justify-center">
        <button @click="restartQuiz" class="btn-primary">Try Again</button>
        <button @click="$router.push(`/decks/${deckId}`)" class="btn-secondary">Back to Deck</button>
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
const questions = ref([])
const quizError = ref('')
const currentQuestionIndex = ref(0)
const selectedAnswer = ref(null)
const score = ref(0)
const loading = ref(true)

const loadQuiz = async () => {
  try {
    loading.value = true
    const response = await api.get(`/decks/${deckId}/quiz`)
    questions.value = Array.isArray(response.data) ? response.data : []
    quizError.value = ''
  } catch (error) {
    console.error('Failed to load quiz:', error)
    questions.value = []
    quizError.value = error.response?.data?.error || 'Could not load the quiz.'
  } finally {
    loading.value = false
  }
}

const selectAnswer = (answer) => {
  if (selectedAnswer.value !== null) return
  selectedAnswer.value = answer
  if (answer === questions.value[currentQuestionIndex.value].correct_answer) {
    score.value++
  }
  // Update streak when quiz is completed
  if (currentQuestionIndex.value === questions.value.length - 1) {
    updateStreak()
  }
}

const nextQuestion = () => {
  if (currentQuestionIndex.value < questions.value.length - 1) {
    currentQuestionIndex.value++
    selectedAnswer.value = null
  } else {
    currentQuestionIndex.value++
  }
}

const restartQuiz = () => {
  currentQuestionIndex.value = 0
  selectedAnswer.value = null
  score.value = 0
  loadQuiz()
}

const updateStreak = async () => {
  try {
    await api.post('/streak')
  } catch (error) {
    console.error('Failed to update streak:', error)
  }
}

onMounted(() => {
  loadQuiz()
})
</script>
