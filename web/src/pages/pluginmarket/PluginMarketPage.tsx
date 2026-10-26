import { useMemo, useState } from 'react'
import { Copy, Download, Loader2, RefreshCw, Search, ShieldAlert, Store } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useAuth } from '@/framework/auth/useAuth'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { Alert, AlertDescription } from '@/framework/ui/alert'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/framework/ui/card'
import { Input } from '@/framework/ui/input'
import { Skeleton } from '@/framework/ui/skeleton'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/framework/ui/select'
import { errorMessage, useDownloadPackage, useMarketCatalog, type DownloadResult, type MarketPlugin } from './api'

function formatSize(bytes: number, lang: string): string {
  if (!bytes) return '—'
  if (bytes < 1024) return `${bytes} B`
  const units = ['KB', 'MB', 'GB']
  let value = bytes
  let unit = 'B'
  for (const next of units) {
    value /= 1024
    unit = next
    if (value < 1024) break
  }
  return `${value.toLocaleString(lang, { maximumFractionDigits: 1 })} ${unit}`
}

export default function PluginMarketPage() {
  const { t, i18n } = useTranslation()
  const isSuper = useAuth((s) => s.perms.includes('*'))
  const { data, isLoading, isError, isFetching, refetch } = useMarketCatalog(isSuper)
  const download = useDownloadPackage()
  const [keyword, setKeyword] = useState('')
  const [versions, setVersions] = useState<Record<string, string>>({})
  const [result, setResult] = useState<DownloadResult | null>(null)

  const plugins = useMemo(() => {
    const q = keyword.trim().toLowerCase()
    const list = data?.plugins ?? []
    if (!q) return list
    return list.filter((p) => `${p.name} ${p.id} ${p.summary ?? ''}`.toLowerCase().includes(q))
  }, [data?.plugins, keyword])

  if (!isSuper) {
    return (
      <PageContainer>
        <PageHeader title={t('pluginMarket.title')} description={t('pluginMarket.description')} />
        <EmptyState
          icon={<ShieldAlert className="size-6" aria-hidden="true" />}
          title={t('pluginMarket.forbidden')}
          description={t('pluginMarket.forbiddenDesc')}
        />
      </PageContainer>
    )
  }

  const onDownload = async (plugin: MarketPlugin) => {
    const version = versions[plugin.id] ?? plugin.latestVersion
    try {
      const res = await download.mutateAsync({ id: plugin.id, version })
      setResult(res)
      toast.success(t('pluginMarket.downloadSuccess'))
    } catch (e) {
      toast.error(errorMessage(e, t('pluginMarket.downloadFailed')))
    }
  }

  const onCopy = async () => {
    if (!result) return
    try {
      await navigator.clipboard.writeText(result.installCommand)
      toast.success(t('pluginMarket.copied'))
    } catch (e) {
      toast.error(errorMessage(e, t('pluginMarket.downloadFailed')))
    }
  }

  return (
    <PageContainer>
      <PageHeader
        title={t('pluginMarket.title')}
        description={t('pluginMarket.description')}
        actions={
          <Button type="button" variant="outline" className="min-h-11" onClick={() => void refetch()} disabled={isFetching}>
            <RefreshCw className={isFetching ? 'animate-spin motion-reduce:animate-none' : undefined} aria-hidden="true" />
            {t('pluginMarket.refresh')}
          </Button>
        }
      />

      <Alert variant="warning" className="mt-4">
        <ShieldAlert aria-hidden="true" />
        <AlertDescription>{t('pluginMarket.riskHint')}</AlertDescription>
      </Alert>

      {data?.configured ? (
        <p className="mt-3 text-xs text-muted-foreground">
          {t('pluginMarket.configuredSource', { host: data.sourceHost ?? '—' })}
        </p>
      ) : null}

      {isLoading ? (
        <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3" role="status" aria-busy="true">
          <Skeleton className="h-52 w-full" />
          <Skeleton className="h-52 w-full" />
          <Skeleton className="h-52 w-full" />
        </div>
      ) : isError ? (
        <div className="mt-4">
          <EmptyState
            icon={<Store className="size-6" aria-hidden="true" />}
            title={t('pluginMarket.loadFailed')}
            description={t('pluginMarket.loadFailedDesc')}
            action={
              <Button type="button" variant="outline" className="min-h-11" onClick={() => void refetch()}>
                {t('common.refresh')}
              </Button>
            }
          />
        </div>
      ) : !data?.configured ? (
        <div className="mt-4">
          <EmptyState
            icon={<Store className="size-6" aria-hidden="true" />}
            title={t('pluginMarket.notConfigured')}
            description={t('pluginMarket.notConfiguredDesc')}
          />
          <pre className="mx-auto mt-4 w-fit max-w-full overflow-x-auto rounded-md border border-border bg-muted/40 p-3 text-xs">
            NEXFORUM_PLUGIN_MARKET_URL=https://market.example.com/catalog.json
          </pre>
        </div>
      ) : (
        <>
          <div className="relative mt-4 max-w-md">
            <Search className="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
            <Input
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder={t('pluginMarket.search')}
              aria-label={t('pluginMarket.search')}
              className="h-11 ps-9 md:h-9"
            />
          </div>

          {plugins.length === 0 ? (
            <div className="mt-4">
              <EmptyState icon={<Store className="size-6" aria-hidden="true" />} title={t('pluginMarket.empty')} />
            </div>
          ) : (
            <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-3">
              {plugins.map((p) => {
                const version = versions[p.id] ?? p.latestVersion
                const entry = p.versions.find((v) => v.version === version) ?? p.versions[0]
                return (
                  <Card key={p.id} className="flex h-full flex-col">
                    <CardHeader className="gap-2">
                      <CardTitle className="flex flex-wrap items-center gap-2 text-base">
                        {p.name}
                        {p.installed ? (
                          <Badge variant={p.upgradeAvailable ? 'warning' : 'success'}>
                            {p.upgradeAvailable
                              ? t('pluginMarket.upgradeAvailable', { version: p.latestVersion })
                              : t('pluginMarket.installed')}
                          </Badge>
                        ) : (
                          <Badge variant="secondary">{t('pluginMarket.notInstalled')}</Badge>
                        )}
                      </CardTitle>
                      <p className="font-mono text-xs text-muted-foreground">{p.id}</p>
                    </CardHeader>
                    <CardContent className="flex flex-1 flex-col gap-3">
                      <p className="text-sm text-muted-foreground" dir="auto">
                        {p.summary || p.description || ''}
                      </p>
                      <div className="mt-auto space-y-2 text-xs text-muted-foreground">
                        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                          <span>{t('pluginMarket.license')}: {p.license || '—'}</span>
                          {p.author ? <span>{t('pluginMarket.author')}: {p.author}</span> : null}
                          {p.installed && p.installedVersion ? (
                            <span>{t('pluginMarket.currentVersion')}: {p.installedVersion}</span>
                          ) : null}
                        </div>
                        {entry ? (
                          <>
                            <div className="flex flex-wrap items-center gap-2">
                              <span>{t('pluginMarket.version')}</span>
                              {p.versions.length > 1 ? (
                                <Select
                                  value={version}
                                  onValueChange={(v) => setVersions((prev) => ({ ...prev, [p.id]: v }))}
                                >
                                  <SelectTrigger className="h-11 w-32 md:h-9" aria-label={t('pluginMarket.version')}>
                                    <SelectValue />
                                  </SelectTrigger>
                                  <SelectContent>
                                    {p.versions.map((v) => (
                                      <SelectItem key={v.version} value={v.version}>
                                        {v.version}
                                      </SelectItem>
                                    ))}
                                  </SelectContent>
                                </Select>
                              ) : (
                                <span className="font-mono">{version}</span>
                              )}
                              <span>{formatSize(entry.size, i18n.language)}</span>
                            </div>
                            <p className="break-all font-mono text-[11px]">
                              {t('pluginMarket.checksum')}: {entry.sha256.slice(0, 16)}…
                            </p>
                          </>
                        ) : null}
                      </div>
                      <Button
                        type="button"
                        className="min-h-11"
                        onClick={() => void onDownload(p)}
                        disabled={download.isPending}
                      >
                        {download.isPending && download.variables?.id === p.id ? (
                          <Loader2 className="size-4 animate-spin motion-reduce:animate-none" aria-hidden="true" />
                        ) : (
                          <Download aria-hidden="true" />
                        )}
                        {t('pluginMarket.download')}
                      </Button>
                    </CardContent>
                  </Card>
                )
              })}
            </div>
          )}
        </>
      )}

      <ResponsiveDialog
        open={!!result}
        onOpenChange={(open) => !open && setResult(null)}
        title={t('pluginMarket.installTitle')}
        description={t('pluginMarket.installHint')}
        size="lg"
        footer={
          <>
            <Button type="button" variant="outline" className="min-h-11" onClick={() => setResult(null)}>
              {t('common.close')}
            </Button>
            <Button type="button" className="min-h-11" onClick={() => void onCopy()}>
              <Copy aria-hidden="true" />
              {t('pluginMarket.copyCommand')}
            </Button>
          </>
        }
      >
        {result ? (
          <div className="space-y-2 text-sm">
            <p className="font-mono text-xs break-all rounded-md bg-muted/40 p-2">{result.installCommand}</p>
            <p className="text-xs text-muted-foreground break-all">
              {t('pluginMarket.savedTo', { path: result.path })}
            </p>
            <p className="text-xs text-muted-foreground break-all">
              sha256: {result.sha256}
            </p>
            {result.needRebuild ? (
              <Alert variant="warning">
                <AlertDescription>{t('pluginMarket.needRebuild')}</AlertDescription>
              </Alert>
            ) : null}
          </div>
        ) : null}
      </ResponsiveDialog>
    </PageContainer>
  )
}
