"use client";

import { Navigation } from "@/components/Navigation";
import { recruiterClient } from "@/lib/connect";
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
} from "@skills-first/ui";
import { useMutation, useQuery } from "@tanstack/react-query";
import { AlertCircle, Plus, Search, Trash } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

const dimensionOptions = [
  { value: 1, label: "Problem Solving" },
  { value: 2, label: "Debugging" },
  { value: 3, label: "API Design" },
  { value: 4, label: "Database Engineering" },
  { value: 5, label: "System Design" },
  { value: 6, label: "Distributed Systems" },
  { value: 7, label: "Reliability Engineering" },
  { value: 8, label: "Security" },
  { value: 9, label: "Code Quality" },
  { value: 10, label: "Testing" },
  { value: 11, label: "Communication" },
  { value: 12, label: "Delivery" },
];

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

interface LocalRequirement {
  dimension: number;
  minScore: number;
  required: boolean;
}

export default function RecruiterJobsPage() {
  const router = useRouter();
  const [companyId, setCompanyId] = useState<string | null>(null);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  // Form states
  const [jobTitle, setJobTitle] = useState("");
  const [jobDesc, setJobDesc] = useState("");
  const [requirements, setRequirements] = useState<LocalRequirement[]>([]);

  // Current requirement builder state
  const [reqDim, setReqDim] = useState<number>(1);
  const [reqScore, setReqScore] = useState<number>(70);
  const [reqMandatory, setReqMandatory] = useState<boolean>(true);

  useEffect(() => {
    const token = localStorage.getItem("token");
    const role = localStorage.getItem("role");
    const compId = localStorage.getItem("companyId");

    if (!token || role !== "USER_ROLE_RECRUITER") {
      router.push("/login");
    } else if (!compId) {
      router.push("/recruiter/company");
    } else {
      setCompanyId(compId);
    }
  }, [router]);

  // Query company jobs
  const {
    data: jobsData,
    isLoading: loadingJobs,
    refetch: refetchJobs,
  } = useQuery({
    queryKey: ["jobs", companyId],
    queryFn: () =>
      recruiterClient.listJobs({
        companyId: companyId || "",
        page: { page: 1, pageSize: 20 },
      }),
    enabled: !!companyId,
  });

  const createJobMutation = useMutation({
    mutationFn: async () => {
      setErrorMsg(null);
      if (!jobTitle.trim() || !jobDesc.trim()) {
        throw new Error("Job Title and Description are required.");
      }
      const resp = await recruiterClient.createJob({
        companyId: companyId || "",
        title: jobTitle,
        description: jobDesc,
        requirements: requirements.map((r) => ({
          dimension: r.dimension,
          minScore: r.minScore,
          required: r.required,
        })),
      });
      return resp;
    },
    onSuccess: () => {
      setJobTitle("");
      setJobDesc("");
      setRequirements([]);
      setShowCreateForm(false);
      refetchJobs();
    },
    onError: (err: unknown) => {
      const errorObj = err as { message?: string } | null;
      setErrorMsg(errorObj?.message || "Failed to create job posting.");
    },
  });

  const addRequirement = () => {
    // Avoid duplicates
    if (requirements.some((r) => r.dimension === reqDim)) {
      setErrorMsg("Requirement for this capability dimension already added.");
      return;
    }
    setRequirements((prev) => [
      ...prev,
      { dimension: reqDim, minScore: reqScore, required: reqMandatory },
    ]);
  };

  const removeRequirement = (dim: number) => {
    setRequirements((prev) => prev.filter((r) => r.dimension !== dim));
  };

  if (!companyId) return null;

  const jobs = jobsData?.jobs || [];

  return (
    <div className="min-h-screen bg-[#030712] text-white flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-6xl w-full mx-auto p-6 space-y-8 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-emerald-600/5 blur-[120px] pointer-events-none" />

        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold font-display tracking-tight text-white">
              Job Openings
            </h1>
            <p className="text-sm text-gray-400">
              Post roles and match candidates based on verified capabilities.
            </p>
          </div>
          <Button
            onClick={() => setShowCreateForm(!showCreateForm)}
            className="bg-emerald-600 hover:bg-emerald-500 text-white font-semibold flex items-center gap-1 shadow-lg shadow-emerald-600/10"
          >
            <Plus size={16} />
            {showCreateForm ? "Back to Openings" : "Post New Job"}
          </Button>
        </div>

        {errorMsg && (
          <div className="bg-destructive/15 border border-destructive/20 text-destructive text-sm p-3 rounded-md flex items-center gap-2">
            <AlertCircle size={16} />
            <span>{errorMsg}</span>
          </div>
        )}

        {showCreateForm ? (
          /* Create Job Form */
          <Card className="border-white/5 bg-black/40 backdrop-blur-xl p-6">
            <CardHeader className="px-0 pt-0">
              <CardTitle className="text-xl font-bold font-display text-white">
                New Job Posting
              </CardTitle>
              <CardDescription className="text-gray-400">
                Define the requirements and capabilities expected for this role.
              </CardDescription>
            </CardHeader>
            <CardContent className="px-0 pb-0 space-y-6">
              <div className="space-y-4">
                <div className="space-y-2">
                  <Label htmlFor="title" className="text-gray-300">
                    Job Title
                  </Label>
                  <Input
                    id="title"
                    placeholder="Senior Backend Engineer"
                    value={jobTitle}
                    onChange={(e) => setJobTitle(e.target.value)}
                    className="bg-black/50 border-white/10 text-white focus:border-emerald-500"
                  />
                </div>

                <div className="space-y-2">
                  <Label htmlFor="desc" className="text-gray-300">
                    Description
                  </Label>
                  <textarea
                    id="desc"
                    rows={4}
                    placeholder="Provide role description, expectations, and day-to-day work..."
                    value={jobDesc}
                    onChange={(e) => setJobDesc(e.target.value)}
                    className="w-full bg-black/50 border border-white/10 text-white rounded-md p-3 text-sm focus:border-emerald-500 outline-none"
                  />
                </div>

                {/* Capability Requirement Builder */}
                <div className="border border-white/5 p-4 rounded-lg bg-white/5 space-y-4">
                  <h4 className="text-sm font-semibold text-gray-200">
                    Add Capability Requirement
                  </h4>
                  <div className="grid grid-cols-1 sm:grid-cols-4 gap-4 items-end">
                    <div className="space-y-1">
                      <span className="text-xs text-gray-400 block">Dimension</span>
                      <select
                        value={reqDim}
                        onChange={(e) => setReqDim(Number(e.target.value))}
                        className="w-full bg-black/50 border border-white/10 text-white rounded-md py-1.5 px-3 text-sm outline-none focus:border-emerald-500"
                      >
                        {dimensionOptions.map((opt) => (
                          <option key={opt.value} value={opt.value}>
                            {opt.label}
                          </option>
                        ))}
                      </select>
                    </div>

                    <div className="space-y-1">
                      <span className="text-xs text-gray-400 block">Min Score ({reqScore})</span>
                      <input
                        type="range"
                        min={0}
                        max={100}
                        value={reqScore}
                        onChange={(e) => setReqScore(Number(e.target.value))}
                        className="w-full h-1 bg-white/10 rounded accent-emerald-500 mt-2.5"
                      />
                    </div>

                    <div className="space-y-1">
                      <span className="text-xs text-gray-400 block">Type</span>
                      <select
                        value={reqMandatory ? "true" : "false"}
                        onChange={(e) => setReqMandatory(e.target.value === "true")}
                        className="w-full bg-black/50 border border-white/10 text-white rounded-md py-1.5 px-3 text-sm outline-none focus:border-emerald-500"
                      >
                        <option value="true">Mandatory</option>
                        <option value="false">Preferred</option>
                      </select>
                    </div>

                    <Button
                      type="button"
                      onClick={addRequirement}
                      className="bg-white/10 hover:bg-white/20 text-white"
                    >
                      Add
                    </Button>
                  </div>

                  {/* Requirements List */}
                  {requirements.length > 0 && (
                    <div className="pt-4 border-t border-white/5 space-y-2">
                      <Label className="text-gray-300">
                        Current Capability Target Requirements:
                      </Label>
                      <div className="space-y-2">
                        {requirements.map((r) => (
                          <div
                            key={r.dimension}
                            className="flex items-center justify-between p-2 bg-black/35 rounded border border-white/5"
                          >
                            <div className="flex items-center gap-2">
                              <Badge
                                variant="outline"
                                className="border-emerald-500/30 text-emerald-400 font-mono"
                              >
                                {dimensionLabels[r.dimension]}
                              </Badge>
                              <span className="text-sm font-semibold text-gray-300">
                                Min Score: {r.minScore}
                              </span>
                              <span className="text-xs text-gray-500 font-mono">
                                ({r.required ? "Mandatory" : "Preferred"})
                              </span>
                            </div>
                            <Button
                              size="sm"
                              variant="ghost"
                              onClick={() => removeRequirement(r.dimension)}
                              className="text-red-400 hover:text-red-300"
                            >
                              <Trash size={14} />
                            </Button>
                          </div>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              </div>

              <Button
                onClick={() => createJobMutation.mutate()}
                disabled={createJobMutation.isPending}
                className="w-full bg-emerald-600 hover:bg-emerald-500 text-white font-semibold shadow-lg shadow-emerald-600/10"
              >
                {createJobMutation.isPending ? "Posting Opening..." : "Publish Job Posting"}
              </Button>
            </CardContent>
          </Card>
        ) : (
          /* Jobs List */
          <div className="space-y-4">
            {loadingJobs ? (
              <div className="text-center py-12 text-gray-400">Loading openings...</div>
            ) : jobs.length > 0 ? (
              jobs.map((j) => (
                <Card
                  key={j.id}
                  className="border-white/5 bg-black/40 backdrop-blur-xl p-6 flex flex-col md:flex-row md:items-center md:justify-between gap-6 hover:border-white/10 transition-all"
                >
                  <div className="space-y-3 flex-1">
                    <div className="flex items-center gap-2">
                      <Badge className="bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-xs">
                        Open
                      </Badge>
                      <span className="text-xs text-gray-500 font-mono">
                        ID: {j.id.slice(0, 8)}
                      </span>
                    </div>

                    <CardTitle className="text-xl font-bold text-white font-display">
                      {j.title}
                    </CardTitle>

                    <p className="text-sm text-gray-400 leading-relaxed line-clamp-2">
                      {j.description}
                    </p>

                    {/* Requirements tags */}
                    {j.requirements && j.requirements.length > 0 && (
                      <div className="flex flex-wrap gap-2 pt-2">
                        {j.requirements.map((req) => (
                          <Badge
                            key={req.dimension}
                            variant="outline"
                            className="border-white/10 text-gray-300 font-mono text-[10px]"
                          >
                            {dimensionLabels[req.dimension]}: {req.minScore}+
                          </Badge>
                        ))}
                      </div>
                    )}
                  </div>

                  <Link
                    href={`/recruiter/jobs/${j.id}/search`}
                    className="shrink-0 self-end md:self-center"
                  >
                    <Button className="bg-emerald-600 hover:bg-emerald-500 text-white font-semibold flex items-center gap-1.5">
                      <Search size={16} />
                      Match Candidates
                    </Button>
                  </Link>
                </Card>
              ))
            ) : (
              <div className="p-12 text-center text-gray-400 border border-dashed border-white/10 rounded-lg">
                No job postings found. Click "Post New Job" to list an opening.
              </div>
            )}
          </div>
        )}
      </main>
    </div>
  );
}
