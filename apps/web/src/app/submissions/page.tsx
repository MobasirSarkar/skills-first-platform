"use client";

import { Navigation } from "@/components/Navigation";
import { assessmentClient } from "@/lib/connect";
import { Badge, Button, Card, CardTitle } from "@skills-first/ui";
import { useQuery } from "@tanstack/react-query";
import { CheckCircle, Clock, RefreshCw } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

const statusLabels: Record<number | string, string> = {
  0: "Unspecified",
  1: "In Progress",
  2: "Submitted",
  3: "Evaluating",
  4: "Evaluated",
  5: "Failed",
  SUBMISSION_STATUS_UNSPECIFIED: "Unspecified",
  SUBMISSION_STATUS_IN_PROGRESS: "In Progress",
  SUBMISSION_STATUS_SUBMITTED: "Submitted",
  SUBMISSION_STATUS_EVALUATING: "Evaluating",
  SUBMISSION_STATUS_EVALUATED: "Evaluated",
  SUBMISSION_STATUS_FAILED: "Failed",
};

const statusColors: Record<number | string, string> = {
  1: "border-yellow-500/30 text-yellow-400 bg-yellow-500/5",
  2: "border-blue-500/30 text-blue-400 bg-blue-500/5",
  3: "border-indigo-500/30 text-indigo-400 bg-indigo-500/5 animate-pulse",
  4: "border-emerald-500/30 text-emerald-400 bg-emerald-500/5",
  5: "border-red-500/30 text-red-400 bg-red-500/5",
  SUBMISSION_STATUS_IN_PROGRESS: "border-yellow-500/30 text-yellow-400 bg-yellow-500/5",
  SUBMISSION_STATUS_SUBMITTED: "border-blue-500/30 text-blue-400 bg-blue-500/5",
  SUBMISSION_STATUS_EVALUATING:
    "border-indigo-500/30 text-indigo-400 bg-indigo-500/5 animate-pulse",
  SUBMISSION_STATUS_EVALUATED: "border-emerald-500/30 text-emerald-400 bg-emerald-500/5",
  SUBMISSION_STATUS_FAILED: "border-red-500/30 text-red-400 bg-red-500/5",
};

export default function SubmissionsPage() {
  const router = useRouter();
  const [candidateId, setCandidateId] = useState<string | null>(null);
  const [page, _setPage] = useState<number>(1);

  useEffect(() => {
    const token = localStorage.getItem("token");
    const userId = localStorage.getItem("userId");
    if (!token) {
      router.push("/login");
    } else {
      setCandidateId(userId);
    }
  }, [router]);

  // Query submissions list
  const {
    data: submissionsData,
    isLoading,
    refetch,
  } = useQuery({
    queryKey: ["mySubmissions", candidateId, page],
    queryFn: () =>
      assessmentClient.listMySubmissions({
        candidateId: candidateId || "",
        page: { page, pageSize: 10 },
      }),
    enabled: !!candidateId,
  });

  const submissions = submissionsData?.submissions || [];

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-5xl w-full mx-auto p-6 space-y-8 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold font-display tracking-tight text-white">
              My Submissions
            </h1>
            <p className="text-sm text-gray-400">
              Review and monitor your active and completed assessment attempts.
            </p>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={() => refetch()}
            className="border-white/10 text-gray-300 hover:bg-white/5 hover:text-white"
          >
            <RefreshCw size={16} className="mr-2" />
            Refresh Status
          </Button>
        </div>

        {isLoading ? (
          <div className="text-center py-12 text-gray-400">Loading submissions...</div>
        ) : (
          <div className="space-y-4">
            {submissions.length > 0 ? (
              submissions.map((s) => (
                <Card
                  key={s.id}
                  className="border-white/5 bg-black/40 backdrop-blur-xl p-5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4"
                >
                  <div className="space-y-2">
                    <div className="flex items-center gap-2">
                      <Badge
                        variant="outline"
                        className={`text-xs py-0.5 px-2 ${statusColors[s.status] || "border-white/10"}`}
                        data-testid="submission-status"
                      >
                        {statusLabels[s.status] || "Unknown"}
                      </Badge>
                      <span className="text-xs text-gray-400 font-mono">
                        Submission ID: {s.id.slice(0, 8)}
                      </span>
                    </div>
                    <CardTitle className="text-lg font-bold text-white font-display">
                      Assessment ID: {s.assessmentId.slice(0, 8)}...
                    </CardTitle>
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-gray-500 font-mono">
                      <div className="flex items-center gap-1">
                        <Clock size={12} />
                        <span>
                          Started:{" "}
                          {s.startedAt
                            ? new Date(Number(s.startedAt.seconds) * 1000).toLocaleString()
                            : ""}
                        </span>
                      </div>
                      {s.submittedAt && (
                        <div className="flex items-center gap-1">
                          <CheckCircle size={12} className="text-emerald-400" />
                          <span>
                            Submitted:{" "}
                            {new Date(Number(s.submittedAt.seconds) * 1000).toLocaleString()}
                          </span>
                        </div>
                      )}
                    </div>
                  </div>

                  <div className="flex items-center gap-3 self-end sm:self-center">
                    {/* If evaluates show result link or action */}
                    {s.status === 1 && (
                      <Button
                        size="sm"
                        className="bg-indigo-600 hover:bg-indigo-500 text-white font-semibold"
                        asChild
                      >
                        <a href={`/assessments/${s.assessmentId}/take?submissionId=${s.id}`}>
                          Resume Attempt
                        </a>
                      </Button>
                    )}
                  </div>
                </Card>
              ))
            ) : (
              <div className="p-12 text-center text-gray-400 border border-dashed border-white/10 rounded-lg">
                No submissions found. Take an assessment to start.
              </div>
            )}
          </div>
        )}
      </main>
    </div>
  );
}
