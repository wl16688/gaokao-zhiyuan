export function useAdminToken() {
  const key = 'admin_token'
  const token = ref<string>('')

  onMounted(() => {
    token.value = localStorage.getItem(key) || ''
  })

  watch(token, (v) => {
    if (process.client) {
      localStorage.setItem(key, v || '')
    }
  })

  return token
}

export async function adminFetch<T>(path: string, opts: any, token: string, apiBase: string) {
  return await $fetch<T>(path, {
    baseURL: apiBase,
    ...opts,
    headers: {
      ...(opts?.headers || {}),
      'X-Admin-Token': token
    }
  })
}

