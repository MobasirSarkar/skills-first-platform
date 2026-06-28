"use client";

export interface UserSession {
  id: string;
  email: string;
  role: number; // UserRole enum
  fullName?: string;
}

export function setSession(token: string, role: number, user: UserSession) {
  if (typeof window === "undefined") return;
  localStorage.setItem("token", token);
  localStorage.setItem("role", role.toString());
  localStorage.setItem("user", JSON.stringify(user));
  // Set cookie for potential middleware/SSR reads
  document.cookie = `token=${token}; path=/; max-age=86400; SameSite=Lax`;
  document.cookie = `role=${role}; path=/; max-age=86400; SameSite=Lax`;
}

export function clearSession() {
  if (typeof window === "undefined") return;
  localStorage.removeItem("token");
  localStorage.removeItem("role");
  localStorage.removeItem("user");
  document.cookie = "token=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT";
  document.cookie = "role=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT";
}

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("token");
}

export function getRole(): number | null {
  if (typeof window === "undefined") return null;
  const role = localStorage.getItem("role");
  return role ? Number.parseInt(role, 10) : null;
}

export function getUser(): UserSession | null {
  if (typeof window === "undefined") return null;
  const user = localStorage.getItem("user");
  return user ? JSON.parse(user) : null;
}

export function isAuthenticated(): boolean {
  return !!getToken();
}
