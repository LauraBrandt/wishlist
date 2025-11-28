<script setup>
import { onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useAuthStore } from './stores/auth'
import HeaderContainer from './components/HeaderContainer.vue'
import BaseLoadingIndicator from './elements/BaseLoadingIndicator.vue'

const authStore = useAuthStore()
const { setIsLoggedIn } = authStore
const { isLoggingOut } = storeToRefs(authStore)


onMounted(() => {
  setIsLoggedIn()
})
</script>

<template>
  <div class="main-wrapper">
    <header class="header-wrapper">
      <HeaderContainer />
    </header>
    <div class="body-wrapper">
      <router-view/>
    </div>
  </div>
  <div v-if="isLoggingOut" class="loading-overlay">
    <BaseLoadingIndicator />
  </div>
</template>

<style scoped>
.main-wrapper {
  height: 100vh;
}

.header-wrapper {
  height: 60px;
}

.body-wrapper {
  height: calc(100vh - 60px);
  display: flex;
}

.loading-overlay {
  position: fixed;
  left: 0;
  right: 0;
  top: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(0, 0, 0, 0.4);
  z-index: 1000;
}

@media only screen and (max-width: 950px) {
  .header-wrapper {
    height: 50px;
    z-index: 2;
  }

  .body-wrapper {
    height: calc(100vh - 50px);
    flex-direction: column;
  }
}
</style>
