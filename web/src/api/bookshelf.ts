import { request } from './http'

export const readingStatuses = {
  unread: '未读',
  reading: '在读',
  finished: '已读',
  paused: '暂停',
  abandoned: '已弃读',
}

export type ReadingStatus = keyof typeof readingStatuses

export interface ShelfBook {
  id: number
  title: string
  authors: string
  publisher: string
  description: string
  reading_status: ReadingStatus
  format: 'epub' | 'pdf'
  original_name: string
  size: number
  cover_mime?: string
  version: number
}

export type ShelfEdit = Pick<ShelfBook, 'title' | 'authors' | 'reading_status' | 'version'>

const root = '/api/v1/library/bookshelf'
export const shelfFileURL = (id: number) => `${root}/${id}/file`
export const shelfCoverURL = (id: number) => `${root}/${id}/cover`

export async function listShelf(query: URLSearchParams, signal: AbortSignal) {
  return (await request<{ data: { items: ShelfBook[]; total: number; page_size: number } }>(`${root}?${query}`, { signal })).data
}

export async function uploadShelfBook(file: File) {
  const body = new FormData()
  body.append('file', file)
  return request<{ data: ShelfBook }>(root, { method: 'POST', body })
}

export function editShelfBook(id: number, input: ShelfEdit) {
  return request(`${root}/${id}`, { method: 'PATCH', body: JSON.stringify(input) })
}

export function changeShelfBook(book: ShelfBook, action: 'trash' | 'restore' | 'purge') {
  return request(`${root}/${book.id}/${action}`, {
    method: 'POST',
    body: JSON.stringify({ version: book.version, confirm: action === 'purge' }),
  })
}
