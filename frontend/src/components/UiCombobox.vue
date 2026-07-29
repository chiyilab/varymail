<template>
  <div class="ui-combobox" :class="{ open }" ref="root">
    <button type="button" class="ui-combobox-trigger input" @click="toggle">
      <span class="ui-combobox-label" :class="{ placeholder: !selected }">{{ selected ? selected.label : placeholder }}</span>
      <ChevronDownOutline class="ui-combobox-arrow" />
    </button>
    <Transition name="ui-combobox-pop">
      <div class="ui-combobox-menu" v-if="open">
        <div class="ui-combobox-search">
          <SearchOutline class="ui-combobox-search-ic" />
          <input
            ref="searchEl"
            class="ui-combobox-search-input"
            v-model="query"
            :placeholder="searchPlaceholder"
          />
        </div>
        <ul class="ui-combobox-list">
          <li
            v-for="opt in filtered"
            :key="opt.value"
            class="ui-combobox-option"
            :class="{ selected: opt.value === modelValue }"
            @click="pick(opt)"
          >
            <span class="ui-combobox-option-label">{{ opt.label }}</span>
            <span class="ui-combobox-option-sub" v-if="opt.sub">{{ opt.sub }}</span>
            <CheckmarkOutline v-if="opt.value === modelValue" class="ui-combobox-check" />
          </li>
          <li class="ui-combobox-empty" v-if="!filtered.length">无匹配项</li>
        </ul>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { ChevronDownOutline, CheckmarkOutline, SearchOutline } from '@vicons/ionicons5'

const props = defineProps({
  modelValue: { type: [String, Number], default: '' },
  options: { type: Array, default: () => [] },
  placeholder: { type: String, default: '请选择' },
  searchPlaceholder: { type: String, default: '搜索...' },
})
const emit = defineEmits(['update:modelValue', 'change'])

const open = ref(false)
const query = ref('')
const root = ref(null)
const searchEl = ref(null)

const selected = computed(() => props.options.find(o => o.value === props.modelValue))
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.options
  return props.options.filter(o =>
    String(o.label).toLowerCase().includes(q) ||
    String(o.sub || '').toLowerCase().includes(q)
  )
})

function toggle() {
  open.value = !open.value
  if (open.value) {
    query.value = ''
    nextTick(() => searchEl.value?.focus())
  }
}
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
.ui-combobox { position: relative; width: 100%; }

.ui-combobox-trigger {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  width: 100%; cursor: pointer; text-align: left;
}
.ui-combobox.open .ui-combobox-trigger {
  border-color: var(--terra);
  box-shadow: 0 0 0 3px var(--terra-soft);
}
.ui-combobox-label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ui-combobox-label.placeholder { color: var(--ink-4); }
.ui-combobox-arrow {
  width: 13px; height: 13px; flex-shrink: 0; color: var(--ink-4);
  transition: transform .2s var(--ease);
}
.ui-combobox.open .ui-combobox-arrow { transform: rotate(180deg); color: var(--terra); }

.ui-combobox-menu {
  position: absolute; top: calc(100% + 6px); left: 0; right: 0; z-index: 210;
  background: white; border: 1px solid var(--border);
  border-radius: var(--r); box-shadow: var(--sh3);
  overflow: hidden;
}
.ui-combobox-search { position: relative; padding: 8px; border-bottom: 1px solid var(--border); }
.ui-combobox-search-ic {
  position: absolute; left: 18px; top: 50%; transform: translateY(-50%);
  width: 14px; height: 14px; color: var(--ink-4); pointer-events: none;
}
.ui-combobox-search-input {
  width: 100%; padding: 7px 10px 7px 32px;
  border: 1px solid var(--border-2); border-radius: var(--r-s);
  font-size: 13px; color: var(--ink); outline: none; font-family: inherit;
  background: white;
}
.ui-combobox-search-input:focus { border-color: var(--terra); box-shadow: 0 0 0 3px var(--terra-soft); }

.ui-combobox-list { list-style: none; padding: 5px; margin: 0; max-height: 240px; overflow-y: auto; }
.ui-combobox-option {
  display: flex; align-items: center; gap: 8px;
  padding: 8px 10px; border-radius: var(--r-s);
  font-size: 13px; color: var(--ink-2); cursor: pointer;
  transition: var(--t);
}
.ui-combobox-option:hover { background: var(--cream-2); color: var(--ink); }
.ui-combobox-option.selected { background: var(--terra-soft); color: var(--terra); font-weight: 600; }
.ui-combobox-option-label { flex-shrink: 0; }
.ui-combobox-option-sub {
  flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  font-size: 11.5px; color: var(--ink-4); font-family: ui-monospace, monospace;
}
.ui-combobox-option.selected .ui-combobox-option-sub { color: var(--terra); }
.ui-combobox-check { width: 13px; height: 13px; flex-shrink: 0; }
.ui-combobox-empty { padding: 14px 10px; text-align: center; font-size: 12.5px; color: var(--ink-4); }

.ui-combobox-pop-enter-active, .ui-combobox-pop-leave-active { transition: opacity .16s var(--ease), transform .16s var(--ease); }
.ui-combobox-pop-enter-from, .ui-combobox-pop-leave-to { opacity: 0; transform: translateY(-6px); }
</style>
