import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface WebhookEndpoint {
  id: string
  name: string
  url: string
  events: string[]
  enabled: boolean
  createdAt: string
}

export interface WebhookDelivery {
  id: string
  endpointId: string
  event: string
  status: string
  attempts: number
  lastError: string
  createdAt: string
}

const KEY = ['webhook'] as const

export function useEndpoints() {
  return useQuery({ queryKey: [...KEY, 'list'], queryFn: () => api.get<WebhookEndpoint[]>('/webhooks') })
}

export function useCreateEndpoint() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: { name: string; url: string; secret: string; events: string[] }) =>
      api.post<WebhookEndpoint>('/webhooks', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteEndpoint() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.del<void>(`/webhooks/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeliveries(endpointId?: string) {
  return useQuery({
    queryKey: [...KEY, 'deliveries', endpointId],
    queryFn: () => api.get<WebhookDelivery[]>(`/webhooks/${endpointId}/deliveries`),
    enabled: !!endpointId,
  })
}
