"use client";

import { cn, getScoreColor, getScoreBgColor, getScoreLabel } from "@/lib/utils";
import { Progress } from "@/components/ui/progress";

interface ScoreDisplayProps {
  score: number;
  size?: "sm" | "md" | "lg";
  showLabel?: boolean;
  className?: string;
}

export function ScoreDisplay({
  score,
  size = "md",
  showLabel = true,
  className,
}: ScoreDisplayProps) {
  const sizeClasses = {
    sm: "h-16 w-16 text-xl",
    md: "h-24 w-24 text-3xl",
    lg: "h-32 w-32 text-4xl",
  };

  return (
    <div className={cn("flex flex-col items-center gap-2", className)}>
      <div
        className={cn(
          "rounded-full flex items-center justify-center font-bold",
          sizeClasses[size],
          getScoreBgColor(score),
          getScoreColor(score)
        )}
      >
        {score}
      </div>
      {showLabel && (
        <p className={cn("font-medium", getScoreColor(score))}>
          {getScoreLabel(score)}
        </p>
      )}
    </div>
  );
}

interface ScoreBreakdownProps {
  breakdown: {
    skill_match: number;
    experience_match: number;
    education_match: number;
    semantic_match: number;
  };
}

export function ScoreBreakdown({ breakdown }: ScoreBreakdownProps) {
  const items = [
    { label: "Skills Match", value: breakdown.skill_match },
    { label: "Experience Match", value: breakdown.experience_match },
    { label: "Education Match", value: breakdown.education_match },
    { label: "Overall Fit", value: breakdown.semantic_match },
  ];

  return (
    <div className="space-y-4">
      {items.map((item) => (
        <div key={item.label} className="space-y-1">
          <div className="flex justify-between text-sm">
            <span>{item.label}</span>
            <span className={cn("font-medium", getScoreColor(item.value))}>
              {item.value}%
            </span>
          </div>
          <Progress
            value={item.value}
            className="h-2"
            indicatorClassName={cn(
              item.value >= 80 && "bg-green-500",
              item.value >= 60 && item.value < 80 && "bg-yellow-500",
              item.value >= 40 && item.value < 60 && "bg-orange-500",
              item.value < 40 && "bg-red-500"
            )}
          />
        </div>
      ))}
    </div>
  );
}
