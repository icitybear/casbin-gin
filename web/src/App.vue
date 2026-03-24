<template>
  <div class="app-wrapper">
    <div class="app-sidebar">
      <t-menu :value="activeRoute" @change="handleMenuChange">
        <t-menu-item value="/routers">路由管理</t-menu-item>
        <t-menu-item value="/roles">角色管理</t-menu-item>
        <t-menu-item value="/users">用户管理</t-menu-item>
        <t-menu-item value="/user-roles">用户角色分配</t-menu-item>
        <t-menu-item value="/router-roles">角色路由分配</t-menu-item>
      </t-menu>
    </div>
    <div class="app-main">
      <router-view />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()

const activeRoute = computed(() => route.path)

function handleMenuChange(value) {
  router.push(value)
}
</script>

<style>
html, body, #app {
  margin: 0;
  padding: 0;
  height: 100%;
  overflow: hidden;
}

.app-wrapper {
  display: flex;
  height: 100vh;
  width: 100vw;
}

.app-sidebar {
  width: 200px;
  min-width: 200px;
  max-width: 200px;
  height: 100%;
  overflow-y: auto;
  border-right: 1px solid #e7e7e7;
  box-sizing: border-box;
}

.app-main {
  flex: 1;
  height: 100%;
  padding: 24px;
  overflow-y: auto;
  box-sizing: border-box;
}
</style>
