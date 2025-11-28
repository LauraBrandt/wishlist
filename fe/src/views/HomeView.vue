<script setup>
import { onMounted, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useListStore } from '../stores/list'
import BaseLoadingIndicator from '../elements/BaseLoadingIndicator.vue'
import SidebarContainer from '../components/SidebarContainer.vue'
import TopnavContainer from '../components/TopnavContainer.vue'
import ListContainer from '../components/ListContainer.vue'

const listStore = useListStore()
const { listsLoading } = storeToRefs(listStore)
const { fetchLists } = listStore

onMounted(() => {
  fetchLists()
})

const topnavContainer = ref(null)

function closeTopnavMenu() {
  if (topnavContainer.value) {
    topnavContainer.value.closeMenu()
  }
}
</script>

<template>
  <div class="home-wrapper">
    <div v-if="listsLoading" class="loading-container">
      <BaseLoadingIndicator />
    </div>
    <template v-else>
    <SidebarContainer />
    <TopnavContainer ref="topnavContainer" />
    <ListContainer @close-topnav-menu="closeTopnavMenu" />
    </template>
  </div>
</template>

<style scoped>
.home-wrapper {
  height: 100%;
  width: 100%;
  display: flex;
}

.loading-container {
  height: 70%;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 3rem;
}

@media only screen and (max-width: 950px) {
  .home-wrapper {
    height: 100%;
    flex-direction: column;
  }
}
</style>
