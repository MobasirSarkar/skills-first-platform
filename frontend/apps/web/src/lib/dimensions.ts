import {
  AssessmentCategory,
  CapabilityDimension,
  ResourceType,
  SubmissionStatus,
  SubmissionType,
} from "@skills-first/api";

export const DIMENSION_LABELS: Record<CapabilityDimension, string> = {
  [CapabilityDimension.UNSPECIFIED]: "General Capability",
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
};

export const DIMENSION_DESCRIPTIONS: Record<CapabilityDimension, string> = {
  [CapabilityDimension.UNSPECIFIED]: "General software development capability.",
  [CapabilityDimension.PROBLEM_SOLVING]: "Algorithmic efficiency, optimization, and complex logic.",
  [CapabilityDimension.DEBUGGING]: "Identifying, isolating, and fixing defects in applications.",
  [CapabilityDimension.API_DESIGN]: "Crafting clear, extensible, and compliant interfaces.",
  [CapabilityDimension.DATABASE_ENGINEERING]:
    "Schema design, query optimization, indexing, and data access.",
  [CapabilityDimension.SYSTEM_DESIGN]:
    "High-level architecture, module decomposition, and decoupling.",
  [CapabilityDimension.DISTRIBUTED_SYSTEMS]:
    "Concurrency control, consistency, and multi-node coordination.",
  [CapabilityDimension.RELIABILITY_ENGINEERING]:
    "Observability, failover patterns, load management, and resilience.",
  [CapabilityDimension.SECURITY]: "Threat modeling, cryptography, and vulnerability mitigation.",
  [CapabilityDimension.CODE_QUALITY]:
    "Readability, idiomatic style, maintainability, and clean code.",
  [CapabilityDimension.TESTING]: "Test coverage, table-driven testing, and edge case validation.",
  [CapabilityDimension.COMMUNICATION]: "Documenting decisions and explaining technical trade-offs.",
  [CapabilityDimension.DELIVERY]:
    "Pragmatic shipping, milestone management, and operational readiness.",
};

export const CATEGORY_LABELS: Record<AssessmentCategory, string> = {
  [AssessmentCategory.UNSPECIFIED]: "General Simulation",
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

export const SUBMISSION_TYPE_LABELS: Record<SubmissionType, string> = {
  [SubmissionType.UNSPECIFIED]: "Plain Answer",
  [SubmissionType.TEXT]: "Short Text Response",
  [SubmissionType.MARKDOWN]: "Markdown Report",
  [SubmissionType.SQL]: "SQL Query",
  [SubmissionType.CODE]: "Code Snippet",
  [SubmissionType.ARCHITECTURE_DOCUMENT]: "Architecture Proposal",
};

export const STATUS_LABELS: Record<SubmissionStatus, string> = {
  [SubmissionStatus.UNSPECIFIED]: "Unknown",
  [SubmissionStatus.IN_PROGRESS]: "In Progress",
  [SubmissionStatus.SUBMITTED]: "Submitted",
  [SubmissionStatus.EVALUATING]: "Evaluating",
  [SubmissionStatus.EVALUATED]: "Evaluated",
  [SubmissionStatus.FAILED]: "Failed",
};

export const RESOURCE_TYPE_LABELS: Record<ResourceType, string> = {
  [ResourceType.UNSPECIFIED]: "Reference Material",
  [ResourceType.LOGS]: "System Logs",
  [ResourceType.METRICS]: "Performance Metrics",
  [ResourceType.TRACES]: "Distributed Traces",
  [ResourceType.DATABASE_SCHEMA]: "Database Schema",
  [ResourceType.SOURCE_CODE]: "Source Code",
  [ResourceType.ARCHITECTURE_DIAGRAM]: "Architecture Diagram",
  [ResourceType.INCIDENT_TIMELINE]: "Incident Timeline",
  [ResourceType.SUPPORT_TICKET]: "Customer Support Ticket",
};
