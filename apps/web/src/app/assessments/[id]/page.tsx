"use client";

import { Navigation } from "@/components/Navigation";
import { assessmentClient } from "@/lib/connect";
import { Badge, Button, Card, CardContent } from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { BookOpen, ChevronLeft, Clock, FileText } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useEffect, useState } from "react";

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

export default function AssessmentDetailPage({ params }: PageProps) {
  const router = useRouter();
  const { id: assessmentId } = use(params);
  const [candidateId, setCandidateId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const token = localStorage.getItem("token");
    const userId = localStorage.getItem("userId");
    if (!token) {
      router.push("/login");
    } else {
      setCandidateId(userId);
    }
  }, [router]);

  // Query assessment details
  const { data: assessmentData, isLoading } = useQuery({
    queryKey: ["assessment", assessmentId],
    queryFn: () => assessmentClient.getAssessment({ assessmentId }),
    enabled: !!assessmentId,
  });

  const startMutation = useMutation({
    mutationFn: async () => {
      setError(null);
      const resp = await assessmentClient.startAssessment({
        assessmentId,
        candidateId: candidateId || "",
      });
      return resp;
    },
    onSuccess: (data) => {
      if (data.submission) {
        router.push(`/assessments/${assessmentId}/take?submissionId=${data.submission.id}`);
      }
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setError(errorObj?.message || "Failed to start simulation. Please try again.");
    },
  });

  if (isLoading) {
    return (
      <div className="min-h-screen bg-[#030712] text-white flex flex-col">
        <Navigation />
        <div className="flex-1 flex items-center justify-center">Loading simulation details...</div>
      </div>
    );
  }

  const assessment = assessmentData?.assessment;
  if (!assessment) {
    return (
      <div className="min-h-screen bg-[#030712] text-white flex flex-col">
        <Navigation />
        <div className="flex-1 flex items-center justify-center text-destructive">
          Simulation not found.
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-4xl w-full mx-auto p-6 space-y-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        <Link
          href="/assessments"
          className="inline-flex items-center gap-1 text-sm text-gray-400 hover:text-white transition-colors"
        >
          <ChevronLeft size={16} />
          Back to Catalogue
        </Link>

        {error && (
          <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md">
            {error}
          </div>
        )}

        {/* Detail Header */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-6 bg-white/5 border border-white/10 rounded-lg">
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <Badge className="bg-indigo-500/10 text-indigo-400 border border-indigo-500/20 text-xs">
                {categories[assessment.category] || "Scenario"}
              </Badge>
              <Badge variant="outline" className="border-white/10 text-gray-300 text-xs">
                Difficulty {assessment.difficulty}/10
              </Badge>
            </div>
            <h1 className="text-2xl sm:text-3xl font-bold font-display tracking-tight text-white">
              {assessment.title}
            </h1>
          </div>
          <Button
            onClick={() => startMutation.mutate()}
            disabled={startMutation.isPending}
            className="bg-indigo-600 hover:bg-indigo-500 text-white font-semibold whitespace-nowrap self-start sm:self-center"
            data-testid="start-assessment-btn"
          >
            {startMutation.isPending ? "Starting Simulation..." : "Start Assessment"}
          </Button>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {/* Main Description */}
          <div className="md:col-span-2 space-y-6">
            <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
              <CardContent className="px-0 py-0 space-y-4">
                <h3 className="text-lg font-bold font-display text-white">Simulation Scenario</h3>
                <p className="text-gray-300 text-sm leading-relaxed whitespace-pre-line">
                  {assessment.description}
                </p>
              </CardContent>
            </Card>

            {/* Target Capabilities */}
            <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
              <CardContent className="px-0 py-0 space-y-4">
                <h3 className="text-lg font-bold font-display text-white">
                  Evaluated Capabilities
                </h3>
                <div className="flex flex-wrap gap-2">
                  {assessment.capabilityDimensions?.map((dim) => (
                    <Badge
                      key={dim}
                      variant="outline"
                      className="border-indigo-500/30 text-indigo-400 font-mono py-1 px-2.5"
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
            <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
              <CardContent className="px-0 py-0 space-y-4">
                <h3 className="text-lg font-bold font-display text-white">Simulation Details</h3>

                <div className="space-y-3">
                  <div className="flex items-center gap-3 text-sm">
                    <Clock className="text-gray-400" size={18} />
                    <div>
                      <p className="text-gray-500 text-xs">Estimated Duration</p>
                      <p className="text-gray-200 font-medium">
                        {assessment.durationMinutes} minutes
                      </p>
                    </div>
                  </div>

                  <div className="flex items-center gap-3 text-sm">
                    <BookOpen className="text-gray-400" size={18} />
                    <div>
                      <p className="text-gray-500 text-xs">Simulated Tasks</p>
                      <p className="text-gray-200 font-medium">
                        {assessment.tasks?.length || 0} required steps
                      </p>
                    </div>
                  </div>

                  <div className="flex items-center gap-3 text-sm">
                    <FileText className="text-gray-400" size={18} />
                    <div>
                      <p className="text-gray-500 text-xs">Attached Resources</p>
                      <p className="text-gray-200 font-medium">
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
