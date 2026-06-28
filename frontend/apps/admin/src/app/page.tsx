"use client";

import {
  CATEGORY_LABELS,
  DIMENSION_LABELS,
  EVALUATION_STATUS_LABELS,
  RESOURCE_TYPE_LABELS,
  SUBMISSION_STATUS_COLORS,
  SUBMISSION_STATUS_LABELS,
  SUBMISSION_TYPE_LABELS,
} from "@/constants";
import { assessmentClient, candidateClient, scoringClient } from "@/lib/connect";
import { type UuidLookupFormValues, uuidLookupSchema } from "@/schemas/search";
import { useAdminStore } from "@/store/useAdminStore";
import { zodResolver } from "@hookform/resolvers/zod";
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Input,
  Label,
  Separator,
  Skeleton,
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
  ThemeToggle,
} from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import {
  Activity,
  Award,
  BookOpen,
  Clock,
  Cpu,
  Database,
  Eye,
  Play,
  RefreshCw,
  RotateCw,
  Search,
  Zap,
} from "lucide-react";
import { useForm } from "react-hook-form";

export default function AdminHomePage() {
  // Zustand State (using Context-wrapped Hook)
  const {
    activeTab,
    selectedAssessmentId,
    submissionQueryId,
    forceEvaluation,
    candidateQueryId,
    setActiveTab,
    setSelectedAssessmentId,
    setSubmissionQueryId,
    setForceEvaluation,
    setCandidateQueryId,
  } = useAdminStore();

  // Forms with Zod Validation
  const {
    register: registerSubmission,
    handleSubmit: handleSubmitSubmission,
    formState: { errors: submissionErrors },
  } = useForm<UuidLookupFormValues>({
    resolver: zodResolver(uuidLookupSchema),
    defaultValues: { id: "" },
  });

  const {
    register: registerCandidate,
    handleSubmit: handleSubmitCandidate,
    formState: { errors: candidateErrors },
  } = useForm<UuidLookupFormValues>({
    resolver: zodResolver(uuidLookupSchema),
    defaultValues: { id: "" },
  });

  // Queries
  const {
    data: assessmentsData,
    isLoading: loadingAssessments,
    refetch: refetchAssessments,
  } = useQuery({
    queryKey: ["adminAssessments"],
    queryFn: () => assessmentClient.listAssessments({ page: { page: 1, pageSize: 20 } }),
  });

  const { data: selectedAssessmentData, isLoading: loadingSelectedAssessment } = useQuery({
    queryKey: ["adminAssessmentDetail", selectedAssessmentId],
    queryFn: () => assessmentClient.getAssessment({ assessmentId: selectedAssessmentId || "" }),
    enabled: !!selectedAssessmentId,
  });

  const {
    data: submissionData,
    isLoading: loadingSubmission,
    refetch: refetchSubmission,
  } = useQuery({
    queryKey: ["adminSubmission", submissionQueryId],
    queryFn: () => assessmentClient.getSubmission({ submissionId: submissionQueryId || "" }),
    enabled: !!submissionQueryId,
  });

  const {
    data: submissionScoreData,
    isLoading: loadingSubmissionScore,
    refetch: refetchSubmissionScore,
  } = useQuery({
    queryKey: ["adminSubmissionScore", submissionQueryId],
    queryFn: () => scoringClient.getSubmissionScore({ submissionId: submissionQueryId || "" }),
    enabled: !!submissionQueryId,
  });

  const { data: candidateProfileData, isLoading: loadingCandidateProfile } = useQuery({
    queryKey: ["adminCandidateProfile", candidateQueryId],
    queryFn: () => candidateClient.getCapabilityProfile({ candidateId: candidateQueryId || "" }),
    enabled: !!candidateQueryId,
  });

  const { data: candidateScoresData, isLoading: loadingCandidateScores } = useQuery({
    queryKey: ["adminCandidateScores", candidateQueryId],
    queryFn: () =>
      scoringClient.getCandidateScores({
        candidateId: candidateQueryId || "",
        page: { page: 1, pageSize: 10 },
      }),
    enabled: !!candidateQueryId,
  });

  // Mutations
  const triggerEvaluationMutation = useMutation({
    mutationFn: async (subId: string) => {
      return scoringClient.triggerEvaluation({
        submissionId: subId,
        force: forceEvaluation,
      });
    },
    onSuccess: () => {
      refetchSubmission();
      refetchSubmissionScore();
    },
  });

  const onSearchSubmission = (values: UuidLookupFormValues) => {
    setSubmissionQueryId(values.id);
  };

  const onSearchCandidate = (values: UuidLookupFormValues) => {
    setCandidateQueryId(values.id);
  };

  const statsAssessmentsCount = assessmentsData?.assessments?.length || 0;

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col font-sans">
      {/* Top Banner Navigation Header */}
      <header className="border-b border-white/5 bg-black/40 backdrop-blur-xl px-6 py-4 flex items-center justify-between sticky top-0 z-50">
        <div className="flex items-center gap-3">
          <div className="h-8 w-8 rounded-lg bg-gradient-to-tr from-indigo-500 to-violet-500 flex items-center justify-center font-bold text-sm shadow-lg shadow-indigo-500/20">
            AG
          </div>
          <div>
            <h1 className="font-display text-lg font-bold tracking-tight text-white block">
              Antigravity Skills
            </h1>
            <span className="text-[10px] text-gray-500 font-mono tracking-wider uppercase block">
              Operations Control
            </span>
          </div>
        </div>
        <nav className="flex items-center gap-4">
          <ThemeToggle />
          <Badge
            variant="outline"
            className="border-indigo-500/20 text-indigo-400 bg-indigo-500/5 text-[10px] font-mono px-2 py-0.5"
          >
            Admin Mode
          </Badge>
        </nav>
      </header>

      {/* Main Content Layout */}
      <main className="flex-1 max-w-7xl w-full mx-auto p-6 space-y-6 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />
        <div className="absolute bottom-[-10%] right-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px] pointer-events-none" />

        <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-6">
          <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border-b border-white/5 pb-2">
            <nav className="flex">
              <TabsList className="bg-white/5 border border-white/10 p-1">
                <TabsTrigger
                  value="overview"
                  className="data-[state=active]:bg-indigo-600 data-[state=active]:text-white font-medium text-xs py-1.5 px-3"
                >
                  <Activity size={14} className="mr-1.5" />
                  Overview
                </TabsTrigger>
                <TabsTrigger
                  value="assessments"
                  className="data-[state=active]:bg-indigo-600 data-[state=active]:text-white font-medium text-xs py-1.5 px-3"
                >
                  <BookOpen size={14} className="mr-1.5" />
                  Assessments
                </TabsTrigger>
                <TabsTrigger
                  value="scorer"
                  className="data-[state=active]:bg-indigo-600 data-[state=active]:text-white font-medium text-xs py-1.5 px-3"
                >
                  <Cpu size={14} className="mr-1.5" />
                  Scoring Console
                </TabsTrigger>
                <TabsTrigger
                  value="candidates"
                  className="data-[state=active]:bg-indigo-600 data-[state=active]:text-white font-medium text-xs py-1.5 px-3"
                >
                  <Award size={14} className="mr-1.5" />
                  Candidate Profile
                </TabsTrigger>
              </TabsList>
            </nav>
            <div className="text-xs text-gray-500 font-mono">
              Cluster Port: <span className="text-indigo-400">8080</span>
            </div>
          </div>

          {/* OVERVIEW PANEL */}
          <TabsContent value="overview" className="space-y-6 outline-none">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardContent className="p-5 flex items-center justify-between">
                  <div>
                    <h3 className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                      Total Assessments
                    </h3>
                    <p className="text-3xl font-display font-extrabold text-indigo-400 mt-1">
                      {statsAssessmentsCount}
                    </p>
                  </div>
                  <div className="p-3 bg-indigo-500/10 rounded-lg text-indigo-400 shrink-0">
                    <BookOpen size={24} />
                  </div>
                </CardContent>
              </Card>

              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardContent className="p-5 flex items-center justify-between">
                  <div>
                    <h3 className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                      Active Evaluator
                    </h3>
                    <p className="text-sm font-bold text-gray-200 mt-2">NATS Scoring Worker</p>
                    <span className="text-[10px] text-emerald-400 font-mono flex items-center gap-1 mt-1">
                      <span className="h-1.5 w-1.5 rounded-full bg-emerald-500 animate-pulse" />
                      Listening to assessment.submitted
                    </span>
                  </div>
                  <div className="p-3 bg-emerald-500/10 rounded-lg text-emerald-400 shrink-0">
                    <Zap size={24} />
                  </div>
                </CardContent>
              </Card>

              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardContent className="p-5 flex items-center justify-between">
                  <div>
                    <h3 className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                      Telemetry Status
                    </h3>
                    <p className="text-sm font-bold text-gray-200 mt-2">OTel Instrumented</p>
                    <span className="text-[10px] text-gray-400 font-mono flex items-center gap-1 mt-1">
                      Traces on Jaeger / Tempo
                    </span>
                  </div>
                  <div className="p-3 bg-gray-500/10 rounded-lg text-gray-400 shrink-0">
                    <Database size={24} />
                  </div>
                </CardContent>
              </Card>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardHeader className="p-6 pb-2 space-y-1">
                  <CardTitle className="text-sm font-bold text-white flex items-center gap-2">
                    <Activity className="text-indigo-400" size={16} /> Microservice Status Mappings
                  </CardTitle>
                  <CardDescription className="text-xs text-gray-400">
                    Verify connectivity status of the ConnectRPC API endpoints mapped on the ingress
                    controller.
                  </CardDescription>
                </CardHeader>
                <CardContent className="p-6 pt-0">
                  <ul className="space-y-3">
                    <li className="flex justify-between items-center py-2 border-b border-white/5">
                      <span className="text-xs text-gray-300">Identity Service</span>
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                        Port 8081 · OK
                      </Badge>
                    </li>
                    <li className="flex justify-between items-center py-2 border-b border-white/5">
                      <span className="text-xs text-gray-300">Candidate Service</span>
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                        Port 8082 · OK
                      </Badge>
                    </li>
                    <li className="flex justify-between items-center py-2 border-b border-white/5">
                      <span className="text-xs text-gray-300">Assessment Service</span>
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                        Port 8083 · OK
                      </Badge>
                    </li>
                    <li className="flex justify-between items-center py-2 border-b border-white/5">
                      <span className="text-xs text-gray-300">Scoring Service</span>
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                        Port 8084 · OK
                      </Badge>
                    </li>
                    <li className="flex justify-between items-center py-2 border-b border-white/5">
                      <span className="text-xs text-gray-300">Recruiter Service</span>
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                        Port 8085 · OK
                      </Badge>
                    </li>
                    <li className="flex justify-between items-center py-2">
                      <span className="text-xs text-gray-300">Notification Service</span>
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                        Port 8086 · OK
                      </Badge>
                    </li>
                  </ul>
                </CardContent>
              </Card>

              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardHeader className="p-6 pb-2">
                  <CardTitle className="text-sm font-bold text-white flex items-center gap-2">
                    <Cpu className="text-indigo-400" size={16} /> Administrative Pipeline Controls
                  </CardTitle>
                </CardHeader>
                <CardContent className="p-6 pt-0 space-y-3 text-xs text-gray-300">
                  <p>
                    This Operations Control center allows administrators to debug platform state and
                    bypass NATS asynchronous event triggers:
                  </p>
                  <ul className="list-disc pl-5 space-y-2 text-[11px] text-gray-400">
                    <li>
                      Use the <strong>Assessments Catalog</strong> tab to inspect available tasks
                      and attached reference logs or database schemas.
                    </li>
                    <li>
                      Use the <strong>Scoring Console</strong> to fetch submissions directly from
                      the <code>assessment-service</code> database, examine answers, and trigger
                      immediate evaluation overrides on the <code>scoring-service</code>.
                    </li>
                    <li>
                      Use the <strong>Candidate Profile</strong> tool to inspect aggregated
                      capabilities calculated across multiple completed submissions.
                    </li>
                  </ul>
                  <div className="pt-4 flex gap-3">
                    <Button
                      size="sm"
                      className="bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-xs"
                      onClick={() => setActiveTab("scorer")}
                    >
                      Open Scoring Console
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      className="border-white/10 text-gray-300 text-xs"
                      onClick={() => setActiveTab("assessments")}
                    >
                      Inspect Catalog
                    </Button>
                  </div>
                </CardContent>
              </Card>
            </div>
          </TabsContent>

          {/* CATALOG PANEL */}
          <TabsContent
            value="assessments"
            className="grid grid-cols-1 lg:grid-cols-3 gap-6 outline-none"
          >
            {/* Catalog Sidebar */}
            <aside className="lg:col-span-1">
              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardHeader className="p-6 pb-2 flex flex-row items-center justify-between space-y-0">
                  <div>
                    <CardTitle className="text-sm font-bold text-white flex items-center gap-2">
                      <BookOpen className="text-indigo-400" size={16} /> Catalog Blueprints
                    </CardTitle>
                    <CardDescription className="text-[10px] text-gray-400 mt-1">
                      Select a blueprint to inspect details.
                    </CardDescription>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => refetchAssessments()}
                    className="border-white/10 text-gray-400 h-8 w-8 p-0"
                  >
                    <RefreshCw size={14} />
                  </Button>
                </CardHeader>
                <CardContent className="p-6 pt-0">
                  <ul className="flex flex-col gap-2">
                    {loadingAssessments ? (
                      <li className="space-y-2">
                        <Skeleton className="h-10 w-full animate-pulse" />
                        <Skeleton className="h-10 w-full animate-pulse" />
                      </li>
                    ) : assessmentsData?.assessments && assessmentsData.assessments.length > 0 ? (
                      assessmentsData.assessments.map((a) => (
                        <li key={a.id}>
                          <button
                            type="button"
                            onClick={() => setSelectedAssessmentId(a.id)}
                            className={`w-full text-left p-3 border rounded-lg transition-all block ${
                              selectedAssessmentId === a.id
                                ? "bg-indigo-600/10 border-indigo-500 text-white"
                                : "bg-white/5 border-white/5 text-gray-300 hover:bg-white/10"
                            }`}
                          >
                            <div className="flex items-center justify-between mb-1">
                              <span className="text-[10px] font-mono text-gray-400">
                                ID: {a.id.slice(0, 8)}
                              </span>
                              <Badge
                                variant="outline"
                                className="border-white/10 text-gray-300 text-[9px] py-0"
                              >
                                Diff: {a.difficulty}/10
                              </Badge>
                            </div>
                            <h4 className="text-xs font-bold font-display truncate">{a.title}</h4>
                          </button>
                        </li>
                      ))
                    ) : (
                      <li>
                        <p className="text-xs text-gray-400 text-center py-6">
                          No assessments seeded in database.
                        </p>
                      </li>
                    )}
                  </ul>
                </CardContent>
              </Card>
            </aside>

            {/* Assessment Details View */}
            <section className="lg:col-span-2">
              {selectedAssessmentId ? (
                loadingSelectedAssessment ? (
                  <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                    <CardContent className="p-6 space-y-4">
                      <Skeleton className="h-8 w-1/3 animate-pulse" />
                      <Skeleton className="h-20 w-full animate-pulse" />
                    </CardContent>
                  </Card>
                ) : selectedAssessmentData?.assessment ? (
                  <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                    <CardHeader className="p-6 pb-4 space-y-2">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <CardTitle className="text-lg font-bold font-display text-white">
                          {selectedAssessmentData.assessment.title}
                        </CardTitle>
                        <Badge className="bg-indigo-600 text-white font-semibold text-xs">
                          {CATEGORY_LABELS[selectedAssessmentData.assessment.category] || "General"}
                        </Badge>
                      </div>
                      <CardDescription className="text-xs text-gray-400 leading-relaxed">
                        {selectedAssessmentData.assessment.description}
                      </CardDescription>
                      <div className="flex items-center gap-4 text-xs font-mono text-gray-500 pt-2">
                        <span>
                          Duration: {selectedAssessmentData.assessment.durationMinutes} mins
                        </span>
                        <span>•</span>
                        <span>
                          Difficulty Rating: {selectedAssessmentData.assessment.difficulty}/10
                        </span>
                      </div>
                    </CardHeader>

                    <CardContent className="p-6 pt-0 space-y-6">
                      <Separator className="bg-white/5" />

                      {/* Measured Capability Dimensions */}
                      <div className="space-y-2">
                        <h3 className="text-xs font-bold text-gray-200 uppercase tracking-wider">
                          Capability Dimensions
                        </h3>
                        <ul className="flex flex-wrap gap-2">
                          {selectedAssessmentData.assessment.capabilityDimensions.map((dim) => (
                            <li key={dim}>
                              <Badge
                                variant="outline"
                                className="border-white/10 text-indigo-400 bg-indigo-500/5 text-[10px]"
                              >
                                {DIMENSION_LABELS[dim] || "Unknown Dimension"}
                              </Badge>
                            </li>
                          ))}
                        </ul>
                      </div>

                      {/* Tasks Blueprint */}
                      <div className="space-y-3">
                        <h3 className="text-xs font-bold text-gray-200 uppercase tracking-wider">
                          Tasks Blueprint
                        </h3>
                        <ul className="space-y-3">
                          {selectedAssessmentData.assessment.tasks &&
                          selectedAssessmentData.assessment.tasks.length > 0 ? (
                            selectedAssessmentData.assessment.tasks.map((task) => (
                              <li
                                key={task.id}
                                className="p-3 bg-white/5 border border-white/5 rounded-lg space-y-2 text-xs"
                              >
                                <header className="flex items-center justify-between">
                                  <span className="font-semibold text-gray-300">
                                    Task {task.order}
                                  </span>
                                  <Badge
                                    variant="outline"
                                    className="border-white/10 text-gray-400 text-[9px] py-0"
                                  >
                                    Format:{" "}
                                    {SUBMISSION_TYPE_LABELS[task.submissionType] || "Plain Text"}
                                  </Badge>
                                </header>
                                <p className="text-gray-400 font-mono leading-relaxed">
                                  {task.description}
                                </p>
                              </li>
                            ))
                          ) : (
                            <li>
                              <p className="text-xs text-gray-400 text-center">
                                No tasks attached to this blueprint.
                              </p>
                            </li>
                          )}
                        </ul>
                      </div>

                      {/* Reference Resources */}
                      <div className="space-y-3">
                        <h3 className="text-xs font-bold text-gray-200 uppercase tracking-wider">
                          Reference Materials
                        </h3>
                        <ul className="space-y-3">
                          {selectedAssessmentData.assessment.resources &&
                          selectedAssessmentData.assessment.resources.length > 0 ? (
                            selectedAssessmentData.assessment.resources.map((res) => (
                              <li
                                key={res.id}
                                className="p-3 bg-white/5 border border-white/5 rounded-lg space-y-2 text-xs"
                              >
                                <header className="flex items-center justify-between">
                                  <span className="font-semibold text-gray-300">{res.name}</span>
                                  <Badge className="bg-white/10 text-gray-300 border-none text-[9px] py-0">
                                    {RESOURCE_TYPE_LABELS[res.type] || "Attachment"}
                                  </Badge>
                                </header>
                                <pre className="p-2 bg-black/60 rounded border border-white/5 font-mono text-[10px] text-emerald-400 max-h-36 overflow-y-auto whitespace-pre-wrap select-all">
                                  {res.content}
                                </pre>
                              </li>
                            ))
                          ) : (
                            <li>
                              <p className="text-xs text-gray-400 text-center">
                                No resources attached to this blueprint.
                              </p>
                            </li>
                          )}
                        </ul>
                      </div>
                    </CardContent>
                  </Card>
                ) : (
                  <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                    <CardContent className="p-6">
                      <p className="text-sm text-gray-400 text-center py-12">
                        Failed to load blueprint details.
                      </p>
                    </CardContent>
                  </Card>
                )
              ) : (
                <Card className="border border-white/5 border-dashed bg-black/20 text-center text-gray-500">
                  <CardContent className="p-12">
                    <BookOpen size={32} className="mx-auto mb-2 opacity-50" />
                    Select an assessment blueprint from the catalog to inspect tasks and materials.
                  </CardContent>
                </Card>
              )}
            </section>
          </TabsContent>

          {/* SCORING CONSOLE PANEL */}
          <TabsContent
            value="scorer"
            className="grid grid-cols-1 lg:grid-cols-3 gap-6 outline-none"
          >
            {/* Search and Trigger Actions sidebar */}
            <aside className="lg:col-span-1 space-y-6">
              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardHeader className="p-6 pb-2 space-y-1">
                  <CardTitle className="text-sm font-bold text-white flex items-center gap-2">
                    <Search className="text-indigo-400" size={16} /> Lookup Submission
                  </CardTitle>
                  <CardDescription className="text-xs text-gray-400">
                    Query database for submission records.
                  </CardDescription>
                </CardHeader>
                <CardContent className="p-6 pt-0">
                  <form onSubmit={handleSubmitSubmission(onSearchSubmission)} className="space-y-4">
                    <div className="space-y-2">
                      <Label htmlFor="subId" className="text-gray-300 text-xs">
                        Submission ID (UUID)
                      </Label>
                      <Input
                        id="subId"
                        placeholder="e.g. 550e8400-e29b-41d4-a716-446655440000"
                        className="bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-indigo-500 text-xs"
                        {...registerSubmission("id")}
                      />
                      {submissionErrors.id && (
                        <p className="text-[10px] text-red-400 font-mono mt-1">
                          {submissionErrors.id.message}
                        </p>
                      )}
                    </div>
                    <Button
                      type="submit"
                      className="w-full bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-xs"
                    >
                      Fetch Submission Record
                    </Button>
                  </form>
                </CardContent>
              </Card>

              {submissionQueryId && submissionData?.submission && (
                <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                  <CardHeader className="p-6 pb-2 space-y-1">
                    <CardTitle className="text-sm font-bold text-white flex items-center gap-2">
                      <Cpu className="text-indigo-400" size={16} /> Scoring Override
                    </CardTitle>
                    <CardDescription className="text-xs text-gray-400">
                      Trigger evaluation pipeline manually.
                    </CardDescription>
                  </CardHeader>
                  <CardContent className="p-6 pt-0">
                    <div className="space-y-4">
                      <div className="flex items-center space-x-2">
                        <input
                          id="forceEval"
                          type="checkbox"
                          checked={forceEvaluation}
                          onChange={(e) => setForceEvaluation(e.target.checked)}
                          className="rounded border-white/10 bg-black/50 text-indigo-600 focus:ring-indigo-500 h-4 w-4"
                        />
                        <Label htmlFor="forceEval" className="text-gray-300 text-xs cursor-pointer">
                          Force Evaluation (Overwrite Scores)
                        </Label>
                      </div>
                      <Button
                        onClick={() => triggerEvaluationMutation.mutate(submissionQueryId)}
                        disabled={triggerEvaluationMutation.isPending}
                        className="w-full bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-xs flex items-center justify-center gap-1.5"
                      >
                        {triggerEvaluationMutation.isPending ? (
                          <>
                            <RotateCw size={14} className="animate-spin" />
                            Triggering...
                          </>
                        ) : (
                          <>
                            <Play size={14} />
                            Trigger Evaluation Now
                          </>
                        )}
                      </Button>
                      {triggerEvaluationMutation.isSuccess && (
                        <p className="text-[10px] text-emerald-400 text-center font-mono">
                          Scoring triggered! Record ID: {triggerEvaluationMutation.data?.scoreId}
                        </p>
                      )}
                    </div>
                  </CardContent>
                </Card>
              )}
            </aside>

            {/* Results pane */}
            <section className="lg:col-span-2">
              {submissionQueryId ? (
                loadingSubmission ? (
                  <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                    <CardContent className="p-6 space-y-4">
                      <Skeleton className="h-6 w-1/4 animate-pulse" />
                      <Skeleton className="h-24 w-full animate-pulse" />
                    </CardContent>
                  </Card>
                ) : submissionData?.submission ? (
                  <div className="space-y-6">
                    <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                      <CardHeader className="p-6 pb-2 flex flex-wrap items-center justify-between gap-2 border-b border-white/5">
                        <div>
                          <span className="text-[10px] font-mono text-gray-500 uppercase block">
                            Submission ID
                          </span>
                          <span className="text-xs font-bold font-mono text-white select-all">
                            {submissionData.submission.id}
                          </span>
                        </div>
                        <Badge
                          variant="outline"
                          className={`py-1 px-3 text-xs ${SUBMISSION_STATUS_COLORS[submissionData.submission.status]}`}
                        >
                          {SUBMISSION_STATUS_LABELS[submissionData.submission.status] || "Unknown"}
                        </Badge>
                      </CardHeader>

                      <CardContent className="p-6 pt-4">
                        <ul className="grid grid-cols-2 gap-4 text-xs font-mono text-gray-400">
                          <li>
                            <span className="text-[10px] text-gray-500 block">Candidate ID</span>
                            <span className="text-gray-200 select-all">
                              {submissionData.submission.candidateId}
                            </span>
                          </li>
                          <li>
                            <span className="text-[10px] text-gray-500 block">Assessment ID</span>
                            <span className="text-gray-200 select-all">
                              {submissionData.submission.assessmentId}
                            </span>
                          </li>
                          <li>
                            <span className="text-[10px] text-gray-500 block">Started At</span>
                            <span>
                              {submissionData.submission.startedAt
                                ? new Date(
                                    Number(submissionData.submission.startedAt.seconds) * 1000,
                                  ).toLocaleString()
                                : "—"}
                            </span>
                          </li>
                          <li>
                            <span className="text-[10px] text-gray-500 block">Submitted At</span>
                            <span>
                              {submissionData.submission.submittedAt
                                ? new Date(
                                    Number(submissionData.submission.submittedAt.seconds) * 1000,
                                  ).toLocaleString()
                                : "—"}
                            </span>
                          </li>
                        </ul>
                      </CardContent>
                    </Card>

                    {/* Task Submissions (Answers) */}
                    <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                      <CardHeader className="p-6 pb-2">
                        <CardTitle className="text-xs font-bold text-white flex items-center gap-2 uppercase tracking-wider">
                          <Eye size={14} className="text-indigo-400" /> Candidate Responses
                        </CardTitle>
                      </CardHeader>
                      <CardContent className="p-6 pt-0">
                        <ul className="space-y-4">
                          {submissionData.submission.taskSubmissions &&
                          submissionData.submission.taskSubmissions.length > 0 ? (
                            submissionData.submission.taskSubmissions.map((ts, idx) => (
                              <li
                                key={ts.taskId}
                                className="space-y-2 border-b border-white/5 pb-4 last:border-0 last:pb-0"
                              >
                                <header className="flex items-center justify-between text-xs">
                                  <span className="font-semibold text-gray-300">
                                    Task {idx + 1}
                                  </span>
                                  <Badge className="bg-white/5 border border-white/10 text-gray-400 text-[9px] py-0 font-mono">
                                    Format: {SUBMISSION_TYPE_LABELS[ts.submissionType] || "Text"}
                                  </Badge>
                                </header>
                                <pre className="p-3 bg-black/60 rounded border border-white/5 font-mono text-[11px] text-gray-300 overflow-x-auto max-h-48 whitespace-pre-wrap select-all">
                                  {ts.content}
                                </pre>
                              </li>
                            ))
                          ) : (
                            <li>
                              <p className="text-xs text-gray-400 text-center py-4">
                                No task responses recorded for this attempt.
                              </p>
                            </li>
                          )}
                        </ul>
                      </CardContent>
                    </Card>

                    {/* Evaluation & Scoring Results */}
                    <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                      <CardHeader className="p-6 pb-2">
                        <CardTitle className="text-xs font-bold text-white flex items-center gap-2 uppercase tracking-wider">
                          <Award size={14} className="text-indigo-400" /> Evaluator Scores
                        </CardTitle>
                      </CardHeader>
                      <CardContent className="p-6 pt-0">
                        <div className="space-y-6">
                          {loadingSubmissionScore ? (
                            <div className="space-y-2">
                              <Skeleton className="h-6 w-full animate-pulse" />
                              <Skeleton className="h-6 w-full animate-pulse" />
                            </div>
                          ) : submissionScoreData?.score ? (
                            <div className="space-y-6">
                              {/* Score card summary */}
                              <div className="flex flex-wrap items-center justify-between gap-4 p-4 bg-white/5 border border-white/10 rounded-lg">
                                <div className="space-y-1">
                                  <p className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                                    AI Scoring Status
                                  </p>
                                  <div className="flex items-center gap-2">
                                    <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                                      {EVALUATION_STATUS_LABELS[submissionScoreData.score.status] ||
                                        "Completed"}
                                    </Badge>
                                    <span className="text-[11px] text-gray-400 font-mono">
                                      {submissionScoreData.score.llmProvider} (
                                      {submissionScoreData.score.llmModel})
                                    </span>
                                  </div>
                                </div>
                                <div className="text-right">
                                  <p className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                                    Overall Score
                                  </p>
                                  <p className="text-xl font-display font-extrabold text-indigo-400">
                                    {submissionScoreData.score.overallScore}/100
                                  </p>
                                </div>
                              </div>

                              {/* Dimension scores list */}
                              <div className="space-y-4">
                                <h4 className="text-xs font-bold text-gray-200 uppercase tracking-wide">
                                  Dimension Details
                                </h4>
                                <ul className="space-y-4 divide-y divide-white/5">
                                  {submissionScoreData.score.dimensionScores &&
                                  submissionScoreData.score.dimensionScores.length > 0 ? (
                                    submissionScoreData.score.dimensionScores.map((ds) => (
                                      <li key={ds.dimension} className="space-y-2 pt-4 first:pt-0">
                                        <header className="flex items-center justify-between text-xs">
                                          <span className="font-semibold text-gray-200">
                                            {DIMENSION_LABELS[ds.dimension] || "Unknown Dimension"}
                                          </span>
                                          <div className="font-mono text-indigo-400 font-bold">
                                            Score: {ds.score}/100{" "}
                                            <span className="text-[10px] text-gray-500 font-normal">
                                              (w: {ds.weight})
                                            </span>
                                          </div>
                                        </header>
                                        {ds.reasoning && (
                                          <div className="p-3 bg-black/40 border border-white/5 rounded text-[11px] text-gray-400 leading-relaxed font-mono">
                                            <strong className="text-gray-300 block mb-1">
                                              AI Reasoning:
                                            </strong>
                                            {ds.reasoning}
                                          </div>
                                        )}
                                      </li>
                                    ))
                                  ) : (
                                    <li>
                                      <p className="text-xs text-gray-400 text-center py-4">
                                        No dimension score breakdown available.
                                      </p>
                                    </li>
                                  )}
                                </ul>
                              </div>
                            </div>
                          ) : (
                            <p className="text-xs text-gray-400 text-center py-6">
                              No evaluation record found for this submission yet. Click "Trigger
                              Evaluation Now" to score.
                            </p>
                          )}
                        </div>
                      </CardContent>
                    </Card>
                  </div>
                ) : (
                  <Card className="border border-white/5 border-dashed bg-black/20 text-center text-gray-500">
                    <CardContent className="p-12">
                      Record not found. Ensure ID is copied correctly.
                    </CardContent>
                  </Card>
                )
              ) : (
                <Card className="border border-white/5 border-dashed bg-black/20 text-center text-gray-500">
                  <CardContent className="p-12">
                    <Cpu size={32} className="mx-auto mb-2 opacity-50" />
                    Enter a Submission ID on the left console to examine answers, scores, and
                    trigger override actions.
                  </CardContent>
                </Card>
              )}
            </section>
          </TabsContent>

          {/* CANDIDATES PROFILE PANEL */}
          <TabsContent
            value="candidates"
            className="grid grid-cols-1 lg:grid-cols-3 gap-6 outline-none"
          >
            {/* Search sidebar */}
            <aside className="lg:col-span-1">
              <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                <CardHeader className="p-6 pb-2 space-y-1">
                  <CardTitle className="text-sm font-bold text-white flex items-center gap-2">
                    <Search className="text-indigo-400" size={16} /> Lookup Candidate
                  </CardTitle>
                  <CardDescription className="text-xs text-gray-400">
                    Query candidate capability profiles.
                  </CardDescription>
                </CardHeader>
                <CardContent className="p-6 pt-0">
                  <form onSubmit={handleSubmitCandidate(onSearchCandidate)} className="space-y-4">
                    <div className="space-y-2">
                      <Label htmlFor="candId" className="text-gray-300 text-xs">
                        Candidate ID (UUID)
                      </Label>
                      <Input
                        id="candId"
                        placeholder="e.g. 111e8400-e29b-41d4-a716-446655440000"
                        className="bg-black/50 border-white/10 text-white placeholder-gray-500 focus:border-indigo-500 text-xs"
                        {...registerCandidate("id")}
                      />
                      {candidateErrors.id && (
                        <p className="text-[10px] text-red-400 font-mono mt-1">
                          {candidateErrors.id.message}
                        </p>
                      )}
                    </div>
                    <Button
                      type="submit"
                      className="w-full bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-xs"
                    >
                      Fetch Candidate Records
                    </Button>
                  </form>
                </CardContent>
              </Card>
            </aside>

            {/* Candidate details view */}
            <section className="lg:col-span-2">
              {candidateQueryId ? (
                loadingCandidateProfile ? (
                  <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                    <CardContent className="p-6 space-y-4">
                      <Skeleton className="h-6 w-1/4 animate-pulse" />
                      <Skeleton className="h-24 w-full animate-pulse" />
                    </CardContent>
                  </Card>
                ) : candidateProfileData?.profile ? (
                  <div className="space-y-6">
                    {/* Aggregated view */}
                    <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                      <CardHeader className="p-6 pb-2 space-y-1">
                        <CardTitle className="text-sm font-bold text-white">
                          Aggregated Capability Profile
                        </CardTitle>
                        <CardDescription className="text-[10px] text-gray-550 font-mono">
                          Candidate ID: {candidateProfileData.profile.candidateId}
                        </CardDescription>
                      </CardHeader>
                      <CardContent className="p-6 pt-2">
                        <div className="flex flex-wrap items-center justify-between gap-4 p-4 bg-white/5 border border-white/10 rounded-lg">
                          <div>
                            <p className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                              Aggregated Score
                            </p>
                            <p className="text-2xl font-display font-extrabold text-indigo-400 mt-1">
                              {candidateProfileData.profile.overallScore}/100
                            </p>
                          </div>
                          <div className="text-right">
                            <p className="text-[10px] font-mono uppercase tracking-wider text-gray-400">
                              Confidence Level
                            </p>
                            <Badge className="bg-indigo-600 text-white font-semibold mt-1">
                              {candidateProfileData.profile.overallConfidence || "High"}
                            </Badge>
                          </div>
                        </div>
                      </CardContent>
                    </Card>

                    {/* Breakdown matrix */}
                    <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                      <CardHeader className="p-6 pb-2">
                        <CardTitle className="text-xs font-bold text-white flex items-center gap-2 uppercase tracking-wider">
                          <Award className="text-indigo-400" size={14} /> Skills Matrix Breakdown
                        </CardTitle>
                      </CardHeader>
                      <CardContent className="p-6 pt-0">
                        {candidateProfileData.profile.scores &&
                        candidateProfileData.profile.scores.length > 0 ? (
                          <ul className="divide-y divide-white/5">
                            {candidateProfileData.profile.scores.map((s) => (
                              <li
                                key={s.dimension}
                                className="py-4 first:pt-0 last:pb-0 flex items-center justify-between gap-4"
                              >
                                <div className="space-y-1">
                                  <h4 className="text-xs font-semibold text-gray-200">
                                    {DIMENSION_LABELS[s.dimension] || "Unknown Dimension"}
                                  </h4>
                                  <div className="flex items-center gap-2 text-[10px] text-gray-500 font-mono">
                                    <span>Evidence Count: {s.evidenceCount}</span>
                                  </div>
                                </div>
                                <div className="flex items-center gap-3">
                                  <div className="text-right">
                                    <span className="font-mono font-extrabold text-indigo-400 text-sm">
                                      {s.score}
                                    </span>
                                    <span className="text-[10px] text-gray-500 font-mono">
                                      /100
                                    </span>
                                  </div>
                                </div>
                              </li>
                            ))}
                          </ul>
                        ) : (
                          <p className="text-xs text-gray-400 text-center py-6">
                            No capabilities evaluated yet.
                          </p>
                        )}
                      </CardContent>
                    </Card>

                    {/* Submission History Log */}
                    <Card className="border border-white/5 bg-black/40 backdrop-blur-xl">
                      <CardHeader className="p-6 pb-2 space-y-1">
                        <CardTitle className="text-xs font-bold text-white flex items-center gap-2 uppercase tracking-wider">
                          <Clock className="text-indigo-400" size={14} /> Historical Scoring Log
                        </CardTitle>
                        <CardDescription className="text-[10px] text-gray-400 mt-1">
                          Latest completed scores from the AI pipeline.
                        </CardDescription>
                      </CardHeader>
                      <CardContent className="p-6 pt-0">
                        <ul className="space-y-3">
                          {loadingCandidateScores ? (
                            <li>
                              <Skeleton className="h-10 w-full animate-pulse" />
                            </li>
                          ) : candidateScoresData?.scores &&
                            candidateScoresData.scores.length > 0 ? (
                            candidateScoresData.scores.map((cs) => (
                              <li
                                key={cs.id}
                                className="p-3 bg-white/5 border border-white/5 rounded-lg flex items-center justify-between gap-4 text-xs font-mono"
                              >
                                <div>
                                  <span className="text-gray-300 font-semibold block">
                                    Submission ID: {cs.submissionId.slice(0, 8)}...
                                  </span>
                                  <span className="text-gray-550 text-[10px] block">
                                    Evaluated:{" "}
                                    {cs.evaluatedAt
                                      ? new Date(
                                          Number(cs.evaluatedAt.seconds) * 1000,
                                        ).toLocaleString()
                                      : "—"}
                                  </span>
                                </div>
                                <Badge className="bg-indigo-600 text-white font-semibold">
                                  Score: {cs.overallScore}/100
                                </Badge>
                              </li>
                            ))
                          ) : (
                            <li>
                              <p className="text-xs text-gray-400 text-center py-6">
                                No scoring records found for this candidate.
                              </p>
                            </li>
                          )}
                        </ul>
                      </CardContent>
                    </Card>
                  </div>
                ) : (
                  <Card className="border border-white/5 border-dashed bg-black/20 text-center text-gray-500">
                    <CardContent className="p-12">
                      Record not found. Ensure ID is copied correctly.
                    </CardContent>
                  </Card>
                )
              ) : (
                <Card className="border border-white/5 border-dashed bg-black/20 text-center text-gray-500">
                  <CardContent className="p-12">
                    <Award size={32} className="mx-auto mb-2 opacity-50" />
                    Enter a Candidate ID on the left console to examine capability profiles and
                    scoring logs.
                  </CardContent>
                </Card>
              )}
            </section>
          </TabsContent>
        </Tabs>
      </main>
    </div>
  );
}
