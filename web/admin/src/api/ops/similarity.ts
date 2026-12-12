import { http } from '@/lib/http'

export function fetchSimilarityNodes() {
  return http.get('/api/v1/ops/similarity/nodes') as Promise<any>
}

export function fetchSimilarityQueue() {
  return http.get('/api/v1/ops/similarity/queue') as Promise<any>
}

export function fetchSimilarityMetric() {
  return http.get('/api/v1/ops/similarity/metric') as Promise<any>
}
