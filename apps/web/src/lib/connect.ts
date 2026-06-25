import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import {
  AssessmentService,
  CandidateService,
  IdentityService,
  NotificationService,
  RecruiterService,
  ScoringService,
} from "@skills-first/api";

export const transport = createConnectTransport({
  // biome-ignore lint/complexity/useLiteralKeys: process.env indexing required by typescript rules
  baseUrl: process.env["NEXT_PUBLIC_API_URL"] ?? "http://localhost:8080",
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

export const identityClient = createClient(IdentityService, transport);
export const candidateClient = createClient(CandidateService, transport);
export const assessmentClient = createClient(AssessmentService, transport);
export const scoringClient = createClient(ScoringService, transport);
export const recruiterClient = createClient(RecruiterService, transport);
export const notificationClient = createClient(NotificationService, transport);
