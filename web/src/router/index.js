import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/routers' },
  { path: '/routers', component: () => import('../views/RouterPage.vue'), meta: { title: '路由管理' } },
  { path: '/roles', component: () => import('../views/RolePage.vue'), meta: { title: '角色管理' } },
  { path: '/users', component: () => import('../views/UserPage.vue'), meta: { title: '用户管理' } },
  { path: '/user-roles', component: () => import('../views/UserRolePage.vue'), meta: { title: '用户角色分配' } },
  { path: '/router-roles', component: () => import('../views/RouterRolePage.vue'), meta: { title: '角色路由分配' } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
