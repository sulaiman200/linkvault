import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api/v1',
})

// Attach JWT token to every request automatically
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export interface Link {
  id: string
  short_code: string
  original_url: string
  title: string
  click_count: number
  created_at: string
}

export const linksApi = {
  shorten: (payload: { original_url: string; title?: string }) =>
    api.post<Link>('/links', payload).then((r) => r.data),

  list: () =>
    api.get<Link[]>('/links').then((r) => r.data),

  delete: (id: string) =>
    api.delete(`/links/${id}`),

  stats: (id: string) =>
    api.get(`/links/${id}/stats`).then((r) => r.data),
}