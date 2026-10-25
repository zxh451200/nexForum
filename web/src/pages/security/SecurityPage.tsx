import { useState } from 'react'
import { KeyRound, MailCheck, ShieldCheck, ShieldOff } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/framework/ui/card'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import { Skeleton } from '@/framework/ui/skeleton'
import {
  errorMessage,
  useDisable2FA,
  useEnable2FA,
  useResendEmail,
  useSecurityStatus,
  useSetup2FA,
} from './api'

export default function SecurityPage() {
  const { t } = useTranslation()
  const status = useSecurityStatus()
  const setup = useSetup2FA()
  const enable = useEnable2FA()
  const disable = useDisable2FA()
  const resend = useResendEmail()
  const [code, setCode] = useState('')

  const onSetup = async () => {
    try {
      await setup.mutateAsync()
    } catch (e) {
      toast.error(errorMessage(e, t('security.setupFailed')))
    }
  }
  const onEnable = async () => {
    try {
      await enable.mutateAsync(code)
      toast.success(t('security.enabled'))
      setCode('')
      void status.refetch()
    } catch (e) {
      toast.error(errorMessage(e, t('security.codeInvalid')))
    }
  }
  const onDisable = async () => {
    try {
      await disable.mutateAsync(code)
      toast.success(t('security.disabled'))
      setCode('')
      void status.refetch()
    } catch (e) {
      toast.error(errorMessage(e, t('security.codeInvalid')))
    }
  }
  const onResend = async () => {
    try {
      await resend.mutateAsync()
      toast.success(t('security.emailSent'))
    } catch (e) {
      toast.error(errorMessage(e, t('security.emailFailed')))
    }
  }

  return (
    <PageContainer>
      <PageHeader title={t('security.title')} description={t('security.description')} />
      {status.isLoading ? (
        <div className="mt-4 space-y-2" role="status" aria-busy="true">
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-24 w-full" />
        </div>
      ) : status.isError ? (
        <EmptyState title={t('security.loadFailed')} />
      ) : (
        <div className="mt-4 grid max-w-3xl gap-4">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <KeyRound className="size-4" aria-hidden="true" />
                {t('security.totpTitle')}
                {status.data?.totpEnabled ? (
                  <Badge variant="success">{t('security.on')}</Badge>
                ) : (
                  <Badge variant="secondary">{t('security.off')}</Badge>
                )}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <p className="text-sm text-muted-foreground">{t('security.totpHint')}</p>
              {!status.data?.totpEnabled && !setup.data ? (
                <Button type="button" className="min-h-11" onClick={() => void onSetup()} disabled={setup.isPending}>
                  <ShieldCheck aria-hidden="true" />
                  {t('security.setup')}
                </Button>
              ) : null}
              {setup.data ? (
                <div className="space-y-2 rounded-md border border-border bg-muted/40 p-3 text-sm">
                  <p>{t('security.secretHint')}</p>
                  <code className="block break-all rounded bg-background p-2 font-mono text-xs">{setup.data.secret}</code>
                  <code className="block break-all text-xs text-muted-foreground">{setup.data.otpauthUrl}</code>
                  <Label htmlFor="totp-code">{t('security.code')}</Label>
                  <Input id="totp-code" value={code} onChange={(e) => setCode(e.target.value)} inputMode="numeric" autoComplete="one-time-code" />
                  <Button type="button" className="min-h-11" onClick={() => void onEnable()} disabled={enable.isPending || code.trim().length === 0}>
                    {t('security.enable')}
                  </Button>
                </div>
              ) : null}
              {status.data?.totpEnabled ? (
                <div className="space-y-2">
                  <Label htmlFor="totp-disable">{t('security.code')}</Label>
                  <Input id="totp-disable" value={code} onChange={(e) => setCode(e.target.value)} inputMode="numeric" autoComplete="one-time-code" />
                  <Button type="button" variant="destructive" className="min-h-11" onClick={() => void onDisable()} disabled={disable.isPending || code.trim().length === 0}>
                    <ShieldOff aria-hidden="true" />
                    {t('security.disable')}
                  </Button>
                </div>
              ) : null}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <MailCheck className="size-4" aria-hidden="true" />
                {t('security.emailTitle')}
                {status.data?.emailVerified ? (
                  <Badge variant="success">{t('security.verified')}</Badge>
                ) : (
                  <Badge variant="warning">{t('security.unverified')}</Badge>
                )}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <p className="text-sm text-muted-foreground">{t('security.emailHint')}</p>
              <Button type="button" variant="outline" className="min-h-11" onClick={() => void onResend()} disabled={resend.isPending}>
                {t('security.resend')}
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </PageContainer>
  )
}
