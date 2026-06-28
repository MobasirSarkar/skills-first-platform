"use client";

import { Navigation } from "@/components/Navigation";
import { assessmentClient } from "@/lib/connect";
import { useAuthStore } from "@/store/auth";
import { ConnectError } from "@connectrpc/connect";
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Label,
  Skeleton,
} from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, FileText, HelpCircle } from "lucide-react";
import { useRouter } from "next/navigation";
import { use, useState } from "react";
import { toast } from "sonner";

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
  const candidateId = useAuthStore((s) => s.user?.id ?? null);
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);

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

      const taskSubmissions = (assessment.tasks || []).map((t) => ({
        taskId: t.id,
        content: answers[t.id] || "",
        submissionType: t.submissionType,
      }));

      const resp = await assessmentClient.submitAssessment({
        submissionId,
        candidateId: candidateId ?? "",
        taskSubmissions,
      });
      return resp;
    },
    onSuccess: () => {
      toast.success("Assessment submitted!");
      router.push("/submissions");
    },
    onError: (err: unknown) => {
      const msg =
        err instanceof ConnectError ? err.rawMessage : (err as { message?: string })?.message;
      const display = msg || "Failed to submit assessment. Please try again.";
      setError(display);
      toast.error(display);
    },
  });

  if (loadingAssessment) {
    return (
      <div className="min-h-screen bg-background text-foreground flex flex-col">
        <Navigation />
        <main className="flex-1 max-w-7xl w-full mx-auto p-6 flex flex-col lg:flex-row gap-6">
          <Skeleton className="w-full lg:w-1/3 h-96 flex-shrink-0" />
          <div className="flex-1 space-y-6">
            <Skeleton className="h-16 w-full" />
            <Skeleton className="h-64 w-full" />
            <Skeleton className="h-64 w-full" />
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

  const handleTextChange = (taskId: string, val: string) => {
    setAnswers((prev) => ({ ...prev, [taskId]: val }));
  };

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-7xl w-full mx-auto p-6 space-y-6 relative flex flex-col lg:flex-row gap-6">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        {/* Resources Pane */}
        <div className="w-full lg:w-1/3 space-y-6 flex-shrink-0">
          <Card className="border-border bg-card/60 backdrop-blur-xl p-6 h-full flex flex-col">
            <CardHeader className="px-0 pt-0">
              <CardTitle className="text-xl font-bold font-display text-foreground flex items-center gap-2">
                <FileText className="text-primary" />
                Scenario Resources
              </CardTitle>
              <CardDescription className="text-muted-foreground">
                Reference these documents to solve the tasks.
              </CardDescription>
            </CardHeader>
            <CardContent className="px-0 pb-0 flex-1 overflow-y-auto space-y-4 max-h-[60vh] lg:max-h-[70vh]">
              {assessment.resources && assessment.resources.length > 0 ? (
                assessment.resources.map((res, idx) => (
                  <div
                    key={res.id || idx}
                    className="p-4 bg-muted/30 border border-border rounded-lg space-y-2"
                  >
                    <div className="flex items-center justify-between border-b border-border pb-2">
                      <h4 className="text-sm font-semibold text-foreground">{res.name}</h4>
                      <Badge
                        variant="outline"
                        className="border-border text-muted-foreground text-[10px]"
                      >
                        ID: {res.id.slice(0, 8)}
                      </Badge>
                    </div>
                    <pre className="text-xs text-foreground font-mono bg-background/60 p-2.5 rounded border border-border overflow-x-auto whitespace-pre-wrap max-h-48">
                      {res.content}
                    </pre>
                  </div>
                ))
              ) : (
                <p className="text-sm text-muted-foreground text-center py-6">
                  No resources attached to this simulation.
                </p>
              )}
            </CardContent>
          </Card>
        </div>

        {/* Tasks Form Pane */}
        <div className="flex-1 space-y-6">
          {error && (
            <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md flex items-center gap-2">
              <AlertTriangle size={16} />
              <span>{error}</span>
            </div>
          )}

          <form
            onSubmit={(e) => {
              e.preventDefault();
              submitMutation.mutate();
            }}
            className="space-y-6"
          >
            <div className="flex items-center justify-between p-4 bg-muted/30 border border-border rounded-lg">
              <div>
                <h2 className="text-lg font-bold font-display text-foreground">
                  {assessment.title}
                </h2>
                <p className="text-xs text-muted-foreground">
                  Submission ID: {submissionId.slice(0, 8)}
                </p>
              </div>
              <Button
                type="submit"
                disabled={submitMutation.isPending}
                isLoading={submitMutation.isPending}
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
                  className="border-border bg-card/60 backdrop-blur-xl p-6 space-y-4"
                >
                  <div className="flex items-center justify-between border-b border-border pb-3">
                    <h3 className="text-base font-bold font-display text-foreground flex items-center gap-2">
                      <HelpCircle size={18} className="text-primary" />
                      Task #{idx + 1}
                    </h3>
                    <Badge variant="outline" className="border-primary/30 text-primary text-[10px]">
                      Expected: {submissionTypeLabels[task.submissionType] || "Text"}
                    </Badge>
                  </div>

                  <p className="text-sm text-muted-foreground leading-relaxed">
                    {task.description}
                  </p>

                  <div className="space-y-2">
                    <Label
                      htmlFor={`task-${task.id}`}
                      className="text-xs font-mono text-muted-foreground"
                    >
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
                      className="w-full bg-background border border-border text-foreground rounded-md p-3 text-sm focus:border-primary outline-none font-mono focus:ring-1 focus:ring-primary placeholder:text-muted-foreground"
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
