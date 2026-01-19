import { createRouter, createWebHistory } from 'vue-router'
import Home from '../views/Home.vue'
import DeckDetail from '../views/DeckDetail.vue'
import Quiz from '../views/Quiz.vue'
import Flashcards from '../views/Flashcards.vue'
import Associations from '../views/Associations.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/decks/:id',
    name: 'DeckDetail',
    component: DeckDetail
  },
  {
    path: '/decks/:id/quiz',
    name: 'Quiz',
    component: Quiz
  },
  {
    path: '/decks/:id/flashcards',
    name: 'Flashcards',
    component: Flashcards
  },
  {
    path: '/decks/:id/associations',
    name: 'Associations',
    component: Associations
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router

