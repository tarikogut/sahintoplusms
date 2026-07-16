import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { User } from '@/types'

interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  originalUser: User | null
  originalToken: string | null
  login: (user: User, token: string) => void
  logout: () => void
  updateUser: (user: User) => void
  actAs: (user: User, token: string) => void
  stopImpersonate: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      isAuthenticated: false,
      originalUser: null,
      originalToken: null,
      login: (user, token) => set({ user, token, isAuthenticated: true, originalUser: null, originalToken: null }),
      logout: () => set({ user: null, token: null, isAuthenticated: false, originalUser: null, originalToken: null }),
      updateUser: (user) => set({ user }),
      actAs: (user, token) => {
        const current = get()
        set({
          originalUser: current.originalUser ?? current.user,
          originalToken: current.originalToken ?? current.token,
          user,
          token,
          isAuthenticated: true,
        })
      },
      stopImpersonate: () => {
        const current = get()
        if (current.originalUser && current.originalToken) {
          set({
            user: current.originalUser,
            token: current.originalToken,
            originalUser: null,
            originalToken: null,
          })
        }
      },
    }),
    {
      name: 'toplusms-auth',
      partialize: (state) => ({
        user: state.user,
        token: state.token,
        isAuthenticated: state.isAuthenticated,
        originalUser: state.originalUser,
        originalToken: state.originalToken,
      }),
    },
  ),
)
