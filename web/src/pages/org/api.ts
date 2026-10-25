import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface Org {
  id: string
  name: string
  slug: string
  description: string
  ownerId: string
  myRole: 'owner' | 'admin' | 'member' | ''
  memberCount: number
  createdAt: string
}

export interface OrgMember {
  userId: string
  role: 'owner' | 'admin' | 'member'
  joinedAt: string
}

const KEY = ['org'] as const

export function useOrgs() {
  return useQuery({ queryKey: [...KEY, 'mine'], queryFn: () => api.get<Org[]>('/orgs') })
}

export function useCreateOrg() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: { name: string; slug?: string; description?: string }) =>
      api.post<Org>('/orgs', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteOrg() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.del<void>(`/orgs/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useMembers(orgId?: string) {
  return useQuery({
    queryKey: [...KEY, 'members', orgId],
    queryFn: () => api.get<OrgMember[]>(`/orgs/${orgId}/members`),
    enabled: !!orgId,
  })
}

export function useAddMember() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, userId, role }: { id: string; userId: string; role: string }) =>
      api.post<void>(`/orgs/${id}/members`, { userId, role }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useRemoveMember() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, userId }: { id: string; userId: string }) =>
      api.del<void>(`/orgs/${id}/members/${userId}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
