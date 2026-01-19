<template>
  <div class="min-h-screen bg-gradient-to-br from-primary-50 to-primary-100 dark:from-gray-900 dark:to-gray-800">
    <nav class="bg-white dark:bg-gray-800 shadow-sm border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center h-16">
          <div class="flex items-center space-x-4">
            <router-link to="/" class="text-2xl font-bold text-primary-600 dark:text-primary-400">
              ✨ LinguaSpark
            </router-link>
          </div>
          <div class="flex items-center space-x-4">
            <button
              @click="toggleTheme"
              class="p-2 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
              :aria-label="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
            >
              <span v-if="isDark">☀️</span>
              <span v-else>🌙</span>
            </button>
            <div v-if="streak" class="flex items-center space-x-2 px-3 py-1 bg-primary-100 dark:bg-primary-900 rounded-full">
              <span class="text-xl">🔥</span>
              <span class="font-semibold text-primary-700 dark:text-primary-300">{{ streak.current_streak }}</span>
            </div>
          </div>
        </div>
      </div>
    </nav>

    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import api from './services/api'

const router = useRouter()
const isDark = ref(false)
const streak = ref(null)

const toggleTheme = () => {
  isDark.value = !isDark.value
  if (isDark.value) {
    document.documentElement.classList.add('dark')
    localStorage.setItem('theme', 'dark')
  } else {
    document.documentElement.classList.remove('dark')
    localStorage.setItem('theme', 'light')
  }
}

onMounted(() => {
  // Load theme preference
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'dark' || (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }

  // Load streak
  loadStreak()
})

const loadStreak = async () => {
  try {
    const response = await api.get('/streak')
    streak.value = response.data
  } catch (error) {
    console.error('Failed to load streak:', error)
  }
}

// Reload streak when route changes (to reflect updates from child components)
watch(() => router.currentRoute.value.path, () => {
  loadStreak()
})
</script>

