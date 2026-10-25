import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface SecurityStatus {
  totpEnabled: boolean
  emailVerified: boolean
  emailRequired: boolean
  recoveryRemaining: number
}

export interface SetupResult {
  secret: string
  otpauthUrl: string
}

export interface RecoveryCodes {
  codes: string[]
  remaining: number
}

const KEY = ['security'] as const

export function useSecurityStatus() {
  return useQuery({ queryKey: KEY, queryFn: () => api.get<SecurityStatus>('/security/status') })
}

export function useSetup2FA() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (password: string) => api.post<SetupResult>('/security/2fa/setup', { password }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useEnable2FA() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (code: string) => api.post('/security/2fa/enable', { code }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDisable2FA() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ code, password }: { code: string; password: string }) =>
      api.post('/security/2fa/disable', { code, password }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useGenerateRecovery() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (code: string) => api.post<RecoveryCodes>('/security/2fa/recovery', { code }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useResendEmail() {
  return useMutation({ mutationFn: () => api.post('/security/email/resend') })
}

export function errorMessage(e: unknown, fallback: string) {
  if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
    return (e as { message: string }).message
  }
  return fallback
}
