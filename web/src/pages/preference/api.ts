import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface Preference {
  locale: string
  timezone: string
  contentLangPref: { lang: string; weight: number }[]
  translationEnable: boolean
  notifyReplyInApp: boolean
  notifyReplyEmail: boolean
  notifyMentionInApp: boolean
  notifyMentionEmail: boolean
  notifyDmInApp: boolean
  notifySubscriptionInApp: boolean
  notifySubscriptionEmail: boolean
  notifyDigestEmail: boolean
}

const KEY = ['preference'] as const

export function usePreference() {
  return useQuery({ queryKey: KEY, queryFn: () => api.get<Preference>('/preference') })
}

export function useSavePreference() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (data: Preference) => api.put<Preference>('/preference', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
