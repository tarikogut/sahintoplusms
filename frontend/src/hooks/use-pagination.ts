import { useState, useCallback, useMemo } from 'react'

interface UsePaginationOptions {
  initialPage?: number
  initialLimit?: number
  totalItems?: number
}

interface UsePaginationReturn {
  page: number
  limit: number
  totalPages: number
  setPage: (page: number) => void
  setLimit: (limit: number) => void
  nextPage: () => void
  prevPage: () => void
  goToPage: (page: number) => void
  canNextPage: boolean
  canPrevPage: boolean
}

export function usePagination({
  initialPage = 1,
  initialLimit = 10,
  totalItems = 0,
}: UsePaginationOptions = {}): UsePaginationReturn {
  const [page, setPage] = useState(initialPage)
  const [limit, setLimit] = useState(initialLimit)

  const totalPages = useMemo(() => {
    if (totalItems <= 0) return 1
    return Math.ceil(totalItems / limit)
  }, [totalItems, limit])

  const canNextPage = page < totalPages
  const canPrevPage = page > 1

  const nextPage = useCallback(() => {
    setPage((p) => Math.min(p + 1, totalPages))
  }, [totalPages])

  const prevPage = useCallback(() => {
    setPage((p) => Math.max(p - 1, 1))
  }, [])

  const goToPage = useCallback(
    (p: number) => {
      const clamped = Math.max(1, Math.min(p, totalPages))
      setPage(clamped)
    },
    [totalPages]
  )

  return {
    page,
    limit,
    totalPages,
    setPage,
    setLimit,
    nextPage,
    prevPage,
    goToPage,
    canNextPage,
    canPrevPage,
  }
}
