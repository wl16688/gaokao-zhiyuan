export type ApiResponse<T> = {
  code: number
  message: string
  data: T
}

export type PageResponse<T> = {
  list: T[]
  page: number
  pageSize: number
  total: number
}

export function useApiBase() {
  const config = useRuntimeConfig()
  return config.public.apiBase as string
}

export async function apiGet<T>(path: string, query?: Record<string, any>) {
  const baseURL = useApiBase()
  const { data, error } = await useFetch<ApiResponse<T>>(path, {
    baseURL,
    query
  })
  if (error.value) {
    throw error.value
  }
  return data.value as ApiResponse<T>
}

