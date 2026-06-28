import { createClient } from "@connectrpc/connect";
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

// biome-ignore lint/complexity/useLiteralKeys: process.env indexing required by typescript rules
const e = (key: string, fallback: string) => process.env[key] ?? fallback;

function makeTransport(baseUrl: string): Transport {
  return createConnectTransport({
    baseUrl,
    interceptors: [
      (next) => async (req) => {
        if (typeof window !== "undefined") {
          const token = localStorage.getItem("token");
          if (token) {
            req.header.set("Authorization", `Bearer ${token}`);
          }
        }
        return next(req);
      },
    ],
  });
}

export const transport = makeTransport(e("NEXT_PUBLIC_IDENTITY_URL", "http://localhost:8001"));

export const identityClient = createClient(
  IdentityService,
  makeTransport(e("NEXT_PUBLIC_IDENTITY_URL", "http://localhost:8001")),
);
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
