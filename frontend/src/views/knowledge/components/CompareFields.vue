<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { compareDocumentFields, type EvidenceReport } from '@/api/knowledge-base/evidence'

const props = defineProps<{
  kbId: string
  documents: { id: string; name: string }[]
  disabled?: boolean
}>()
const emit = defineEmits<{ open: [id: string] }>()
const { t } = useI18n()
const visible = ref(false)
const input = ref('')
const busy = ref(false)
const errors = computed(() => ({
  changed: t('knowledgeBase.evidence.changed'),
  tooLarge: t('knowledgeBase.evidence.tooLarge'),
  unavailable: t('knowledgeBase.evidence.unavailable'),
  failed: t('knowledgeBase.evidence.failed'),
}))
const errorKey = ref<keyof typeof errors.value>()
const report = shallowRef<EvidenceReport>()
const checked = ref(false)
const statusLabels = computed(() => ({
  potential_conflict: t('knowledgeBase.evidence.potential_conflict'),
  observed: t('knowledgeBase.evidence.observed'),
  missing: t('knowledgeBase.evidence.missing'),
}))
const ids = computed(() => props.documents.map(doc => doc.id))
const fields = computed(() => input.value.split(/\r?\n/).map(s => s.trim()).filter(Boolean))
const invalid = computed(() => fields.value.length > 8 ||
  fields.value.length !== new Set(fields.value).size ||
  fields.value.some(label => /[:：\p{Cc}]/u.test(label) || new TextEncoder().encode(label).length > 256))

// A missing field is a property of a whole document only when none of its
// eligible chunks matched. Multiple quotes in the same file remain visible.
const results = computed(() => {
  const data = report.value
  if (!data) return []
  const sources = new Map(data.sources.map(s => [s.chunk_id, s.knowledge_id]))
  return data.findings.map(finding => {
    const quotes = new Map<string, string[]>()
    for (const observation of finding.observations) {
      for (const citation of observation.citations) {
        const id = sources.get(citation.chunk_id)
        if (!id) continue
        const lines = quotes.get(id) ?? []
        lines.push(citation.quote)
        quotes.set(id, lines)
      }
    }
    return { field: finding.field, status: finding.status, quotes }
  })
})

let generation = 0
function clearReport() {
  generation++
  busy.value = false
  errorKey.value = undefined
  checked.value = false
  report.value = undefined
}
function close() {
  visible.value = false
  input.value = ''
  clearReport()
}
watch(input, clearReport, { flush: 'sync' })
watch(() => JSON.stringify([props.kbId, ids.value]), close, { flush: 'sync' })
onBeforeUnmount(clearReport)

async function compare() {
  if (busy.value || props.disabled || !fields.value.length || invalid.value || ids.value.length > 8) return
  const snapshot = report.value?.snapshot
  clearReport()
  const attempt = generation
  busy.value = true
  try {
    const data = await compareDocumentFields(props.kbId, ids.value, fields.value, snapshot)
    if (attempt !== generation) return
    report.value = data
    checked.value = !!snapshot
  } catch (err) {
    if (attempt !== generation) return
    const code = (err as { $httpStatus?: number })?.$httpStatus
    if (code === 409 && snapshot) errorKey.value = 'changed'
    else if (code === 400 || code === 409) errorKey.value = 'tooLarge'
    else if (code === 403 || code === 404) errorKey.value = 'unavailable'
    else errorKey.value = 'failed'
  } finally {
    if (attempt === generation) busy.value = false
  }
}

function openDocument(id: string) {
  close()
  emit('open', id)
}
</script>

<template>
  <t-tooltip :disabled="documents.length <= 8" :content="t('knowledgeBase.evidence.limit')">
    <span>
      <t-button theme="default" variant="outline" size="small" :disabled="disabled || documents.length > 8"
        @click="visible = true">
        <template #icon><t-icon name="file-search" size="14px" /></template>
        {{ t('knowledgeBase.evidence.action') }}
      </t-button>
    </span>
  </t-tooltip>

  <t-dialog :visible="visible" :footer="false" :header="t('knowledgeBase.evidence.action')"
    placement="center" width="min(720px, 94vw)" destroy-on-close @close="close">
    <div class="comparison">
      <div class="sources">
        <span v-for="(doc, i) in documents" :key="doc.id" :title="doc.name">{{ i + 1 }} · {{ doc.name }}</span>
      </div>
      <label>
        {{ t('knowledgeBase.evidence.labels') }}
        <textarea v-model="input" rows="3" :placeholder="t('knowledgeBase.evidence.example')" spellcheck="false" />
      </label>
      <div class="actions">
        <span class="hint">{{ t('knowledgeBase.evidence.hint') }}</span>
        <t-button theme="primary" :loading="busy" :disabled="disabled || invalid || !fields.length"
          @click="compare">
          {{ report ? t('knowledgeBase.evidence.recheck') : t('knowledgeBase.evidence.action') }}
        </t-button>
      </div>
      <p v-if="invalid || errorKey" class="error" role="alert">
        {{ invalid ? t('knowledgeBase.evidence.invalid') : errorKey && errors[errorKey] }}
      </p>
      <div v-if="report" class="coverage" role="status">
        <strong v-if="checked">{{ t('knowledgeBase.evidence.unchanged') }}</strong>
        {{ t('knowledgeBase.evidence.coverage', { count: report.sources.length }) }}
      </div>
      <section v-for="result in results" :key="result.field">
        <header>
          <strong>{{ result.field }}</strong>
          <span :class="result.status">{{ statusLabels[result.status] }}</span>
        </header>
        <div v-for="(doc, i) in documents" :key="doc.id" class="source-row">
          <button type="button" :title="doc.name" @click="openDocument(doc.id)">
            {{ i + 1 }} · {{ doc.name }} <t-icon name="chevron-right" aria-hidden="true" />
          </button>
          <div v-if="result.quotes.has(doc.id)">
            <blockquote v-for="(quote, j) in result.quotes.get(doc.id)" :key="j">{{ quote }}</blockquote>
          </div>
          <span v-else class="hint">{{ t('knowledgeBase.evidence.missing') }}</span>
        </div>
      </section>
    </div>
  </t-dialog>
</template>

<style scoped lang="less">
.comparison {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  max-height: min(70vh, calc(100dvh - 136px));
  overflow: auto;
  padding: 2px;
  color: var(--td-text-color-primary);
  overflow-wrap: anywhere;
}
.sources, .actions, header {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.sources span, header span {
  background: var(--td-bg-color-secondarycontainer);
  border-radius: var(--app-radius-sm);
  padding: 2px 8px;
  font-size: var(--app-text-sm);
  max-width: 100%;
}
.sources span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
textarea {
  display: block;
  margin-top: 6px;
  box-sizing: border-box;
  width: 100%;
  padding: 8px 12px;
  resize: vertical;
  font: inherit;
  color: inherit;
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-border);
  border-radius: var(--app-radius-sm);
  &:focus { outline: 2px solid var(--td-brand-color); }
}
.actions .hint { flex: 1 1 280px; }
.hint, .coverage { color: var(--td-text-color-secondary); font-size: var(--app-text-sm); }
.coverage strong { color: var(--td-success-color-8); }
.error { margin: 0; color: var(--td-error-color); }
section {
  border: 1px solid var(--td-component-stroke);
  border-radius: var(--app-radius-md);
  overflow: hidden;
}
header {
  justify-content: space-between;
  background: var(--td-bg-color-container-hover);
  padding: 10px 14px;
  .potential_conflict { background: var(--td-warning-color-1); color: var(--td-warning-color-8); }
  .observed { background: var(--td-brand-color-light); color: var(--td-brand-color-8); }
}
.source-row {
  display: grid;
  grid-template-columns: minmax(0, 32%) minmax(0, 1fr);
  align-items: start;
  gap: 12px;
  padding: 10px 14px;
  border-top: 1px solid var(--td-component-stroke);
  button {
    color: var(--td-brand-color-8);
    text-align: start;
    background: none;
    border: none;
    padding: 0;
    font: inherit;
    cursor: pointer;
    overflow-wrap: anywhere;
    &:hover { text-decoration: underline; }
  }
  blockquote { margin: 0; white-space: pre-wrap; }
  blockquote + blockquote { margin-top: 6px; }
}
@media (max-width: 560px) {
  .source-row { grid-template-columns: minmax(0, 1fr); gap: 4px; }
}
</style>
