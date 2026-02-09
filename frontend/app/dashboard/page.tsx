"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore, useDataStore } from "@/lib/store";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Textarea } from "@/components/ui/textarea";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { FileUpload } from "@/components/file-upload";
import { MatchResultDisplay } from "@/components/match-result";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Badge } from "@/components/ui/badge";
import { Loader2, Upload, FileText, Sparkles, AlertCircle } from "lucide-react";
import { Match, Resume } from "@/types";
import { formatDate, getScoreColor } from "@/lib/utils";
import Link from "next/link";

export default function DashboardPage() {
  const router = useRouter();
  const { isAuthenticated, isLoading: authLoading, hasOpenAIKey } = useAuthStore();
  const { resumes, fetchResumes } = useDataStore();

  const [selectedResume, setSelectedResume] = useState<string>("");
  const [jobDescription, setJobDescription] = useState("");
  const [jobTitle, setJobTitle] = useState("");
  const [jobCompany, setJobCompany] = useState("");
  const [isUploading, setIsUploading] = useState(false);
  const [isMatching, setIsMatching] = useState(false);
  const [matchResult, setMatchResult] = useState<Match | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!authLoading && !isAuthenticated) {
      router.push("/login");
    }
  }, [isAuthenticated, authLoading, router]);

  useEffect(() => {
    if (isAuthenticated) {
      fetchResumes();
    }
  }, [isAuthenticated, fetchResumes]);

  const handleFileUpload = async (file: File) => {
    setIsUploading(true);
    setError(null);

    try {
      const response = await api.uploadResume(file);
      await fetchResumes();
      setSelectedResume(response.resume.id);
    } catch (err: any) {
      setError(err.message || "Failed to upload resume");
    } finally {
      setIsUploading(false);
    }
  };

  const handleMatch = async () => {
    if (!selectedResume) {
      setError("Please select or upload a resume first");
      return;
    }
    if (!jobDescription || jobDescription.length < 50) {
      setError("Please enter a job description (at least 50 characters)");
      return;
    }

    setIsMatching(true);
    setError(null);
    setMatchResult(null);

    try {
      const response = await api.createMatch(
        selectedResume,
        undefined,
        jobDescription,
        jobTitle,
        jobCompany
      );
      setMatchResult(response.match);
    } catch (err: any) {
      setError(err.message || "Failed to analyze match");
    } finally {
      setIsMatching(false);
    }
  };

  if (authLoading) {
    return (
      <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin" />
      </div>
    );
  }

  if (!isAuthenticated) {
    return null;
  }

  return (
    <div className="container mx-auto px-4 py-8 max-w-6xl">
      <div className="mb-8">
        <h1 className="text-3xl font-bold mb-2">Resume Match Dashboard</h1>
        <p className="text-muted-foreground">
          Upload your resume and paste a job description to see how well you match
        </p>
      </div>

      {/* API Key Warning */}
      {!hasOpenAIKey && (
        <Card className="mb-6 border-yellow-500 bg-yellow-50 dark:bg-yellow-900/20">
          <CardContent className="py-4">
            <div className="flex items-start gap-3">
              <AlertCircle className="h-5 w-5 text-yellow-600 flex-shrink-0 mt-0.5" />
              <div>
                <p className="font-medium text-yellow-800 dark:text-yellow-200">
                  Using Free AI Tier
                </p>
                <p className="text-sm text-yellow-700 dark:text-yellow-300">
                  For better results, add your OpenAI API key in{" "}
                  <Link href="/settings" className="underline">
                    Settings
                  </Link>
                  . The free tier may have rate limits.
                </p>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      <div className="grid lg:grid-cols-2 gap-6">
        {/* Left Column - Inputs */}
        <div className="space-y-6">
          {/* Resume Section */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <FileText className="h-5 w-5" />
                Your Resume
              </CardTitle>
              <CardDescription>
                Upload a new resume or select an existing one
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <Tabs defaultValue={resumes.length > 0 ? "select" : "upload"}>
                <TabsList className="grid w-full grid-cols-2">
                  <TabsTrigger value="select" disabled={resumes.length === 0}>
                    Select Existing ({resumes.length})
                  </TabsTrigger>
                  <TabsTrigger value="upload">Upload New</TabsTrigger>
                </TabsList>
                <TabsContent value="select" className="space-y-4">
                  {resumes.length === 0 ? (
                    <p className="text-sm text-muted-foreground">
                      No resumes uploaded yet. Upload one to get started.
                    </p>
                  ) : (
                    <div className="space-y-2">
                      {resumes.map((resume) => (
                        <div
                          key={resume.id}
                          className={`p-3 border rounded-lg cursor-pointer transition-colors ${
                            selectedResume === resume.id
                              ? "border-primary bg-primary/5"
                              : "hover:border-primary/50"
                          }`}
                          onClick={() => setSelectedResume(resume.id)}
                        >
                          <div className="flex items-center justify-between">
                            <div>
                              <p className="font-medium">{resume.file_name}</p>
                              <p className="text-sm text-muted-foreground">
                                Uploaded {formatDate(resume.created_at)}
                              </p>
                            </div>
                            <Badge variant="secondary">{resume.file_type}</Badge>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </TabsContent>
                <TabsContent value="upload">
                  <FileUpload
                    onFileSelect={handleFileUpload}
                    isUploading={isUploading}
                  />
                </TabsContent>
              </Tabs>
            </CardContent>
          </Card>

          {/* Job Description Section */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Upload className="h-5 w-5" />
                Job Description
              </CardTitle>
              <CardDescription>
                Paste the job description you want to match against
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label htmlFor="jobTitle">Job Title (Optional)</Label>
                  <Input
                    id="jobTitle"
                    placeholder="e.g., Senior Software Engineer"
                    value={jobTitle}
                    onChange={(e) => setJobTitle(e.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="jobCompany">Company (Optional)</Label>
                  <Input
                    id="jobCompany"
                    placeholder="e.g., Google"
                    value={jobCompany}
                    onChange={(e) => setJobCompany(e.target.value)}
                  />
                </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="jobDescription">Job Description</Label>
                <Textarea
                  id="jobDescription"
                  placeholder="Paste the full job description here..."
                  value={jobDescription}
                  onChange={(e) => setJobDescription(e.target.value)}
                  rows={10}
                  className="resize-none"
                />
                <p className="text-xs text-muted-foreground">
                  {jobDescription.length} characters (minimum 50)
                </p>
              </div>
            </CardContent>
          </Card>

          {/* Match Button */}
          {error && (
            <p className="text-sm text-destructive">{error}</p>
          )}
          <Button
            className="w-full"
            size="lg"
            onClick={handleMatch}
            disabled={isMatching || !selectedResume || jobDescription.length < 50}
          >
            {isMatching ? (
              <>
                <Loader2 className="mr-2 h-5 w-5 animate-spin" />
                Analyzing Match...
              </>
            ) : (
              <>
                <Sparkles className="mr-2 h-5 w-5" />
                Analyze Match
              </>
            )}
          </Button>
        </div>

        {/* Right Column - Results */}
        <div>
          {matchResult ? (
            <MatchResultDisplay result={matchResult.analysis} />
          ) : (
            <Card className="h-full flex items-center justify-center min-h-[400px]">
              <CardContent className="text-center">
                <Sparkles className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
                <h3 className="text-lg font-semibold mb-2">
                  Ready to Analyze
                </h3>
                <p className="text-muted-foreground max-w-sm">
                  Upload your resume and paste a job description, then click
                  &quot;Analyze Match&quot; to see your results.
                </p>
              </CardContent>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
