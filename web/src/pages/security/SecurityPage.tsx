import { useState } from 'react'
import { Copy, Download, KeyRound, LifeBuoy, MailCheck, ShieldCheck, ShieldOff } from 'lucide-react'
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
  useGenerateRecovery,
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
  const recovery = useGenerateRecovery()
  const resend = useResendEmail()
  const [code, setCode] = useState('')
  const [setupPassword, setSetupPassword] = useState('')
  const [disablePassword, setDisablePassword] = useState('')
  const [recoveryCode, setRecoveryCode] = useState('')
  const [codes, setCodes] = useState<string[] | null>(null)

  const onSetup = async () => {
    try {
      await setup.mutateAsync(setupPassword)
      setSetupPassword('')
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
      await disable.mutateAsync({ code, password: disablePassword })
      toast.success(t('security.disabled'))
      setCode('')
      setDisablePassword('')
      setCodes(null)
      void status.refetch()
    } catch (e) {
      toast.error(errorMessage(e, t('security.codeInvalid')))
    }
  }
  const onGenerateRecovery = async () => {
    try {
      const res = await recovery.mutateAsync(recoveryCode)
      setCodes(res.codes)
      setRecoveryCode('')
      toast.success(t('security.recoveryGenerated', { count: res.codes.length }))
      void status.refetch()
    } catch (e) {
      toast.error(errorMessage(e, t('security.recoveryFailed')))
    }
  }
  const onCopy = async () => {
    if (!codes) return
    try {
      await navigator.clipboard.writeText(codes.join('\n'))
      toast.success(t('security.recoveryCopied'))
    } catch (e) {
      toast.error(errorMessage(e, t('security.recoveryFailed')))
    }
  }
  const onDownload = () => {
    if (!codes) return
    const url = URL.createObjectURL(new Blob([codes.join('\n') + '\n'], { type: 'text/plain;charset=utf-8' }))
    const a = document.createElement('a')
    a.href = url
    a.download = 'nexforum-recovery-codes.txt'
    document.body.appendChild(a)
    a.click()
    a.remove()
    // 立即 revoke 会让部分浏览器取消下载，导致一次性恢复码丢失
    setTimeout(() => URL.revokeObjectURL(url), 10_000)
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
                <div className="space-y-2">
                  <Label htmlFor="totp-setup-password">{t('security.password')}</Label>
                  <Input
                    id="totp-setup-password"
                    type="password"
                    autoComplete="current-password"
                    value={setupPassword}
                    onChange={(e) => setSetupPassword(e.target.value)}
                    placeholder={t('security.passwordPlaceholder')}
                  />
                  <Button
                    type="button"
                    className="min-h-11"
                    onClick={() => void onSetup()}
                    disabled={setup.isPending || setupPassword.length === 0}
                  >
                    <ShieldCheck aria-hidden="true" />
                    {t('security.setup')}
                  </Button>
                </div>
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
                  <Label htmlFor="totp-disable-password">{t('security.password')}</Label>
                  <Input
                    id="totp-disable-password"
                    type="password"
                    autoComplete="current-password"
                    value={disablePassword}
                    onChange={(e) => setDisablePassword(e.target.value)}
                    placeholder={t('security.passwordPlaceholder')}
                  />
                  <Button
                    type="button"
                    variant="destructive"
                    className="min-h-11"
                    onClick={() => void onDisable()}
                    disabled={disable.isPending || code.trim().length === 0 || disablePassword.length === 0}
                  >
                    <ShieldOff aria-hidden="true" />
                    {t('security.disable')}
                  </Button>
                </div>
              ) : null}
            </CardContent>
          </Card>

          {status.data?.totpEnabled ? (
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2 text-base">
                  <LifeBuoy className="size-4" aria-hidden="true" />
                  {t('security.recoveryTitle')}
                  <Badge variant={status.data.recoveryRemaining > 0 ? 'success' : 'warning'}>
                    {status.data.recoveryRemaining > 0
                      ? t('security.recoveryRemaining', { count: status.data.recoveryRemaining })
                      : t('security.recoveryNone')}
                  </Badge>
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <p className="text-sm text-muted-foreground">{t('security.recoveryHint')}</p>
                {codes ? (
                  <div className="space-y-2 rounded-md border border-border bg-muted/40 p-3">
                    <p className="text-sm font-medium">{t('security.recoveryCodesTitle')}</p>
                    <p className="text-xs text-muted-foreground">{t('security.recoveryCodesOnce')}</p>
                    <ul className="grid grid-cols-2 gap-x-4 gap-y-1 font-mono text-sm">
                      {codes.map((c) => (
                        <li key={c}>{c}</li>
                      ))}
                    </ul>
                    <div className="flex flex-wrap gap-2">
                      <Button type="button" variant="outline" className="min-h-11" onClick={() => void onCopy()}>
                        <Copy aria-hidden="true" />
                        {t('security.recoveryCopy')}
                      </Button>
                      <Button type="button" variant="outline" className="min-h-11" onClick={onDownload}>
                        <Download aria-hidden="true" />
                        {t('security.recoveryDownload')}
                      </Button>
                    </div>
                  </div>
                ) : (
                  <div className="space-y-2">
                    <p className="text-xs text-muted-foreground">{t('security.recoveryGenerateHint')}</p>
                    <Label htmlFor="recovery-totp">{t('security.code')}</Label>
                    <Input
                      id="recovery-totp"
                      value={recoveryCode}
                      onChange={(e) => setRecoveryCode(e.target.value)}
                      inputMode="numeric"
                      autoComplete="one-time-code"
                    />
                    <Button
                      type="button"
                      className="min-h-11"
                      onClick={() => void onGenerateRecovery()}
                      disabled={recovery.isPending || recoveryCode.trim().length === 0}
                    >
                      {status.data.recoveryRemaining > 0 ? t('security.recoveryRegenerate') : t('security.recoveryGenerate')}
                    </Button>
                  </div>
                )}
              </CardContent>
            </Card>
          ) : null}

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
              {status.data?.emailVerified ? null : (
                <Button type="button" variant="outline" className="min-h-11" onClick={() => void onResend()} disabled={resend.isPending}>
                  {t('security.resend')}
                </Button>
              )}
            </CardContent>
          </Card>
        </div>
      )}
    </PageContainer>
  )
}
