<template>
  <div v-if="route.path === '/login'">
    <router-view></router-view>
  </div>
  <a-layout v-else style="min-height: 100vh">
    <a-layout-sider v-model:collapsed="collapsed" collapsible>
      <div class="logo">AI News</div>
      <a-menu v-model:selectedKeys="selectedKeys" theme="dark" mode="inline">
        <a-menu-item key="news">
          <router-link to="/">
            <span class="nav-text">News List</span>
          </router-link>
        </a-menu-item>
        <a-menu-item key="feeds">
          <router-link to="/feeds">
            <span class="nav-text">Feed Management</span>
          </router-link>
        </a-menu-item>
      </a-menu>
    </a-layout-sider>
    <a-layout>
      <a-layout-header style="background: #fff; padding: 0; display: flex; justify-content: flex-end; align-items: center; padding-right: 24px;">
        <div v-if="authStore.isLoggedIn" style="display: flex; align-items: center; gap: 16px;">
          <span>Welcome, {{ authStore.user.username }}</span>
          <a-button type="link" @click="handleLogout">Logout</a-button>
        </div>
      </a-layout-header>
      <a-layout-content style="margin: 0 16px">
        <div :style="{ padding: '24px', background: '#fff', minHeight: '360px', marginTop: '16px' }">
          <router-view></router-view>
        </div>
      </a-layout-content>
      <a-layout-footer style="text-align: center">
        AI News System ©2025 Created by Trae
      </a-layout-footer>
    </a-layout>
  </a-layout>
</template>

<script setup>
import { ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from './stores/auth';

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const collapsed = ref(false);
const selectedKeys = ref(['news']);

const handleLogout = () => {
  authStore.logout();
  router.push('/login');
};

watch(
  () => route.path,
  (path) => {
    if (path === '/feeds') {
      selectedKeys.value = ['feeds'];
    } else {
      selectedKeys.value = ['news'];
    }
  },
  { immediate: true }
);
</script>

<style>
.logo {
  height: 32px;
  margin: 16px;
  background: rgba(255, 255, 255, 0.3);
  color: white;
  text-align: center;
  line-height: 32px;
  font-weight: bold;
}
</style>
