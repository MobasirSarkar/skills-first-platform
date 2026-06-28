import { create } from "zustand";

interface AuthUser {
  id: string;
  role: string;
}

interface AuthState {
  accessToken: string | null;
  user: AuthUser | null;
  isHydrated: boolean;
  setAuth: (token: string, user: AuthUser) => void;
  clearAuth: () => void;
  setHydrated: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  isHydrated: false,
  setAuth: (token, user) => {
    // Persist non-sensitive identity to survive hot-reload / component remount.
    // Access token stays in memory only.
    if (typeof window !== "undefined") {
      localStorage.setItem("userId", user.id);
      localStorage.setItem("role", user.role);
    }
    set({ accessToken: token, user });
  },
  clearAuth: () => {
    if (typeof window !== "undefined") {
      localStorage.removeItem("userId");
      localStorage.removeItem("role");
    }
    set({ accessToken: null, user: null });
  },
  setHydrated: () => set({ isHydrated: true }),
}));
