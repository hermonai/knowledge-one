import assert from 'node:assert/strict'
import test, { type TestContext } from 'node:test'
import { reactive } from 'vue'
import { fixture } from '../../../test-utils/vueFixture.ts'

const report = {
  snapshot: 'a'.repeat(64),
  sources: [{ chunk_id: 'z', knowledge_id: 'doc1' }, { chunk_id: 'b', knowledge_id: 'doc2' }, { chunk_id: 'c', knowledge_id: 'doc1' }],
  findings: [
    { field: 'Limit', status: 'potential_conflict', observations: [
      { value: '10', citations: [{ chunk_id: 'z', quote: 'Limit: 10' }] },
      { value: '20', citations: [{ chunk_id: 'c', quote: 'Limit: 20' }] },
    ] },
  ],
}

function mount(t: TestContext) {
  const documents = reactive([{ id: 'doc2', name: 'Two' }, { id: 'doc1', name: 'One' }])
  const requests: { args: unknown[]; resolve: (result: typeof report) => void; reject: (error: unknown) => void }[] = []
  const { vm } = fixture(t).component(new URL('./CompareFields.vue', import.meta.url), {
    'vue-i18n': { useI18n: () => ({ t: (key: string) => key }) },
    '@/api/knowledge-base/evidence': {
      compareDocumentFields: (...args: unknown[]) => new Promise((resolve, reject) => requests.push({ args, resolve, reject })),
    },
  }, { kbId: 'kb', documents })
  vm.visible = true
  vm.input = ' Limit \n\n'
  return { vm, requests, documents }
}

test('group exact quotes by document ID and remove stale evidence on replay', async t => {
  const { vm, requests } = mount(t)
  const initial = vm.compare()
  assert.deepEqual(JSON.parse(JSON.stringify(requests[0].args.slice(0, 3))), ['kb', ['doc2', 'doc1'], ['Limit']])
  requests[0].resolve(report)
  await initial
  assert.deepEqual([...vm.results[0].quotes.get('doc1')], ['Limit: 10', 'Limit: 20'])
  assert.equal(vm.results[0].quotes.has('doc2'), false)
  const replay = vm.compare()
  assert.equal(requests[1].args[3], report.snapshot)
  requests[1].reject({ $httpStatus: 409 })
  await replay
  assert.equal(vm.results.length, 0)
  assert.equal(vm.errorKey, 'changed')
  const retry = vm.compare()
  assert.equal(requests[2].args[3], undefined)
  requests[2].reject({ $httpStatus: 404 })
  await retry
  assert.equal(vm.errorKey, 'unavailable')
})

test('discard late responses after editing a field or changing the selection', async t => {
  const { vm, requests, documents } = mount(t)
  const first = vm.compare()
  vm.input = 'Owner'
  const second = vm.compare()
  requests[0].resolve(report)
  await first
  assert.equal(vm.results.length, 0)
  assert.equal(vm.busy, true)
  documents.pop()
  requests[1].resolve(report)
  await second
  assert.equal(vm.visible, false)
  assert.equal(vm.results.length, 0)
  assert.equal(vm.busy, false)
})

test('reject duplicates, separators, oversized UTF-8 labels and more than eight fields locally', async t => {
  const { vm, requests } = mount(t)
  for (const value of ['A\n A', 'Limit:', '温度：', '字'.repeat(86), 'A\nB\nC\nD\nE\nF\nG\nH\nI']) {
    vm.input = value
    assert.equal(vm.invalid, true)
    await vm.compare()
  }
  assert.equal(requests.length, 0)
})
