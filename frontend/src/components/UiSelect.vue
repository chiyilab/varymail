<template>
  <div class="ui-select" :class="{ open }" ref="root">
    <button type="button" class="ui-select-trigger input" @click="toggle">
      <span class="ui-select-label" :class="{ placeholder: !selected }">{{ selected ? selected.label : placeholder }}</span>
      <ChevronDownOutline class="ui-select-arrow" />
    </button>
    <Transition name="ui-select-pop">
      <ul class="ui-select-menu" v-if="open">
        <li
          v-for="opt in options"
          :key="opt.value"
          class="ui-select-option"
          :class="{ selected: opt.value === modelValue }"
          @click="pick(opt)"
        >
          <span>{{ opt.label }}</span>
          <CheckmarkOutline v-if="opt.value === modelValue" class="ui-select-check" />
        </li>
      </ul>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ChevronDownOutline, CheckmarkOutline } from '@vicons/ionicons5'

const props = defineProps({
  modelValue: { type: [String, Number], default: '' },
  options: { type: Array, default: () => [] },
  placeholder: { type: String, default: '请选择' },
})
const emit = defineEmits(['update:modelValue', 'change'])

const open = ref(false)
const root = ref(null)
const selected = computed(() => props.options.find(o => o.value === props.modelValue))

function toggle() { open.value = !open.value }
function pick(opt) {
  open.value = false
  if (opt.value !== props.modelValue) {
    emit('update:modelValue', opt.value)
    emit('change', opt.value)
  }
}
function onClickOutside(e) {
  if (root.value && !root.value.contains(e.target)) open.value = false
}
onMounted(() => document.addEventListener('click', onClickOutside))
onUnmounted(() => document.removeEventListener('click', onClickOutside))
</script>

<style scoped>
.ui-select { position: relative; width: 100%; }

.ui-select-trigger {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  width: 100%; cursor: pointer; text-align: left;
}
.ui-select.open .ui-select-trigger {
  border-color: var(--terra);
  box-shadow: 0 0 0 3px var(--terra-soft);
}
.ui-select-label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ui-select-label.placeholder { color: var(--ink-4); }
.ui-select-arrow {
  width: 13px; height: 13px; flex-shrink: 0; color: var(--ink-4);
  transition: transform .2s var(--ease);
}
.ui-select.open .ui-select-arrow { transform: rotate(180deg); color: var(--terra); }

.ui-select-menu {
  position: absolute; top: calc(100% + 6px); left: 0; right: 0; z-index: 200;
  list-style: none; padding: 5px;
  background: white; border: 1px solid var(--border);
  border-radius: var(--r); box-shadow: var(--sh3);
  max-height: 260px; overflow-y: auto;
}
.ui-select-option {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 8px 10px; border-radius: var(--r-s);
  font-size: 13px; color: var(--ink-2); cursor: pointer;
  transition: var(--t); white-space: nowrap;
}
.ui-select-option:hover { background: var(--cream-2); color: var(--ink); }
.ui-select-option.selected { background: var(--terra-soft); color: var(--terra); font-weight: 600; }
.ui-select-check { width: 13px; height: 13px; flex-shrink: 0; }

.ui-select-pop-enter-active, .ui-select-pop-leave-active { transition: opacity .16s var(--ease), transform .16s var(--ease); }
.ui-select-pop-enter-from, .ui-select-pop-leave-to { opacity: 0; transform: translateY(-6px); }
</style>
