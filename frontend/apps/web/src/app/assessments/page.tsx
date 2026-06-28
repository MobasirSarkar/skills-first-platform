"use client";

import { AuthGuard } from "@/components/AuthGuard";
import { Navigation } from "@/components/Navigation";
import { assessmentClient } from "@/lib/connect";
import { Badge, Button, Card, CardTitle } from "@skills-first/ui";
import { useQuery } from "@tanstack/react-query";
import { BookOpen, ChevronRight, Clock } from "lucide-react";
import Link from "next/link";
import { useState } from "react";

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
  ASSESSMENT_CATEGORY_INCIDENT_SIMULATION: "Incident Simulation",
  ASSESSMENT_CATEGORY_ARCHITECTURE_REVIEW: "Architecture Review",
  ASSESSMENT_CATEGORY_CODE_REVIEW: "Code Review",
  ASSESSMENT_CATEGORY_FEATURE_DESIGN: "Feature Design",
  ASSESSMENT_CATEGORY_PRODUCTION_DEBUGGING: "Production Debugging",
  ASSESSMENT_CATEGORY_DATABASE_OPTIMIZATION: "Database Optimization",
  ASSESSMENT_CATEGORY_SECURITY_INVESTIGATION: "Security Investigation",
  ASSESSMENT_CATEGORY_PERFORMANCE_INVESTIGATION: "Performance Investigation",
  ASSESSMENT_CATEGORY_RELIABILITY_ENGINEERING: "Reliability Engineering",
};

function AssessmentsContent() {
  const [categoryFilter, setCategoryFilter] = useState<number>(0);
  const [minDifficulty, setMinDifficulty] = useState<number>(1);
  const [maxDifficulty, setMaxDifficulty] = useState<number>(10);

  // Query assessments catalog
  const { data: assessmentsData, isLoading } = useQuery({
    queryKey: ["assessmentsList", categoryFilter, minDifficulty, maxDifficulty],
    queryFn: () =>
      assessmentClient.listAssessments({
        page: { page: 1, pageSize: 20 },
        category: categoryFilter,
        minDifficulty,
        maxDifficulty,
      }),
  });

  const assessments = assessmentsData?.assessments || [];

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col">
      <Navigation />
      <main className="flex-1 max-w-7xl w-full mx-auto p-6 space-y-8 relative">
        <div className="absolute top-[-10%] left-[-10%] h-[500px] w-[500px] rounded-full bg-indigo-600/5 blur-[120px] pointer-events-none" />

        <div>
          <h1 className="text-3xl font-bold font-display tracking-tight text-foreground">
            Simulation Catalogue
          </h1>
          <p className="text-sm text-muted-foreground">
            Select a hands-on technical scenario to test and verify your skills.
          </p>
        </div>

        {/* Filter Controls */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 p-4 bg-muted/30 border border-border rounded-lg">
          <div className="space-y-1">
            <span className="text-xs font-semibold text-muted-foreground block">Category</span>
            <select
              value={categoryFilter}
              onChange={(e) => setCategoryFilter(Number(e.target.value))}
              className="w-full bg-background border border-border text-foreground rounded-md py-1.5 px-3 text-sm focus:border-primary outline-none"
            >
              <option value={0}>All Categories</option>
              <option value={1}>Incident Simulation</option>
              <option value={2}>Architecture Review</option>
              <option value={3}>Code Review</option>
              <option value={4}>Feature Design</option>
              <option value={5}>Production Debugging</option>
              <option value={6}>Database Optimization</option>
              <option value={7}>Security Investigation</option>
              <option value={8}>Performance Investigation</option>
              <option value={9}>Reliability Engineering</option>
            </select>
          </div>

          <div className="space-y-1">
            <span className="text-xs font-semibold text-muted-foreground block">
              Min Difficulty ({minDifficulty})
            </span>
            <input
              type="range"
              min={1}
              max={10}
              value={minDifficulty}
              onChange={(e) => setMinDifficulty(Number(e.target.value))}
              className="w-full h-1 bg-muted/30 rounded-lg appearance-none cursor-pointer accent-indigo-500 mt-2"
            />
          </div>

          <div className="space-y-1">
            <span className="text-xs font-semibold text-muted-foreground block">
              Max Difficulty ({maxDifficulty})
            </span>
            <input
              type="range"
              min={1}
              max={10}
              value={maxDifficulty}
              onChange={(e) => setMaxDifficulty(Number(e.target.value))}
              className="w-full h-1 bg-muted/30 rounded-lg appearance-none cursor-pointer accent-indigo-500 mt-2"
            />
          </div>
        </div>

        {/* Catalog Grid */}
        {isLoading ? (
          <div className="text-center py-12 text-muted-foreground">Loading simulations...</div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {assessments.length > 0 ? (
              assessments.map((a) => (
                <Card
                  key={a.id}
                  className="border-border bg-card/60 backdrop-blur-xl p-6 flex flex-col justify-between hover:border-border hover:bg-accent transition-all"
                >
                  <div className="space-y-4">
                    <div className="flex items-center justify-between">
                      <Badge className="bg-indigo-500/10 text-indigo-400 border border-indigo-500/20 text-xs">
                        {categories[a.category] || "Scenario"}
                      </Badge>
                      <Badge
                        variant="outline"
                        className="border-border text-muted-foreground text-xs"
                      >
                        Diff: {a.difficulty}/10
                      </Badge>
                    </div>

                    <div className="space-y-2">
                      <CardTitle className="text-lg font-bold text-foreground font-display">
                        {a.title}
                      </CardTitle>
                      <p className="text-sm text-muted-foreground line-clamp-3 leading-relaxed">
                        {a.description}
                      </p>
                    </div>

                    <div className="flex items-center gap-4 text-xs text-gray-500 font-mono">
                      <div className="flex items-center gap-1">
                        <Clock size={14} />
                        <span>{a.durationMinutes} mins</span>
                      </div>
                      <div className="flex items-center gap-1">
                        <BookOpen size={14} />
                        <span>{a.tasks?.length || 3} tasks</span>
                      </div>
                    </div>
                  </div>

                  <Link
                    href={`/assessments/${a.id}`}
                    className="mt-6"
                    data-testid="assessment-card-link"
                  >
                    <Button className="w-full bg-indigo-600 hover:bg-indigo-500 text-white font-semibold flex items-center justify-center gap-1">
                      Explore Simulation
                      <ChevronRight size={16} />
                    </Button>
                  </Link>
                </Card>
              ))
            ) : (
              <div className="text-center py-12 text-muted-foreground col-span-full">
                No simulations found matching the filter criteria.
              </div>
            )}
          </div>
        )}
      </main>
    </div>
  );
}

export default function AssessmentsPage() {
  return (
    <AuthGuard>
      <AssessmentsContent />
    </AuthGuard>
  );
}
