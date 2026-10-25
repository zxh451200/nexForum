import { useMutation, useQuery } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface MarketVersion {
  version: string
  sha256: string
  size: number
  requiresNexadmin?: string
  changelog?: string
}

export interface MarketPlugin {
  id: string
  name: string
  summary?: string
  description?: string
  author?: string
  license?: string
  kind?: string
  homepage?: string
  installed: boolean
  installedVersion?: string
  latestVersion: string
  upgradeAvailable: boolean
  versions: MarketVersion[]
}

export interface MarketCatalog {
  configured: boolean
  sourceHost?: string
  fetchedAt?: string
  plugins: MarketPlugin[]
}

export interface DownloadResult {
  id: string
  version: string
  path: string
  size: number
  sha256: string
  installCommand: string
  needRebuild: boolean
}

export function useMarketCatalog(enabled = true) {
  return useQuery({
    queryKey: ['pluginMarket', 'catalog'],
    queryFn: () => api.get<MarketCatalog>('/plugin-market/catalog', undefined, { silent: true }),
    enabled,
  })
}

export function useDownloadPackage() {
  return useMutation({
    mutationFn: ({ id, version }: { id: string; version?: string }) =>
      api.post<DownloadResult>('/plugin-market/download', { id, version }, { silent: true }),
  })
}

export function errorMessage(e: unknown, fallback: string) {
  if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
    return (e as { message: string }).message
  }
  return fallback
}
