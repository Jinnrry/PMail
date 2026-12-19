import { createRouter, createWebHashHistory } from 'vue-router'
import ListView from '../views/ListView.vue'
import LoginView from '../views/LoginView.vue'
import SetupView from '../views/SetupView.vue'

const router = createRouter({
  history: createWebHashHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: ListView,
    },
    {
      path: '/list',
      name: 'list',
      component: ListView,
    },
    {
      path: '/editer',
      name: 'editer',
      component: ListView,
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
    },
    {
      path: '/setup',
      name: 'setup',
      component: SetupView,
    },
    {
      path: '/detail/:id',
      name: 'detail',
      component: ListView,
    },
  ],
})

export { router }
