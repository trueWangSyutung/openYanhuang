import { create } from 'zustand';
import { persist, createJSONStorage } from 'zustand/middleware';

export const useAuthStore = create(
  persist(
    (set) => ({
      token: null,
      user: null,
      forceChangePassword: false,
      setToken: (token) => set({ token }),
      setUser: (user) => set({ user }),
      setForceChangePassword: (force) => set({ forceChangePassword: force }),
      logout: () => set({ token: null, user: null, forceChangePassword: false }),
    }),
    {
      name: 'auth-storage',
      storage: createJSONStorage(() => sessionStorage),
    }
  )
);
