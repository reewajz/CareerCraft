"use client";

import { MatchResult } from "@/types";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ScoreDisplay, ScoreBreakdown } from "@/components/score-display";
import { Separator } from "@/components/ui/separator";
import {
  CheckCircle,
  XCircle,
  AlertCircle,
  Lightbulb,
  Target,
  TrendingUp,
} from "lucide-react";
import { cn } from "@/lib/utils";

interface MatchResultDisplayProps {
  result: MatchResult;
}

export function MatchResultDisplay({ result }: MatchResultDisplayProps) {
  return (
    <div className="space-y-6">
      {/* Summary Section */}
      <Card>
        <CardContent className="pt-6">
          <div className="flex flex-col md:flex-row items-center gap-6">
            <ScoreDisplay score={result.overall_score} size="lg" />
            <div className="flex-1 text-center md:text-left">
              <h3 className="text-xl font-semibold mb-2">Match Analysis</h3>
              <p className="text-muted-foreground">{result.summary}</p>
              <div className="mt-4">
                <Badge
                  variant={
                    result.overall_score >= 70
                      ? "success"
                      : result.overall_score >= 50
                      ? "warning"
                      : "destructive"
                  }
                  className="text-sm"
                >
                  {result.recommendation}
                </Badge>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Score Breakdown */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Target className="h-5 w-5" />
            Score Breakdown
          </CardTitle>
        </CardHeader>
        <CardContent>
          <ScoreBreakdown breakdown={result.score_breakdown} />
        </CardContent>
      </Card>

      {/* Detailed Analysis Tabs */}
      <Tabs defaultValue="skills" className="w-full">
        <TabsList className="grid w-full grid-cols-4">
          <TabsTrigger value="skills">Skills</TabsTrigger>
          <TabsTrigger value="gaps">Gaps</TabsTrigger>
          <TabsTrigger value="strengths">Strengths</TabsTrigger>
          <TabsTrigger value="improve">Improvements</TabsTrigger>
        </TabsList>

        <TabsContent value="skills" className="space-y-4">
          {/* Matching Skills */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <CheckCircle className="h-5 w-5 text-green-600" />
                Matching Skills ({result.matching_skills.length})
              </CardTitle>
            </CardHeader>
            <CardContent>
              {result.matching_skills.length === 0 ? (
                <p className="text-muted-foreground">No matching skills identified.</p>
              ) : (
                <div className="space-y-4">
                  {result.matching_skills.map((skill, i) => (
                    <div key={i} className="border-l-4 border-green-500 pl-4 py-2">
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{skill.skill}</span>
                        <Badge
                          variant={
                            skill.match_strength === "strong"
                              ? "success"
                              : skill.match_strength === "moderate"
                              ? "warning"
                              : "secondary"
                          }
                        >
                          {skill.match_strength}
                        </Badge>
                      </div>
                      <p className="text-sm text-muted-foreground mt-1">
                        <strong>Your experience:</strong> {skill.resume_evidence}
                      </p>
                      <p className="text-sm text-muted-foreground">
                        <strong>Job needs:</strong> {skill.job_requirement}
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          {/* Missing Skills */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <XCircle className="h-5 w-5 text-red-600" />
                Missing Skills ({result.missing_skills.length})
              </CardTitle>
            </CardHeader>
            <CardContent>
              {result.missing_skills.length === 0 ? (
                <p className="text-muted-foreground">
                  Great! You have all the required skills.
                </p>
              ) : (
                <div className="space-y-4">
                  {result.missing_skills.map((skill, i) => (
                    <div
                      key={i}
                      className={cn(
                        "border-l-4 pl-4 py-2",
                        skill.importance === "critical"
                          ? "border-red-500"
                          : skill.importance === "important"
                          ? "border-orange-500"
                          : "border-yellow-500"
                      )}
                    >
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{skill.skill}</span>
                        <Badge
                          variant={
                            skill.importance === "critical"
                              ? "destructive"
                              : skill.importance === "important"
                              ? "warning"
                              : "secondary"
                          }
                        >
                          {skill.importance}
                        </Badge>
                      </div>
                      <p className="text-sm text-muted-foreground mt-1">
                        <Lightbulb className="inline h-4 w-4 mr-1" />
                        {skill.suggestion}
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="gaps">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <AlertCircle className="h-5 w-5 text-orange-600" />
                Experience Gaps
              </CardTitle>
            </CardHeader>
            <CardContent>
              {result.experience_gaps.length === 0 ? (
                <p className="text-muted-foreground">
                  No significant experience gaps identified.
                </p>
              ) : (
                <div className="space-y-4">
                  {result.experience_gaps.map((gap, i) => (
                    <div
                      key={i}
                      className={cn(
                        "border-l-4 pl-4 py-2",
                        gap.gap_severity === "major"
                          ? "border-red-500"
                          : gap.gap_severity === "minor"
                          ? "border-orange-500"
                          : "border-yellow-500"
                      )}
                    >
                      <div className="flex items-center gap-2 mb-2">
                        <span className="font-medium">{gap.requirement}</span>
                        <Badge
                          variant={
                            gap.gap_severity === "major"
                              ? "destructive"
                              : gap.gap_severity === "minor"
                              ? "warning"
                              : "secondary"
                          }
                        >
                          {gap.gap_severity} gap
                        </Badge>
                      </div>
                      <p className="text-sm text-muted-foreground">
                        <strong>Your current state:</strong> {gap.current_state}
                      </p>
                      <p className="text-sm text-muted-foreground mt-1">
                        <Lightbulb className="inline h-4 w-4 mr-1" />
                        {gap.suggestion}
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="strengths">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <TrendingUp className="h-5 w-5 text-green-600" />
                Your Strengths
              </CardTitle>
            </CardHeader>
            <CardContent>
              {result.strengths.length === 0 ? (
                <p className="text-muted-foreground">
                  Analyzing your strengths for this position...
                </p>
              ) : (
                <ul className="space-y-3">
                  {result.strengths.map((strength, i) => (
                    <li key={i} className="flex items-start gap-3">
                      <CheckCircle className="h-5 w-5 text-green-600 mt-0.5 flex-shrink-0" />
                      <span>{strength}</span>
                    </li>
                  ))}
                </ul>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="improve">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <Lightbulb className="h-5 w-5 text-yellow-600" />
                Resume Improvements
              </CardTitle>
            </CardHeader>
            <CardContent>
              {result.improvements.length === 0 ? (
                <p className="text-muted-foreground">
                  Your resume looks good for this position!
                </p>
              ) : (
                <div className="space-y-6">
                  {result.improvements.map((improvement, i) => (
                    <div key={i} className="space-y-2">
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{improvement.area}</span>
                        <Badge
                          variant={
                            improvement.impact === "high"
                              ? "destructive"
                              : improvement.impact === "medium"
                              ? "warning"
                              : "secondary"
                          }
                        >
                          {improvement.impact} impact
                        </Badge>
                      </div>
                      <p className="text-sm text-muted-foreground">
                        <strong>Issue:</strong> {improvement.current_issue}
                      </p>
                      <p className="text-sm">
                        <strong>Suggestion:</strong> {improvement.suggestion}
                      </p>
                      {improvement.example && (
                        <div className="bg-muted p-3 rounded-md mt-2">
                          <p className="text-sm font-medium mb-1">Example:</p>
                          <p className="text-sm italic">{improvement.example}</p>
                        </div>
                      )}
                      {i < result.improvements.length - 1 && (
                        <Separator className="mt-4" />
                      )}
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
