"use client";

import { Navigation } from "@/components/Navigation";
import { assessmentClient } from "@/lib/connect";
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Label,
} from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, FileText, HelpCircle } from "lucide-react";
import { useRouter } from "next/navigation";
import { use, useEffect, useState } from "react";

interface TakeProps {
  params: Promise<{ id: string }>;
  searchParams: Promise<{ submissionId: string }>;
}

const submissionTypeLabels: Record<number | string, string> = {
  1: "Plain Text",
  2: "Markdown",
  3: "SQL Query",
  4: "Source Code",
  5: "Architecture Document",
};

export default function TakeAssessmentPage({ params, searchParams }: TakeProps) {
  const router = useRouter();
  const { id: assessmentId } = use(params);
  const { submissionId } = use(searchParams);

  const [candidateId, setCandidateId] = useState<string | null>(null);
  const [answers, setAnswers] = useState<Record<string, string>>({});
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
  const { data: assessmentData, isLoading: loadingAssessment } = useQuery({
    queryKey: ["takeAssessment", assessmentId],
    queryFn: () => assessmentClient.getAssessment({ assessmentId }),
    enabled: !!assessmentId,
  });

  const submitMutation = useMutation({
    mutationFn: async () => {
      setError(null);
      const assessment = assessmentData?.assessment;
      if (!assessment) throw new Error("Assessment not loaded");

      // Package task submissions matching proto structure:
      // message TaskSubmission { string task_id = 1; string content = 2; SubmissionType submission_type = 3; }
      const taskSubmissions = (assessment.tasks || []).map((t) => ({
        taskId: t.id,
        content: answers[t.id] || "",
        submissionType: t.submissionType,
      }));

      const resp = await assessmentClient.submitAssessment({
        submissionId,
        candidateId: candidateId || "",
        taskSubmissions,
      });
      return resp;
    },
    onSuccess: () => {
      router.push("/submissions");
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setError(errorObj?.message || "Failed to submit assessment. Please try again.");
    },
  });

  if (loadingAssessment) {
    return (
      <div className="min-h-screen bg-[#030712] text-white flex flex-col">
        <Navigation />
        <div className="flex-1 flex items-center justify-center">Loading simulation tasks...</div>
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

  const handleTextChange = (taskId: string, val: string) => {
    setAnswers((prev) => ({ ...prev, [taskId]: val }));
  };

  const handleFormSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    submitMutation.mutate();
  };

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-7xl w-full mx-auto p-6 space-y-6 relative flex flex-col lg:flex-row gap-6">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        {/* Resources Pane (Left) */}
        <div className="w-full lg:w-1/3 space-y-6 flex-shrink-0">
          <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6 h-full flex flex-col">
            <CardHeader className="px-0 pt-0">
              <CardTitle className="text-xl font-bold font-display text-white flex items-center gap-2">
                <FileText className="text-indigo-400" />
                Scenario Resources
              </CardTitle>
              <CardDescription className="text-gray-400">
                Reference these documents to solve the tasks.
              </CardDescription>
            </CardHeader>
            <CardContent className="px-0 pb-0 flex-1 overflow-y-auto space-y-4 max-h-[60vh] lg:max-h-[70vh]">
              {assessment.resources && assessment.resources.length > 0 ? (
                assessment.resources.map((res, idx) => (
                  <div
                    key={res.id || idx}
                    className="p-4 bg-white/5 border border-white/5 rounded-lg space-y-2"
                  >
                    <div className="flex items-center justify-between border-b border-white/5 pb-2">
                      <h4 className="text-sm font-semibold text-gray-200">{res.name}</h4>
                      <Badge
                        variant="outline"
                        className="border-white/10 text-gray-400 text-[10px]"
                      >
                        ID: {res.id.slice(0, 8)}
                      </Badge>
                    </div>
                    <pre className="text-xs text-gray-300 font-mono bg-black/30 p-2.5 rounded border border-white/5 overflow-x-auto whitespace-pre-wrap max-h-48">
                      {res.content}
                    </pre>
                  </div>
                ))
              ) : (
                <p className="text-sm text-gray-500 text-center py-6">
                  No resources attached to this simulation.
                </p>
              )}
            </CardContent>
          </Card>
        </div>

        {/* Tasks Form Pane (Right) */}
        <div className="flex-1 space-y-6">
          {error && (
            <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md flex items-center gap-2">
              <AlertTriangle size={16} />
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={handleFormSubmit} className="space-y-6">
            <div className="flex items-center justify-between p-4 bg-white/5 border border-white/10 rounded-lg">
              <div>
                <h2 className="text-lg font-bold font-display text-white">{assessment.title}</h2>
                <p className="text-xs text-gray-400">Submission ID: {submissionId.slice(0, 8)}</p>
              </div>
              <Button
                type="submit"
                disabled={submitMutation.isPending}
                className="bg-emerald-600 hover:bg-emerald-500 text-white font-semibold"
                data-testid="submit-assessment-btn"
              >
                {submitMutation.isPending ? "Submitting..." : "Submit Assessment"}
              </Button>
            </div>

            <div className="space-y-6">
              {assessment.tasks?.map((task, idx) => (
                <Card
                  key={task.id}
                  className="border-white/5 bg-black/40 backdrop-blur-xl p-6 space-y-4"
                >
                  <div className="flex items-center justify-between border-b border-white/5 pb-3">
                    <h3 className="text-base font-bold font-display text-white flex items-center gap-2">
                      <HelpCircle size={18} className="text-indigo-400" />
                      Task #{idx + 1}
                    </h3>
                    <Badge
                      variant="outline"
                      className="border-indigo-500/30 text-indigo-400 text-[10px]"
                    >
                      Expected: {submissionTypeLabels[task.submissionType] || "Text"}
                    </Badge>
                  </div>

                  <p className="text-sm text-gray-300 leading-relaxed">{task.description}</p>

                  <div className="space-y-2">
                    <Label htmlFor={`task-${task.id}`} className="text-xs font-mono text-gray-400">
                      Your Response
                    </Label>
                    <textarea
                      id={`task-${task.id}`}
                      name={`task-${task.id}`}
                      data-testid={`task-input-${task.id}`}
                      rows={6}
                      value={answers[task.id] || ""}
                      onChange={(e) => handleTextChange(task.id, e.target.value)}
                      placeholder="Type your structured solution, SQL query, code block, or explanation here..."
                      className="w-full bg-black/50 border border-white/10 text-white rounded-md p-3 text-sm focus:border-indigo-500 outline-none font-mono focus:ring-1 focus:ring-indigo-500"
                    />
                  </div>
                </Card>
              ))}
            </div>
          </form>
        </div>
      </main>
    </div>
  );
}
