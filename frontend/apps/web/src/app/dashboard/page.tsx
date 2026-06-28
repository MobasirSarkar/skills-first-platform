"use client";

import { AuthGuard } from "@/components/AuthGuard";
import { Navigation } from "@/components/Navigation";
import { assessmentClient, candidateClient } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@skills-first/ui";
import { useQuery } from "@tanstack/react-query";
import { motion } from "framer-motion";
import { Award, CheckCircle, ChevronRight, Code, RefreshCw } from "lucide-react";
import Link from "next/link";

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
  CAPABILITY_DIMENSION_PROBLEM_SOLVING: "Problem Solving",
  CAPABILITY_DIMENSION_DEBUGGING: "Debugging",
  CAPABILITY_DIMENSION_API_DESIGN: "API Design",
  CAPABILITY_DIMENSION_DATABASE_ENGINEERING: "Database Engineering",
  CAPABILITY_DIMENSION_SYSTEM_DESIGN: "System Design",
  CAPABILITY_DIMENSION_DISTRIBUTED_SYSTEMS: "Distributed Systems",
  CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING: "Reliability Engineering",
  CAPABILITY_DIMENSION_SECURITY: "Security",
  CAPABILITY_DIMENSION_CODE_QUALITY: "Code Quality",
  CAPABILITY_DIMENSION_TESTING: "Testing",
  CAPABILITY_DIMENSION_COMMUNICATION: "Communication",
  CAPABILITY_DIMENSION_DELIVERY: "Delivery",
};

const confidenceLabels: Record<number | string, string> = {
  0: "Unspecified",
  1: "Low",
  2: "Medium",
  3: "High",
  4: "Verified",
  CAPABILITY_CONFIDENCE_UNSPECIFIED: "Unspecified",
  CAPABILITY_CONFIDENCE_LOW: "Low",
  CAPABILITY_CONFIDENCE_MEDIUM: "Medium",
  CAPABILITY_CONFIDENCE_HIGH: "High",
  CAPABILITY_CONFIDENCE_VERIFIED: "Verified",
};

const _statusLabels: Record<number | string, string> = {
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

function DashboardContent() {
  const candidateId = useAuthStore((s) => s.user?.id ?? null);

  // Queries
  const {
    data: profileData,
    refetch: refetchProfile,
    isFetching: isFetchingProfile,
  } = useQuery({
    queryKey: ["candidateProfile", candidateId],
    queryFn: () => candidateClient.getCapabilityProfile({ candidateId: candidateId ?? "" }),
    enabled: !!candidateId,
  });

  const {
    data: historyData,
    refetch: refetchHistory,
    isFetching: isFetchingHistory,
  } = useQuery({
    queryKey: ["submissionHistory", candidateId],
    queryFn: () =>
      candidateClient.listSubmissionHistory({
        candidateId: candidateId ?? "",
        page: { page: 1, pageSize: 5 },
      }),
    enabled: !!candidateId,
  });

  const { data: assessmentsData } = useQuery({
    queryKey: ["assessments"],
    queryFn: () =>
      assessmentClient.listAssessments({
        page: { page: 1, pageSize: 6 },
      }),
  });

  const isRefreshing = isFetchingProfile || isFetchingHistory;

  const handleRefresh = () => {
    refetchProfile();
    refetchHistory();
  };

  if (!candidateId) return null;

  const profile = profileData?.profile;
  const submissions = historyData?.submissions || [];
  const assessments = assessmentsData?.assessments || [];

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />

      <main className="flex-1 max-w-7xl w-full mx-auto p-6 space-y-8 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />
        <div className="absolute bottom-[-10%] right-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px] pointer-events-none" />

        {/* Dashboard Header */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold font-display tracking-tight text-foreground">
              Candidate Dashboard
            </h1>
            <p className="text-sm text-muted-foreground">
              Track your demonstrated capabilities, take assessments, and review past submissions.
            </p>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={handleRefresh}
            isLoading={isRefreshing}
            disabled={isRefreshing}
            className="border-border text-muted-foreground hover:bg-accent hover:text-foreground"
          >
            <RefreshCw size={16} className={isRefreshing ? "animate-spin" : ""} />
            {isRefreshing ? "Refreshing..." : "Refresh"}
          </Button>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Capability Profile Column */}
          <div className="lg:col-span-2 space-y-6">
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-xl font-bold font-display text-foreground flex items-center gap-2">
                  <Award className="text-indigo-400" />
                  Your Capability Profile
                </CardTitle>
                <CardDescription className="text-muted-foreground">
                  Calculated dynamically from interactive sandbox simulations.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0 space-y-6">
                {/* Overall Score Badge Banner */}
                <div className="flex items-center justify-between p-4 bg-muted/30 border border-border rounded-lg">
                  <div>
                    <p className="text-xs font-mono uppercase tracking-wider text-muted-foreground">
                      Overall Capability Score
                    </p>
                    <p
                      className="text-3xl font-display font-extrabold text-indigo-400"
                      data-testid="overall-score"
                    >
                      {profile?.overallScore ?? "—"}/100
                    </p>
                  </div>
                  <div className="text-right">
                    <p className="text-xs font-mono uppercase tracking-wider text-muted-foreground">
                      Confidence Level
                    </p>
                    <Badge className="bg-indigo-600 text-white mt-1">
                      {profile?.overallConfidence
                        ? confidenceLabels[profile.overallConfidence]
                        : "Low"}
                    </Badge>
                  </div>
                </div>

                {/* Score list with Animated Bars */}
                <div className="space-y-4">
                  {profile?.scores && profile.scores.length > 0 ? (
                    profile.scores.map((s) => (
                      <div key={s.dimension} className="space-y-1">
                        <div className="flex items-center justify-between text-sm">
                          <span className="font-semibold text-foreground">
                            {dimensionLabels[s.dimension] || "Unknown Dimension"}
                          </span>
                          <span className="font-mono text-indigo-400 font-bold">{s.score}/100</span>
                        </div>
                        <div className="h-2 w-full bg-white/5 rounded-full overflow-hidden border border-border">
                          <motion.div
                            initial={{ width: 0 }}
                            animate={{ width: `${s.score}%` }}
                            transition={{ duration: 0.8, ease: "easeOut" }}
                            className="h-full bg-gradient-to-r from-indigo-500 to-violet-500 rounded-full"
                          />
                        </div>
                        <div className="flex justify-between text-[10px] text-muted-foreground font-mono">
                          <span>Evidence count: {s.evidenceCount}</span>
                          <span>Confidence: {confidenceLabels[s.confidence] || "Low"}</span>
                        </div>
                      </div>
                    ))
                  ) : (
                    <p className="text-sm text-muted-foreground text-center py-6">
                      No capability scores evaluated yet. Complete an assessment to start building
                      your profile.
                    </p>
                  )}
                </div>
              </CardContent>
            </Card>

            {/* Available Assessments */}
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-xl font-bold font-display text-foreground flex items-center gap-2">
                  <Code className="text-emerald-400" />
                  Available Assessments
                </CardTitle>
                <CardDescription className="text-muted-foreground">
                  Select a simulation to measure and showcase your skills.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0" data-testid="assessments-list">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  {assessments.length > 0 ? (
                    assessments.map((a) => (
                      <Card
                        key={a.id}
                        className="border-border bg-white/5 hover:bg-white/10 transition-all p-4 flex flex-col justify-between"
                      >
                        <div className="space-y-2">
                          <div className="flex items-center justify-between">
                            <Badge
                              variant="outline"
                              className="border-indigo-500/30 text-indigo-400 text-[10px]"
                            >
                              Difficulty: {a.difficulty}/10
                            </Badge>
                            <span className="text-xs text-muted-foreground font-mono">
                              {a.durationMinutes} mins
                            </span>
                          </div>
                          <CardTitle className="text-base font-bold text-foreground font-display">
                            {a.title}
                          </CardTitle>
                          <p className="text-xs text-muted-foreground line-clamp-2">
                            {a.description}
                          </p>
                        </div>
                        <Link
                          href={`/assessments/${a.id}`}
                          className="mt-4"
                          data-testid="assessment-card-link"
                        >
                          <Button
                            size="sm"
                            className="w-full bg-indigo-600 hover:bg-indigo-500 text-white flex items-center justify-center gap-1"
                          >
                            View Simulation
                            <ChevronRight size={14} />
                          </Button>
                        </Link>
                      </Card>
                    ))
                  ) : (
                    <p className="text-sm text-muted-foreground text-center py-6 col-span-2">
                      No assessments available in the catalog currently.
                    </p>
                  )}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* Submission History Sidebar */}
          <div className="space-y-6">
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardHeader className="px-0 pt-0">
                <CardTitle className="text-xl font-bold font-display text-foreground flex items-center gap-2">
                  <CheckCircle className="text-indigo-400" />
                  Submission History
                </CardTitle>
                <CardDescription className="text-muted-foreground">
                  Your past assessment simulation logs.
                </CardDescription>
              </CardHeader>
              <CardContent className="px-0 pb-0" data-testid="submissions-list">
                <div className="space-y-4">
                  {submissions.length > 0 ? (
                    submissions.map((s) => (
                      <div
                        key={s.id}
                        className="p-3 bg-muted/30 border border-border rounded-lg space-y-2"
                      >
                        <div className="flex items-start justify-between">
                          <div>
                            <h4 className="text-sm font-semibold text-foreground">
                              {s.assessmentTitle}
                            </h4>
                            <span className="text-[10px] text-muted-foreground font-mono">
                              {s.submittedAt
                                ? new Date(
                                    Number(s.submittedAt.seconds) * 1000,
                                  ).toLocaleDateString()
                                : ""}
                            </span>
                          </div>
                          <Badge variant="outline" className="border-border text-gray-300">
                            Score: {s.overallScore}
                          </Badge>
                        </div>
                      </div>
                    ))
                  ) : (
                    <p className="text-xs text-muted-foreground text-center py-6">
                      No submissions found.
                    </p>
                  )}
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </main>
    </div>
  );
}

export default function DashboardPage() {
  return (
    <AuthGuard requiredRole="USER_ROLE_CANDIDATE">
      <DashboardContent />
    </AuthGuard>
  );
}
