"use client";

import { Navigation } from "@/components/Navigation";
import { recruiterClient } from "@/lib/connect";
import { Badge, Button, Card } from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { ArrowLeft, Check, User } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useEffect, useState } from "react";

interface SearchProps {
  params: Promise<{ id: string }>;
}

const dimensionLabels: Record<number | string, string> = {
  1: "Problem Solving",
  2: "Debugging",
  3: "API Design",
  4: "Database Engineering",
  5: "System Design",
  6: "Distributed Systems",
  7: "Reliability Engineering",
  8: "Security",
  9: "Code Quality",
  10: "Testing",
  11: "Communication",
  12: "Delivery",
};

const confidenceLabels: Record<number | string, string> = {
  0: "Unspecified",
  1: "Low",
  2: "Medium",
  3: "High",
  4: "Verified",
};

export default function MatchCandidatesPage({ params }: SearchProps) {
  const router = useRouter();
  const { id: jobId } = use(params);
  const [minScore, setMinScore] = useState<number>(0);
  const [sortByScore, setSortByScore] = useState<boolean>(true);
  const [shortlistedMap, setShortlistedMap] = useState<Record<string, boolean>>({});

  useEffect(() => {
    const token = localStorage.getItem("token");
    const role = localStorage.getItem("role");
    if (!token || role !== "USER_ROLE_RECRUITER") {
      router.push("/login");
    }
  }, [router]);

  // Query job details
  const { data: jobData, isLoading: loadingJob } = useQuery({
    queryKey: ["jobDetail", jobId],
    queryFn: () => recruiterClient.getJob({ jobId }),
    enabled: !!jobId,
  });

  // Query matching candidates (blinded)
  const { data: searchData, isLoading: loadingCandidates } = useQuery({
    queryKey: ["matchCandidates", jobId, minScore, sortByScore],
    queryFn: () =>
      recruiterClient.searchCandidates({
        jobId,
        minOverallScore: minScore,
        sortByScore,
        page: { page: 1, pageSize: 20 },
      }),
    enabled: !!jobId,
  });

  const shortlistMutation = useMutation({
    mutationFn: async (candidateId: string) => {
      const resp = await recruiterClient.shortlistCandidate({
        jobId,
        candidateId,
      });
      return { candidateId, shortlisted: resp.shortlisted };
    },
    onSuccess: (data) => {
      setShortlistedMap((prev) => ({ ...prev, [data.candidateId]: true }));
    },
  });

  if (loadingJob) {
    return (
      <div className="min-h-screen bg-[#030712] text-white flex flex-col">
        <Navigation />
        <div className="flex-1 flex items-center justify-center">Loading job specifications...</div>
      </div>
    );
  }

  const job = jobData?.job;
  if (!job) {
    return (
      <div className="min-h-screen bg-[#030712] text-white flex flex-col">
        <Navigation />
        <div className="flex-1 flex items-center justify-center text-destructive">
          Job posting not found.
        </div>
      </div>
    );
  }

  const candidates = searchData?.candidates || [];

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-5xl w-full mx-auto p-6 space-y-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px] pointer-events-none" />

        <Link
          href="/recruiter/jobs"
          className="inline-flex items-center gap-1 text-sm text-gray-400 hover:text-white transition-colors"
        >
          <ArrowLeft size={16} />
          Back to Openings
        </Link>

        {/* Job Header Info */}
        <div className="p-6 bg-white/5 border border-white/10 rounded-lg space-y-3">
          <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-xs w-fit">
            Requirements Matching
          </Badge>
          <h1 className="text-2xl font-bold font-display text-white">{job.title}</h1>
          <p className="text-sm text-gray-400 leading-relaxed max-w-3xl">{job.description}</p>
        </div>

        {/* Search Matching Controls */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 p-4 bg-white/5 border border-white/10 rounded-lg items-center">
          <div className="space-y-1">
            <span className="text-xs font-semibold text-gray-300 block">
              Min Overall Score ({minScore})
            </span>
            <input
              type="range"
              min={0}
              max={100}
              value={minScore}
              onChange={(e) => setMinScore(Number(e.target.value))}
              className="w-full h-1 bg-white/10 rounded accent-emerald-500 mt-2"
            />
          </div>

          <div className="flex items-center gap-2 sm:justify-end">
            <span className="text-xs font-semibold text-gray-300">Sort by Capability Score</span>
            <input
              type="checkbox"
              checked={sortByScore}
              onChange={(e) => setSortByScore(e.target.checked)}
              className="h-4 w-4 bg-black/50 border-white/10 rounded text-emerald-600 focus:ring-emerald-500 accent-emerald-500"
            />
          </div>
        </div>

        {/* Blinded Candidate List */}
        {loadingCandidates ? (
          <div className="text-center py-12 text-gray-400">Searching matching profiles...</div>
        ) : (
          <div className="space-y-6">
            {candidates.length > 0 ? (
              candidates.map((c) => (
                <Card
                  key={c.candidateId}
                  className="border-white/5 bg-black/40 backdrop-blur-xl p-6 space-y-4 hover:border-white/10 transition-all"
                >
                  <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between border-b border-white/5 pb-4 gap-4">
                    <div className="flex items-center gap-3">
                      <div className="rounded-full bg-white/5 p-2 text-gray-400 border border-white/15">
                        <User size={20} />
                      </div>
                      <div>
                        <h3 className="text-base font-bold font-display text-white">
                          Anonymous Candidate Profile
                        </h3>
                        <div className="flex items-center gap-2 text-xs text-gray-500 font-mono">
                          <span>Assessments completed: {c.assessmentCount}</span>
                          <span>•</span>
                          <span>ID: {c.candidateId.slice(0, 8)}</span>
                        </div>
                      </div>
                    </div>

                    <div className="flex items-center gap-4">
                      <div className="text-left sm:text-right">
                        <p className="text-xs text-gray-500 font-mono">Capability Score</p>
                        <p className="text-xl font-display font-extrabold text-emerald-400">
                          {c.overallScore}/100
                        </p>
                      </div>
                      <Badge className="bg-emerald-600 text-white text-xs">
                        {c.overallConfidence ? confidenceLabels[c.overallConfidence] : "Low"}
                      </Badge>

                      <Button
                        size="sm"
                        disabled={shortlistedMap[c.candidateId] || shortlistMutation.isPending}
                        onClick={() => shortlistMutation.mutate(c.candidateId)}
                        className={`font-semibold ${
                          shortlistedMap[c.candidateId]
                            ? "bg-white/10 text-gray-400 border border-white/5 cursor-default"
                            : "bg-emerald-600 hover:bg-emerald-500 text-white"
                        }`}
                      >
                        {shortlistedMap[c.candidateId] ? (
                          <span className="flex items-center gap-1">
                            <Check size={14} />
                            Shortlisted
                          </span>
                        ) : (
                          "Shortlist"
                        )}
                      </Button>
                    </div>
                  </div>

                  {/* Capability Details (Blinded Grid) */}
                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                    {c.dimensionScores && c.dimensionScores.length > 0 ? (
                      c.dimensionScores.map((ds) => (
                        <div
                          key={ds.dimension}
                          className="p-3 bg-white/5 border border-white/5 rounded-lg space-y-1"
                        >
                          <p className="text-[10px] text-gray-500 font-semibold uppercase tracking-wider truncate">
                            {dimensionLabels[ds.dimension] || "Capability"}
                          </p>
                          <div className="flex items-center justify-between">
                            <span className="text-sm font-bold text-gray-200 font-mono">
                              {ds.score}/100
                            </span>
                            <Badge
                              variant="outline"
                              className="text-[8px] text-gray-500 p-0 border-transparent"
                            >
                              {confidenceLabels[ds.confidence] || "Low"}
                            </Badge>
                          </div>
                        </div>
                      ))
                    ) : (
                      <p className="text-xs text-gray-500 col-span-full">
                        No dimensional breakdown matches available.
                      </p>
                    )}
                  </div>
                </Card>
              ))
            ) : (
              <div className="p-12 text-center text-gray-400 border border-dashed border-white/10 rounded-lg">
                No candidates matched the job requirements. Try broadening your criteria.
              </div>
            )}
          </div>
        )}
      </main>
    </div>
  );
}
