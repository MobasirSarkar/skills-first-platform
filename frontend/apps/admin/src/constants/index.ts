import {
  AssessmentCategory,
  CapabilityDimension,
  EvaluationStatus,
  ResourceType,
  SubmissionStatus,
  SubmissionType,
} from "@skills-first/api";

export const CATEGORY_LABELS: Record<number, string> = {
  [AssessmentCategory.UNSPECIFIED]: "Unspecified",
  [AssessmentCategory.INCIDENT_SIMULATION]: "Incident Simulation",
  [AssessmentCategory.ARCHITECTURE_REVIEW]: "Architecture Review",
  [AssessmentCategory.CODE_REVIEW]: "Code Review",
  [AssessmentCategory.FEATURE_DESIGN]: "Feature Design",
  [AssessmentCategory.PRODUCTION_DEBUGGING]: "Production Debugging",
  [AssessmentCategory.DATABASE_OPTIMIZATION]: "Database Optimization",
  [AssessmentCategory.SECURITY_INVESTIGATION]: "Security Investigation",
  [AssessmentCategory.PERFORMANCE_INVESTIGATION]: "Performance Investigation",
  [AssessmentCategory.RELIABILITY_ENGINEERING]: "Reliability Engineering",
};

export const DIMENSION_LABELS: Record<string | number, string> = {
  [CapabilityDimension.UNSPECIFIED]: "Unspecified",
  [CapabilityDimension.PROBLEM_SOLVING]: "Problem Solving",
  [CapabilityDimension.DEBUGGING]: "Debugging",
  [CapabilityDimension.API_DESIGN]: "API Design",
  [CapabilityDimension.DATABASE_ENGINEERING]: "Database Engineering",
  [CapabilityDimension.SYSTEM_DESIGN]: "System Design",
  [CapabilityDimension.DISTRIBUTED_SYSTEMS]: "Distributed Systems",
  [CapabilityDimension.RELIABILITY_ENGINEERING]: "Reliability Engineering",
  [CapabilityDimension.SECURITY]: "Security",
  [CapabilityDimension.CODE_QUALITY]: "Code Quality",
  [CapabilityDimension.TESTING]: "Testing",
  [CapabilityDimension.COMMUNICATION]: "Communication",
  [CapabilityDimension.DELIVERY]: "Delivery",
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

export const SUBMISSION_STATUS_LABELS: Record<number, string> = {
  [SubmissionStatus.UNSPECIFIED]: "Unspecified",
  [SubmissionStatus.IN_PROGRESS]: "In Progress",
  [SubmissionStatus.SUBMITTED]: "Submitted",
  [SubmissionStatus.EVALUATING]: "Evaluating",
  [SubmissionStatus.EVALUATED]: "Evaluated",
  [SubmissionStatus.FAILED]: "Failed",
};

export const SUBMISSION_STATUS_COLORS: Record<number, string> = {
  [SubmissionStatus.UNSPECIFIED]: "border-white/10 text-gray-400 bg-white/5",
  [SubmissionStatus.IN_PROGRESS]: "border-yellow-500/30 text-yellow-400 bg-yellow-500/5",
  [SubmissionStatus.SUBMITTED]: "border-blue-500/30 text-blue-400 bg-blue-500/5",
  [SubmissionStatus.EVALUATING]:
    "border-indigo-500/30 text-indigo-400 bg-indigo-500/5 animate-pulse",
  [SubmissionStatus.EVALUATED]: "border-emerald-500/30 text-emerald-400 bg-emerald-500/5",
  [SubmissionStatus.FAILED]: "border-red-500/30 text-red-400 bg-red-500/5",
};

export const EVALUATION_STATUS_LABELS: Record<number, string> = {
  [EvaluationStatus.UNSPECIFIED]: "Unspecified",
  [EvaluationStatus.PENDING]: "Pending",
  [EvaluationStatus.EVALUATING]: "Evaluating",
  [EvaluationStatus.COMPLETED]: "Completed",
  [EvaluationStatus.FAILED]: "Failed",
};

export const SUBMISSION_TYPE_LABELS: Record<number, string> = {
  [SubmissionType.UNSPECIFIED]: "Plain Text",
  [SubmissionType.TEXT]: "Plain Text",
  [SubmissionType.MARKDOWN]: "Markdown",
  [SubmissionType.SQL]: "SQL Queries",
  [SubmissionType.CODE]: "Source Code",
  [SubmissionType.ARCHITECTURE_DOCUMENT]: "Arch Doc",
};

export const RESOURCE_TYPE_LABELS: Record<number, string> = {
  [ResourceType.UNSPECIFIED]: "General",
  [ResourceType.LOGS]: "Logs Snip",
  [ResourceType.METRICS]: "Metrics Snip",
  [ResourceType.TRACES]: "Distributed Trace",
  [ResourceType.DATABASE_SCHEMA]: "DB Schema",
  [ResourceType.SOURCE_CODE]: "Source Code",
  [ResourceType.ARCHITECTURE_DIAGRAM]: "Arch Diagram",
  [ResourceType.INCIDENT_TIMELINE]: "Timeline",
  [ResourceType.SUPPORT_TICKET]: "Support Ticket",
};
