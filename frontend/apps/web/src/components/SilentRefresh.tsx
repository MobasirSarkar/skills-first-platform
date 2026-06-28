"use client";

import { IDENTITY_BASE } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { IdentityService } from "@skills-first/api";
import { useEffect } from "react";

// Bare transport — no auth interceptor, no retry logic.
// SilentRefresh must NOT go through the retry interceptor or it creates an
// infinite redirect loop when no cookie exists (UNAUTHENTICATED → retry refresh
// → UNAUTHENTICATED → redirect to /login → repeat).
const _silentClient = createClient(
  IdentityService,
  createConnectTransport({
    baseUrl: IDENTITY_BASE,
    fetch: (input, init) => fetch(input, { ...init, credentials: "include" }),
  }),
);

export function SilentRefresh() {
  const setAuth = useAuthStore((s) => s.setAuth);
  const setHydrated = useAuthStore((s) => s.setHydrated);

  useEffect(() => {
    const userId = localStorage.getItem("userId");
    const role = localStorage.getItem("role");

    _silentClient
      .refreshToken({})
      .then((resp) => {
        const token = resp.tokens?.accessToken;
        if (token && userId && role) {
          setAuth(token, { id: userId, role });
        }
      })
      .catch(() => {
        // No valid session — fine. AuthGuard redirects protected pages.
      })
      .finally(() => {
        setHydrated();
      });
  }, [setAuth, setHydrated]);

  return null;
}
