<template>
  <div class="ui-pagination">
    <span class="up-total" v-if="showTotal">共 {{ total }} 条，第 {{ page }} / {{ pageCount }} 页</span>
    <div class="up-btns">
    <button class="up-btn" :disabled="page <= 1" @click="go(page - 1)" aria-label="上一页">
      <ChevronBackOutline class="up-ic" />
    </button>
    <template v-for="(it, i) in items" :key="i">
      <button
        v-if="it.type === 'page'"
        class="up-btn up-num"
        :class="{ active: it.page === page }"
        @click="go(it.page)"
      >{{ it.page }}</button>
      <button
        v-else
        class="up-btn up-more"
        :title="it.dir === 'prev' ? '向前 5 页' : '向后 5 页'"
        @click="go(it.dir === 'prev' ? page - 5 : page + 5)"
      >
        <span class="up-dots">···</span>
        <PlayBackOutline v-if="it.dir === 'prev'" class="up-ff" />
        <PlayForwardOutline v-else class="up-ff" />
      </button>
    </template>
    <button class="up-btn" :disabled="page >= pageCount" @click="go(page + 1)" aria-label="下一页">
      <ChevronForwardOutline class="up-ic" />
    </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { ChevronBackOutline, ChevronForwardOutline, PlayBackOutline, PlayForwardOutline } from '@vicons/ionicons5'

const props = defineProps({
  page: { type: Number, default: 1 },
  total: { type: Number, default: 0 },
  pageSize: { type: Number, default: 10 },
  showTotal: { type: Boolean, default: true },
})
const emit = defineEmits(['update:page'])

const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

function go(p) {
  const next = Math.min(pageCount.value, Math.max(1, p))
  if (next !== props.page) emit('update:page', next)
}

/* naive-ui 风格：首尾常显，中间窗口，超出部分折叠为可快进的省略号 */
const items = computed(() => {
  const count = pageCount.value
  const cur = props.page
  if (count <= 9) {
    return Array.from({ length: count }, (_, i) => ({ type: 'page', page: i + 1 }))
  }
  const out = [{ type: 'page', page: 1 }]
  let left = Math.max(2, cur - 2)
  let right = Math.min(count - 1, cur + 2)
  if (cur <= 4) { left = 2; right = 6 }
  if (cur >= count - 3) { left = count - 5; right = count - 1 }
  if (left > 2) out.push({ type: 'more', dir: 'prev' })
  for (let i = left; i <= right; i++) out.push({ type: 'page', page: i })
  if (right < count - 1) out.push({ type: 'more', dir: 'next' })
  out.push({ type: 'page', page: count })
  return out
})
</script>

<style scoped>
.ui-pagination { display: flex; align-items: center; gap: 8px; flex: 1; }
.up-total { font-size: 13px; color: var(--text-muted); }
.up-btns { display: flex; align-items: center; gap: 4px; margin-left: auto; }
.up-btn {
  min-width: 28px; height: 28px; padding: 0 6px;
  display: inline-flex; align-items: center; justify-content: center;
  border: 1px solid var(--border); border-radius: var(--r-s);
  background: white; color: var(--ink-3); cursor: pointer;
  font-size: 13px; font-weight: 500; font-variant-numeric: tabular-nums;
  font-family: inherit; transition: var(--t);
}
.up-btn:hover:not(:disabled) { border-color: var(--terra); color: var(--terra); }
.up-ic, .up-ff { width: 12px; height: 12px; }
.up-btn:disabled { opacity: .35; cursor: not-allowed; }
.up-num.active { border-color: var(--terra); color: var(--terra); font-weight: 700; }
.up-more { border-color: transparent; }
.up-more .up-ff { display: none; }
.up-more:hover .up-dots { display: none; }
.up-more:hover .up-ff { display: block; color: var(--terra); }
</style>
