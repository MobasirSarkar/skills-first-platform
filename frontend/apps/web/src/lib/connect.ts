import { Code, ConnectError, createClient } from "@connectrpc/connect";
import type { Transport } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import {
  AssessmentService,
  CandidateService,
  IdentityService,
  NotificationService,
  RecruiterService,
  ScoringService,
} from "@skills-first/api";

const e = (key: string, fallback: string) => process.env[key] ?? fallback;

export const IDENTITY_BASE = e("NEXT_PUBLIC_IDENTITY_URL", "http://localhost:8001");

// Bare transport for silent refresh — sends httpOnly cookie, no auth interceptor.
const _bareTransport = createConnectTransport({
  baseUrl: IDENTITY_BASE,
  fetch: (input, init) => fetch(input, { ...init, credentials: "include" }),
});
const _refreshClient = createClient(IdentityService, _bareTransport);

let _refreshing: Promise<string | null> | null = null;

async function refreshAccessToken(): Promise<string | null> {
  if (_refreshing) return _refreshing;
  _refreshing = (async () => {
    try {
      // Cookie is sent automatically; no token needed in the request body.
      const resp = await _refreshClient.refreshToken({});
      const at = resp.tokens?.accessToken;
      if (at) {
        const { useAuthStore } = await import("@/store/auth");
        const prev = useAuthStore.getState().user;
        if (prev) useAuthStore.getState().setAuth(at, prev);
        return at;
      }
      return null;
    } catch {
      if (typeof window !== "undefined") {
        const { useAuthStore } = await import("@/store/auth");
        useAuthStore.getState().clearAuth();
        const onAuthPage =
          window.location.pathname === "/login" || window.location.pathname === "/register";
        if (!onAuthPage) window.location.replace("/login");
      }
      return null;
    } finally {
      _refreshing = null;
    }
  })();
  return _refreshing;
}

function makeTransport(baseUrl: string): Transport {
  return createConnectTransport({
    baseUrl,
    fetch: (input, init) => fetch(input, { ...init, credentials: "include" }),
    interceptors: [
      (next) => async (req) => {
        if (typeof window !== "undefined") {
          const { useAuthStore } = await import("@/store/auth");
          const token = useAuthStore.getState().accessToken;
          if (token) req.header.set("Authorization", `Bearer ${token}`);
        }
        try {
          return await next(req);
        } catch (err) {
          if (
            err instanceof ConnectError &&
            err.code === Code.Unauthenticated &&
            typeof window !== "undefined"
          ) {
            const newToken = await refreshAccessToken();
            if (newToken) {
              req.header.set("Authorization", `Bearer ${newToken}`);
              return await next(req);
            }
          }
          throw err;
        }
      },
    ],
  });
}

export const transport = makeTransport(IDENTITY_BASE);

export const identityClient = createClient(IdentityService, makeTransport(IDENTITY_BASE));
export const candidateClient = createClient(
  CandidateService,
  makeTransport(e("NEXT_PUBLIC_CANDIDATE_URL", "http://localhost:8002")),
);
export const assessmentClient = createClient(
  AssessmentService,
  makeTransport(e("NEXT_PUBLIC_ASSESSMENT_URL", "http://localhost:8003")),
);
export const scoringClient = createClient(
  ScoringService,
  makeTransport(e("NEXT_PUBLIC_SCORING_URL", "http://localhost:8004")),
);
export const recruiterClient = createClient(
  RecruiterService,
  makeTransport(e("NEXT_PUBLIC_RECRUITER_URL", "http://localhost:8005")),
);
export const notificationClient = createClient(
  NotificationService,
  makeTransport(e("NEXT_PUBLIC_NOTIFICATION_URL", "http://localhost:8006")),
);
