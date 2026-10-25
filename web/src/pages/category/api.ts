import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Category {
  id: string
  name: string
  description: string
  sort: number
  parentId: string
  icon: string
  color: string
  isPublic: boolean
  createdAt: string
  updatedAt: string
}

export interface CategoryForm {
  name: string
  description: string
  parentId: string
  icon: string
  color: string
  isPublic: boolean
}

/** 分类-角色权限矩阵的一行（GET/PUT /categories/:id/permissions）。 */
export interface CategoryPermission {
  roleId: string
  canRead: boolean
  canPost: boolean
  canReply: boolean
  canModerate: boolean
}

/** 权限矩阵展示所需的角色字段（框架 GET /roles 已确认含 id/name/code）。 */
export interface CategoryRole {
  id: string
  name: string
  code: string
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type CategoryQuery = PageQuery

const KEY = ['category'] as const

export function useCategoryList(query: CategoryQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Category>>('/categories', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveCategory() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: CategoryForm }) =>
      id ? api.put<Category>(`/categories/${id}`, data) : api.post<Category>('/categories', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteCategorys() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/categories/${ids[0]}`) : api.del('/categories', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

/** 拖动排序：提交同一列表的完整 id 顺序；失败（含 409 列表已变化）后重新拉取即回滚。 */
export function useSortCategorys() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) => api.put<null>('/categories/sort', { ids }),
    onSettled: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

/** 当前分类的角色权限；打开权限弹窗时才请求。 */
export function useCategoryPermissions(categoryId: string | undefined, enabled = true) {
  return useQuery({
    queryKey: [...KEY, 'permissions', categoryId ?? ''],
    queryFn: () => api.get<CategoryPermission[]>(`/categories/${categoryId}/permissions`, undefined, { silent: true }),
    enabled: enabled && !!categoryId,
  })
}

/** 可分配权限的角色列表；框架 /roles 返回 Page，取前 100 个。 */
export function useCategoryRoles(enabled = true) {
  return useQuery({
    queryKey: [...KEY, 'permission-roles'],
    queryFn: () => api.get<Page<CategoryRole>>('/roles', { page: 1, pageSize: 100 }, { silent: true }),
    enabled,
    staleTime: 60 * 1000,
  })
}

export function useSaveCategoryPermissions() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, items }: { id: string; items: CategoryPermission[] }) =>
      api.put<null>(`/categories/${id}/permissions`, { items }, { silent: true }),
    onSuccess: (_data, vars) => qc.invalidateQueries({ queryKey: [...KEY, 'permissions', vars.id] }),
  })
}
