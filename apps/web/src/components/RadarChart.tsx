"use client";

import { DIMENSION_LABELS } from "@/lib/dimensions";
import { CapabilityDimension } from "@skills-first/api";
import { motion } from "framer-motion";

interface RadarChartProps {
  scores: Array<{
    dimension: CapabilityDimension;
    score: number;
  }>;
}

const FEATURED_DIMENSIONS = [
  CapabilityDimension.PROBLEM_SOLVING,
  CapabilityDimension.DEBUGGING,
  CapabilityDimension.API_DESIGN,
  CapabilityDimension.DATABASE_ENGINEERING,
  CapabilityDimension.SYSTEM_DESIGN,
  CapabilityDimension.CODE_QUALITY,
];

export function RadarChart({ scores }: RadarChartProps) {
  const size = 300;
  const center = size / 2;
  const radius = size * 0.35;
  const totalSides = FEATURED_DIMENSIONS.length;

  // Build points data
  const points = FEATURED_DIMENSIONS.map((dim, idx) => {
    const scoreObj = scores.find((s) => s.dimension === dim);
    const score = scoreObj ? scoreObj.score : 0;
    const angle = (idx * 2 * Math.PI) / totalSides - Math.PI / 2;

    // Normalized score projection (0 to 100 mapped to 0 to radius)
    const valRadius = (score / 100) * radius;
    const x = center + valRadius * Math.cos(angle);
    const y = center + valRadius * Math.sin(angle);

    // Label coordinates (pushed slightly further out)
    const labelRadius = radius + 28;
    const lx = center + labelRadius * Math.cos(angle);
    const ly = center + labelRadius * Math.sin(angle);

    const name = DIMENSION_LABELS[dim] || "";

    return {
      label: name.split(" ")[0] || "Dimension", // Use first word for brevity
      fullName: name,
      score,
      x,
      y,
      lx,
      ly,
      angle,
    };
  });

  // SVG path for candidate scores
  const scorePath = points.map((p) => `${p.x},${p.y}`).join(" ");

  // Grid concentric polygon lines (levels at 25, 50, 75, 100)
  const gridLevels = [25, 50, 75, 100];

  return (
    <div className="relative flex flex-col items-center justify-center">
      <svg
        width={size}
        height={size}
        className="overflow-visible"
        role="img"
        aria-labelledby="radar-chart-title"
      >
        <title id="radar-chart-title">Capability Scores Radar Chart</title>
        {/* Grids */}
        {gridLevels.map((level) => {
          const r = (level / 100) * radius;
          const gridPoints = FEATURED_DIMENSIONS.map((_, idx) => {
            const angle = (idx * 2 * Math.PI) / totalSides - Math.PI / 2;
            return `${center + r * Math.cos(angle)},${center + r * Math.sin(angle)}`;
          }).join(" ");

          return (
            <polygon
              key={`grid-level-${level}`}
              points={gridPoints}
              fill="none"
              stroke="white"
              strokeOpacity={0.06}
              strokeWidth={1}
            />
          );
        })}

        {/* Axis lines */}
        {points.map((p) => {
          const outerX = center + radius * Math.cos(p.angle);
          const outerY = center + radius * Math.sin(p.angle);
          return (
            <line
              key={`axis-${p.fullName}`}
              x1={center}
              y1={center}
              x2={outerX}
              y2={outerY}
              stroke="white"
              strokeOpacity={0.08}
              strokeWidth={1.5}
            />
          );
        })}

        {/* Glowing score area */}
        {scores.length > 0 && (
          <>
            <motion.polygon
              initial={{ scale: 0, opacity: 0 }}
              animate={{ scale: 1, opacity: 1 }}
              transition={{ duration: 0.8, ease: "easeOut" }}
              points={scorePath}
              fill="url(#radar-gradient)"
              stroke="#6366f1"
              strokeWidth={2.5}
              className="origin-center"
            />
            {/* Dots on vertices */}
            {points.map((p, idx) => (
              <motion.circle
                key={`vertex-${p.fullName}`}
                initial={{ scale: 0 }}
                animate={{ scale: 1 }}
                transition={{ delay: 0.4 + idx * 0.05 }}
                cx={p.x}
                cy={p.y}
                r={4}
                className="fill-indigo-400 stroke-indigo-900 stroke-2 origin-center"
              />
            ))}
          </>
        )}

        {/* Labels */}
        {points.map((p) => {
          let textAnchor: "middle" | "start" | "end" = "middle";
          if (Math.cos(p.angle) > 0.1) textAnchor = "start";
          else if (Math.cos(p.angle) < -0.1) textAnchor = "end";

          return (
            <g key={`label-group-${p.fullName}`}>
              <text
                x={p.lx}
                y={p.ly}
                textAnchor={textAnchor}
                className="font-mono text-[10px] font-bold fill-gray-400 select-none"
              >
                {p.label}
              </text>
              <text
                x={p.lx}
                y={p.ly + 10}
                textAnchor={textAnchor}
                className="font-mono text-[10px] font-bold fill-indigo-400 select-none"
              >
                {p.score}%
              </text>
            </g>
          );
        })}

        {/* Definitions */}
        <defs>
          <radialGradient id="radar-gradient" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#818cf8" stopOpacity={0.15} />
            <stop offset="100%" stopColor="#4f46e5" stopOpacity={0.45} />
          </radialGradient>
        </defs>
      </svg>
    </div>
  );
}
