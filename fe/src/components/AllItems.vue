<script setup>
import { computed, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useToast } from 'vue-toastification'
import { useListStore } from '../stores/list'
import BaseButton from '../elements/BaseButton.vue'
import BaseModal from '../elements/BaseModal.vue'
import SingleItem from './SingleItem.vue'
import api from '../api'

const toast = useToast()

const NUM_ITEMS_INITIAL = 5

const listStore = useListStore()
const { selectedList, selectedListId } = storeToRefs(listStore)
const { fetchLists } = listStore

defineProps({
  isMyList: { type: Boolean, default: false },
  canViewListStatus: { type: Boolean, default: false },
})

const isSaving = ref(false)

const items = computed(() => selectedList.value?.items || [])
const tempItems = ref([...items.value])
const itemRefs = ref([])
const hasUnsavedItem = computed(() => tempItems.value.some(item => !item.id))

const addModalActive = ref(false)
const numItemsToAdd = ref(NUM_ITEMS_INITIAL)

const lastItemBeingAddedIndex = computed(() => tempItems.value.findLastIndex(item => !item.id))

watch(
  items,
  () => {
    tempItems.value = [...items.value]
  },
  { immediate: true },
)

function showNumItemsToAdd() {
  numItemsToAdd.value = NUM_ITEMS_INITIAL
  addModalActive.value = true
}

function addItems() {
  addModalActive.value = false
  const newItems = []
  for (let i = 0; i < numItemsToAdd.value; i += 1) {
    newItems.push({
      name: '',
      description: '',
    })
  }
  tempItems.value = [...tempItems.value, ...newItems]
}

function cancelAddItems() {
  tempItems.value = tempItems.value.filter(item => !!item.id)
}

async function saveAddedItems() {
  isSaving.value = true
  const newItems = []
  tempItems.value.forEach((item, index) => {
    if (!item.id) {
      const itemRef = itemRefs.value[index]
      const itemName = itemRef?.itemNameForEdit || ''
      const itemDescription = itemRef?.itemDescriptionForEdit || ''
      if (itemName || itemDescription) {
        newItems.push({
          name: itemName,
          description: itemDescription,
        })
      }
    }
  })
  const url = `/lists/${selectedListId.value}/items`
  const result = await api.post(url, newItems)
  if (result.error) {
    toast.error(result.error.response.data || result.error.message)
  } else {
    fetchLists()
  }
  isSaving.value = false
}

async function saveItemAtIndex(index, newItem) {
  isSaving.value = true
  const item = tempItems.value[index]
  const itemToSave = {
    name: newItem.name,
    description: newItem.description,
  }
  const url = `/lists/${selectedListId.value}/items${item.id ? `/${item.id}` : ''}`
  const result = await api.post(url, itemToSave)
  if (result.error) {
    toast.error(result.error.response.data || result.error.message)
  } else {
    fetchLists()
  }
  isSaving.value = false
}

async function deleteItemAtIndex(index) {
  isSaving.value = true
  const item = tempItems.value[index]
  if (item.id) {
    const url = `/lists/${selectedListId.value}/items/${item.id}`
    const result = await api.delete(url)
    if (result.error) {
      toast.error(result.error.response.data || result.error.message)
    } else {
      fetchLists()
    }
  } else {
    tempItems.value.splice(index, 1)
  }
  isSaving.value = false
}

async function markBoughtItemAtIndex(index, isBought) {
  isSaving.value = true
  const item = tempItems.value[index]
  const url = `/lists/${selectedListId.value}/items/${item.id}/is_bought`
  const toPost = {
    is_bought: isBought,
  }
  const result = await api.post(url, toPost)
  if (result.error) {
    toast.error(result.error.response.data || result.error.message)
  } else {
    fetchLists()
  }
  isSaving.value = false
}
</script>

<template>
  <section>
    <h2 class="section-header">Items</h2>
     <div>
      <div v-if="canViewListStatus && tempItems.length > 0" class="bought-label">Is Already Bought?</div>
      <SingleItem
        v-for="(item, index) in tempItems"
        :key="item.id"
        ref="itemRefs"
        :item="item"
        :is-my-list="isMyList"
        :can-view-list-status="canViewListStatus"
        :is-last-item-being-added="lastItemBeingAddedIndex === index"
        :is-saving="isSaving"
        @cancel-add="cancelAddItems"
        @save-add="saveAddedItems"
        @save="saveItemAtIndex(index, $event)"
        @delete="deleteItemAtIndex(index)"
        @mark-bought="markBoughtItemAtIndex(index, $event)"
      />
      <div v-if="tempItems.length === 0" class="empty-state">
        There are no items on this list.
      </div>
    </div>
    <div v-if="isMyList && !hasUnsavedItem">
      <BaseButton
        label="Add Items"
        :is-loading="isSaving"
        class="add-button"
        @click="showNumItemsToAdd"
      />
    </div>
    <BaseModal
      v-model:active="addModalActive"
      title="Add Items to Wish List"
      aria-label="add items modal"
    >
      How many items would you like to add?
      <input v-model="numItemsToAdd" type="number" class="num-items-input" />
      <template #footer>
        <div/>
        <BaseButton
          label="Add Items"
          :is-loading="isSaving"
          @click="addItems"
        />
      </template>
    </BaseModal>
  </section>
</template>

<style scoped>
.section-header {
  font-family: var(--header-font);
  font-weight: 600;
  font-size: 1.25rem;
}

.add-button {
  margin-top: 0.5rem;
}

.bought-label {
  font-size: 0.85rem;
  font-weight: 500;
  color: var(--lb-c-violet);
  margin-top: 0.75rem;
  margin-bottom: -0.5rem;
  width: 4rem;
  text-align: center;
  line-height: 1.25;
}

.num-items-input {
  display: block;
  margin-top: 1rem;
  font-size: 1.25rem;
  width: 70px;
  padding: 0.25rem;
}

.empty-state {
  font-style: italic;
  color: grey;
  margin-top: 0.5rem;
  margin-bottom: 1rem;
}

@media only screen and (max-width: 950px) {
  .bought-label {
    margin-bottom: 0;
    text-align: left;
  }
}
</style>
