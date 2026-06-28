"use client";

import { AuthGuard } from "@/components/AuthGuard";
import { Navigation } from "@/components/Navigation";
import { assessmentClient } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import { ConnectError } from "@connectrpc/connect";
import { Badge, Button, Card, CardContent, Skeleton } from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { BookOpen, ChevronLeft, Clock, FileText } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useState } from "react";
import { toast } from "sonner";

interface PageProps {
  params: Promise<{ id: string }>;
}

const categories: Record<number | string, string> = {
  1: "Incident Simulation",
  2: "Architecture Review",
  3: "Code Review",
  4: "Feature Design",
  5: "Production Debugging",
  6: "Database Optimization",
  7: "Security Investigation",
  8: "Performance Investigation",
  9: "Reliability Engineering",
};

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

function AssessmentDetailContent({ params }: PageProps) {
  const router = useRouter();
  const { id: assessmentId } = use(params);
  const candidateId = useAuthStore((s) => s.user?.id ?? null);
  const [error, setError] = useState<string | null>(null);

  const { data: assessmentData, isLoading } = useQuery({
    queryKey: ["assessment", assessmentId],
    queryFn: () => assessmentClient.getAssessment({ assessmentId }),
    enabled: !!assessmentId,
  });

  const { data: submissionsData } = useQuery({
    queryKey: ["mySubmissionsCheck", candidateId],
    queryFn: () =>
      assessmentClient.listMySubmissions({
        candidateId: candidateId ?? "",
        page: { page: 1, pageSize: 50 },
      }),
    enabled: !!candidateId,
  });

  const activeSubmission = submissionsData?.submissions.find(
    (s) => s.assessmentId === assessmentId && s.status === 1,
  );

  const startMutation = useMutation({
    mutationFn: async () => {
      setError(null);
      const resp = await assessmentClient.startAssessment({
        assessmentId,
        candidateId: candidateId ?? "",
      });
      return resp;
    },
    onSuccess: (data) => {
      if (data.submission) {
        router.push(`/assessments/${assessmentId}/take?submissionId=${data.submission.id}`);
      }
    },
    onError: (err: unknown) => {
      const msg =
        err instanceof ConnectError ? err.rawMessage : (err as { message?: string })?.message;
      const display = msg || "Failed to start simulation. Please try again.";
      setError(display);
      toast.error(display);
    },
  });

  if (isLoading) {
    return (
      <div className="min-h-screen bg-background text-foreground flex flex-col">
        <Navigation />
        <main className="flex-1 max-w-4xl w-full mx-auto p-6 space-y-6">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-24 w-full" />
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <Skeleton className="h-64 md:col-span-2" />
            <Skeleton className="h-48" />
          </div>
        </main>
      </div>
    );
  }

  const assessment = assessmentData?.assessment;
  if (!assessment) {
    return (
      <div className="min-h-screen bg-background text-foreground flex flex-col">
        <Navigation />
        <div className="flex-1 flex items-center justify-center text-destructive">
          Simulation not found.
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-4xl w-full mx-auto p-6 space-y-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        <Link
          href="/assessments"
          className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground transition-colors"
        >
          <ChevronLeft size={16} />
          Back to Catalogue
        </Link>

        {error && (
          <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md">
            {error}
          </div>
        )}

        {/* Header */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-6 bg-muted/30 border border-border rounded-lg">
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Badge className="bg-primary/10 text-primary border border-primary/20 text-xs">
                {categories[assessment.category] || "Scenario"}
              </Badge>
              <Badge variant="outline" className="border-border text-muted-foreground text-xs">
                Difficulty {assessment.difficulty}/10
              </Badge>
            </div>
            <h1 className="text-2xl sm:text-3xl font-bold font-display tracking-tight text-foreground">
              {assessment.title}
            </h1>
          </div>

          {activeSubmission ? (
            <div className="flex flex-col items-start gap-1 self-start sm:self-center">
              <Button
                disabled
                className="opacity-60 cursor-not-allowed bg-muted text-muted-foreground border border-border"
                data-testid="start-assessment-btn"
              >
                Already In Progress
              </Button>
              <p className="text-xs text-muted-foreground">
                Active session found.{" "}
                <Link
                  href={`/assessments/${assessmentId}/take?submissionId=${activeSubmission.id}`}
                  className="text-primary hover:underline"
                >
                  Resume →
                </Link>
              </p>
            </div>
          ) : (
            <Button
              onClick={() => startMutation.mutate()}
              disabled={startMutation.isPending}
              isLoading={startMutation.isPending}
              className="bg-primary hover:bg-primary/90 text-primary-foreground font-semibold whitespace-nowrap self-start sm:self-center"
              data-testid="start-assessment-btn"
            >
              {startMutation.isPending ? "Starting..." : "Start Assessment"}
            </Button>
          )}
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {/* Main Description */}
          <div className="md:col-span-2 space-y-6">
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardContent className="px-0 py-0 space-y-4">
                <h3 className="text-lg font-bold font-display text-foreground">
                  Simulation Scenario
                </h3>
                <p className="text-muted-foreground text-sm leading-relaxed whitespace-pre-line">
                  {assessment.description}
                </p>
              </CardContent>
            </Card>

            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardContent className="px-0 py-0 space-y-4">
                <h3 className="text-lg font-bold font-display text-foreground">
                  Evaluated Capabilities
                </h3>
                <div className="flex flex-wrap gap-2">
                  {assessment.capabilityDimensions?.map((dim) => (
                    <Badge
                      key={dim}
                      variant="outline"
                      className="border-primary/30 text-primary font-mono py-1 px-2.5"
                    >
                      {dimensionLabels[dim] || "Capability"}
                    </Badge>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* Details Sidebar */}
          <div className="space-y-6">
            <Card className="border-border bg-card/60 backdrop-blur-xl p-6">
              <CardContent className="px-0 py-0 space-y-4">
                <h3 className="text-lg font-bold font-display text-foreground">
                  Simulation Details
                </h3>

                <div className="space-y-3">
                  <div className="flex items-center gap-3 text-sm">
                    <Clock className="text-muted-foreground" size={18} />
                    <div>
                      <p className="text-muted-foreground text-xs">Estimated Duration</p>
                      <p className="text-foreground font-medium">
                        {assessment.durationMinutes} minutes
                      </p>
                    </div>
                  </div>

                  <div className="flex items-center gap-3 text-sm">
                    <BookOpen className="text-muted-foreground" size={18} />
                    <div>
                      <p className="text-muted-foreground text-xs">Simulated Tasks</p>
                      <p className="text-foreground font-medium">
                        {assessment.tasks?.length || 0} required steps
                      </p>
                    </div>
                  </div>

                  <div className="flex items-center gap-3 text-sm">
                    <FileText className="text-muted-foreground" size={18} />
                    <div>
                      <p className="text-muted-foreground text-xs">Attached Resources</p>
                      <p className="text-foreground font-medium">
                        {assessment.resources?.length || 0} helper files
                      </p>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </main>
    </div>
  );
}

export default function AssessmentDetailPage({ params }: PageProps) {
  return (
    <AuthGuard requiredRole="USER_ROLE_CANDIDATE">
      <AssessmentDetailContent params={params} />
    </AuthGuard>
  );
}
