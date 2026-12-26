import { post } from '@/utils/request'

export interface EvidenceReport {
  knowledge_base_id: string
  snapshot: string
  trust: 'extracted_unverified'
  sources: { chunk_id: string; knowledge_id: string }[]
  findings: {
    field: string
    status: 'missing' | 'observed' | 'potential_conflict'
    observations: {
      value: string
      citations: { chunk_id: string; quote: string }[]
    }[]
  }[]
}

export async function compareDocumentFields(kb: string, ids: string[], fields: string[], snapshot?: string) {
  const response = await post<{ data: EvidenceReport }>(
    `/api/v1/knowledge-bases/${encodeURIComponent(kb)}/evidence/compare`,
    { knowledge_ids: ids, fields, expected_snapshot: snapshot },
  )
  return response.data
}
