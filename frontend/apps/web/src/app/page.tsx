"use client";

import { Button, Card, CardTitle } from "@skills-first/ui";
import { motion } from "framer-motion";
import { ArrowRight, Award, Briefcase, Cpu, ShieldAlert, UserCheck } from "lucide-react";
import Link from "next/link";

export default function HomePage() {
  return (
    <main className="relative flex min-h-screen flex-col items-center justify-center bg-background p-6 text-foreground overflow-hidden">
      {/* Background gradients */}
      <div className="absolute top-[-25%] left-[-20%] h-[700px] w-[700px] rounded-full bg-violet-600/10 blur-[130px]" />
      <div className="absolute bottom-[-25%] right-[-20%] h-[700px] w-[700px] rounded-full bg-emerald-600/10 blur-[130px]" />

      <div className="max-w-4xl w-full text-center z-10 space-y-12">
        {/* Hero section */}
        <motion.div
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
          className="space-y-4"
        >
          <span className="font-mono text-xs uppercase tracking-widest text-indigo-400 font-bold px-3 py-1 bg-indigo-500/10 border border-indigo-500/20 rounded-full">
            Autonomous Evaluation Platform
          </span>
          <h1 className="font-display text-4xl sm:text-6xl font-extrabold tracking-tight bg-gradient-to-r from-foreground via-foreground/70 to-foreground/40 bg-clip-text text-transparent leading-none">
            Skills-First Hiring
          </h1>
          <p className="max-w-2xl mx-auto text-muted-foreground text-base sm:text-lg leading-relaxed">
            Predict software engineering capability from interactive sandbox simulations, not
            credentialed resumes.
          </p>
        </motion.div>

        {/* Portals Split Grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-8 max-w-3xl mx-auto">
          {/* Candidate Card */}
          <motion.div
            initial={{ opacity: 0, x: -30 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: 0.2, duration: 0.5 }}
          >
            <Card className="h-full border border-border bg-card/60 backdrop-blur-xl hover:bg-accent/10 transition-all text-left flex flex-col justify-between p-6">
              <div className="space-y-3">
                <div className="rounded-full bg-indigo-500/10 p-3 text-indigo-400 border border-indigo-500/20 w-fit">
                  <UserCheck size={24} />
                </div>
                <CardTitle className="font-display text-xl font-bold text-foreground">
                  For Candidates
                </CardTitle>
                <p className="text-sm text-muted-foreground leading-relaxed">
                  Solve real-world incidents, code reviews, and database optimizations. Showcase
                  your capability profile.
                </p>
              </div>

              <div className="flex flex-col sm:flex-row gap-3 pt-6 mt-4 border-t border-border">
                <Link href="/register" className="flex-1">
                  <Button className="w-full bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-sm flex items-center justify-center gap-1">
                    Get Started
                    <ArrowRight size={14} />
                  </Button>
                </Link>
                <Link href="/login" className="flex-1">
                  <Button
                    variant="outline"
                    className="w-full border-border text-muted-foreground hover:text-foreground hover:bg-accent text-sm"
                  >
                    Sign In
                  </Button>
                </Link>
              </div>
            </Card>
          </motion.div>

          {/* Recruiter Card */}
          <motion.div
            initial={{ opacity: 0, x: 30 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: 0.2, duration: 0.5 }}
          >
            <Card className="h-full border border-border bg-card/60 backdrop-blur-xl hover:bg-accent/10 transition-all text-left flex flex-col justify-between p-6">
              <div className="space-y-3">
                <div className="rounded-full bg-emerald-500/10 p-3 text-emerald-400 border border-emerald-500/20 w-fit">
                  <Briefcase size={24} />
                </div>
                <CardTitle className="font-display text-xl font-bold text-foreground">
                  For Recruiters
                </CardTitle>
                <p className="text-sm text-muted-foreground leading-relaxed">
                  Filter candidates blindly based on capability profiles. Verify engineering skills
                  through calibrated simulators.
                </p>
              </div>

              <div className="pt-6 mt-4 border-t border-border">
                <Link href="/login?recruiter=true" className="w-full">
                  <Button className="w-full bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-sm flex items-center justify-center gap-1 shadow-lg shadow-emerald-600/10">
                    Recruiter Console
                    <ArrowRight size={14} />
                  </Button>
                </Link>
              </div>
            </Card>
          </motion.div>
        </div>

        {/* Feature Highlights */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-6 pt-12 border-t border-border max-w-3xl mx-auto">
          <div className="flex items-center gap-3 justify-center sm:justify-start">
            <Cpu className="text-violet-400 shrink-0" size={20} />
            <span className="text-xs text-muted-foreground text-left">LLM Evaluation Engines</span>
          </div>
          <div className="flex items-center gap-3 justify-center">
            <Award className="text-indigo-400 shrink-0" size={20} />
            <span className="text-xs text-muted-foreground text-center">
              Blinded Candidate Matching
            </span>
          </div>
          <div className="flex items-center gap-3 justify-center sm:justify-end">
            <ShieldAlert className="text-emerald-400 shrink-0" size={20} />
            <span className="text-xs text-muted-foreground text-right">
              Production Simulator Sandboxes
            </span>
          </div>
        </div>
      </div>
    </main>
  );
}
