<script setup>
import { computed } from 'vue'
import BaseLoadingIndicator from '../elements/BaseLoadingIndicator.vue'

const props = defineProps({
  label: { type: String, default: '' },
  isTextButton: { type: Boolean, default: false },
  isDelete: { type: Boolean, default: false },
  isOutlined: { type: Boolean, default: false },
  isSmall: { type: Boolean, default: false },
  isDisabled: { type: Boolean, default: false },
  isLoading: { type: Boolean, default: false },
})

const buttonClass = computed(() => {
  let ret = 'button'
  if (props.isTextButton) {
    ret = 'text-button'
  }
  if (props.isDelete) {
    ret += ' is-delete'
  }
  if (props.isDisabled || props.isLoading) {
    ret += ' is-disabled'
  }
  if (props.isOutlined) {
    ret += ' is-outlined'
  }
  if (props.isSmall) {
    ret += ' is-small'
  }
  return ret
})

const emit = defineEmits(['click'])
</script>

<template>
  <button
    :class="buttonClass"
    :disabled="isDisabled || isLoading"
    :aria-label="label"
    @click="emit('click')"
  >
    <slot>
      {{ label }}
    </slot>
    <div v-if="isLoading" class="button-loading-container">
      <BaseLoadingIndicator class="button-loader" />
    </div>
  </button>
</template>

<style scoped>
.button {
  background-color: var(--lb-c-teal);
  color: var(--vt-c-white);
  border: 1px solid var(--lb-c-teal);
  border-radius: 6px;
  padding: 0.25rem 0.75rem;
  cursor: pointer;
  height: 30px;
  position: relative;
}

.button:hover {
  background-color: var(--lb-c-teal-dark);
  border-color: var(--lb-c-teal-dark);
}

.button.is-delete {
  background-color: var(--lb-c-red);
  border-color: var(--lb-c-red);
}

.button.is-delete:hover {
  background-color: var(--lb-c-red-dark);
  border-color: var(--lb-c-red-dark);
}

.button.is-outlined {
  background-color: var(--color-background);
  color: var(--lb-c-teal);
}

.button.is-outlined:hover {
  background-color: var(--color-background);
  color: var(--lb-c-teal-dark);
}

.button.is-delete.is-outlined {
  background-color: var(--color-background);
  color: var(--lb-c-red);
}

.button.is-delete.is-outlined:hover {
  background-color: var(--color-background);
  color: var(--lb-c-red-dark);
}

.button.is-small {
  height: auto;
}

.button.is-disabled, .text-button.is-disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.text-button {
  padding: 0.5rem;
  background: transparent;
  border: none;
  cursor: pointer;
  color: var(--lb-c-teal);
}

.text-button:hover {
  color: var(--lb-c-teal-dark);
}

.text-button.is-delete {
  color: var(--lb-c-red);
}

.text-button.is-delete:hover {
  color: var(--lb-c-red-dark);
}

.button-loading-container {
  position: absolute;
  left: 0;
  right: 0;
  top: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.button-loader {
  width: 20px;
  height: 20px;
}
</style>
