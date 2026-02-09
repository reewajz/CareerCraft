"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore, useDataStore } from "@/lib/store";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { FileUpload } from "@/components/file-upload";
import { Badge } from "@/components/ui/badge";
import { Loader2, FileText, Trash2, ChevronDown, ChevronUp } from "lucide-react";
import { Resume } from "@/types";
import { formatDate } from "@/lib/utils";

export default function ResumesPage() {
  const router = useRouter();
  const { isAuthenticated, isLoading: authLoading } = useAuthStore();
  const { resumes, fetchResumes, addResume, removeResume } = useDataStore();
  const [isUploading, setIsUploading] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [expandedId, setExpandedId] = useState<string | null>(null);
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
      addResume(response.resume);
    } catch (err: any) {
      setError(err.message || "Failed to upload resume");
    } finally {
      setIsUploading(false);
    }
  };

  const handleDelete = async (id: string) => {
    setDeletingId(id);
    try {
      await api.deleteResume(id);
      removeResume(id);
    } catch (err: any) {
      setError(err.message || "Failed to delete resume");
    } finally {
      setDeletingId(null);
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
    <div className="container mx-auto px-4 py-8 max-w-4xl">
      <div className="mb-8">
        <h1 className="text-3xl font-bold mb-2">My Resumes</h1>
        <p className="text-muted-foreground">
          Manage your uploaded resumes
        </p>
      </div>

      {/* Upload Section */}
      <Card className="mb-8">
        <CardHeader>
          <CardTitle>Upload Resume</CardTitle>
          <CardDescription>
            Upload a new resume to use for job matching
          </CardDescription>
        </CardHeader>
        <CardContent>
          <FileUpload onFileSelect={handleFileUpload} isUploading={isUploading} />
          {error && <p className="mt-4 text-sm text-destructive">{error}</p>}
        </CardContent>
      </Card>

      {/* Resumes List */}
      <div className="space-y-4">
        <h2 className="text-xl font-semibold">
          Uploaded Resumes ({resumes.length})
        </h2>

        {resumes.length === 0 ? (
          <Card>
            <CardContent className="py-8 text-center">
              <FileText className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
              <p className="text-muted-foreground">
                No resumes uploaded yet. Upload one above to get started.
              </p>
            </CardContent>
          </Card>
        ) : (
          resumes.map((resume) => (
            <Card key={resume.id}>
              <CardContent className="py-4">
                <div className="flex items-start justify-between">
                  <div className="flex items-start gap-4">
                    <FileText className="h-10 w-10 text-primary mt-1" />
                    <div>
                      <h3 className="font-semibold">{resume.file_name}</h3>
                      <p className="text-sm text-muted-foreground">
                        Uploaded {formatDate(resume.created_at)}
                      </p>
                      <div className="flex gap-2 mt-2">
                        <Badge variant="secondary">{resume.file_type}</Badge>
                        {resume.parsed_data && (
                          <Badge variant="success">Analyzed</Badge>
                        )}
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() =>
                        setExpandedId(expandedId === resume.id ? null : resume.id)
                      }
                    >
                      {expandedId === resume.id ? (
                        <ChevronUp className="h-4 w-4" />
                      ) : (
                        <ChevronDown className="h-4 w-4" />
                      )}
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="text-destructive hover:text-destructive"
                      onClick={() => handleDelete(resume.id)}
                      disabled={deletingId === resume.id}
                    >
                      {deletingId === resume.id ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <Trash2 className="h-4 w-4" />
                      )}
                    </Button>
                  </div>
                </div>

                {/* Expanded Details */}
                {expandedId === resume.id && resume.parsed_data && (
                  <div className="mt-4 pt-4 border-t space-y-4">
                    <div>
                      <h4 className="font-medium mb-1">Extracted Information</h4>
                      <div className="grid grid-cols-2 gap-2 text-sm">
                        <div>
                          <span className="text-muted-foreground">Name:</span>{" "}
                          {resume.parsed_data.name || "Not found"}
                        </div>
                        <div>
                          <span className="text-muted-foreground">Email:</span>{" "}
                          {resume.parsed_data.email || "Not found"}
                        </div>
                        <div>
                          <span className="text-muted-foreground">Experience:</span>{" "}
                          {resume.parsed_data.total_years_experience} years
                        </div>
                        <div>
                          <span className="text-muted-foreground">Location:</span>{" "}
                          {resume.parsed_data.location || "Not found"}
                        </div>
                      </div>
                    </div>

                    {resume.parsed_data.skills.length > 0 && (
                      <div>
                        <h4 className="font-medium mb-2">Skills</h4>
                        <div className="flex flex-wrap gap-2">
                          {resume.parsed_data.skills.slice(0, 15).map((skill, i) => (
                            <Badge key={i} variant="outline">
                              {skill.name}
                            </Badge>
                          ))}
                          {resume.parsed_data.skills.length > 15 && (
                            <Badge variant="secondary">
                              +{resume.parsed_data.skills.length - 15} more
                            </Badge>
                          )}
                        </div>
                      </div>
                    )}

                    {resume.parsed_data.experience.length > 0 && (
                      <div>
                        <h4 className="font-medium mb-2">Experience</h4>
                        <div className="space-y-2">
                          {resume.parsed_data.experience.slice(0, 3).map((exp, i) => (
                            <div key={i} className="text-sm">
                              <span className="font-medium">{exp.title}</span>
                              <span className="text-muted-foreground">
                                {" "}at {exp.company}
                              </span>
                              <span className="text-muted-foreground">
                                {" "}({exp.start_date} - {exp.end_date})
                              </span>
                            </div>
                          ))}
                        </div>
                      </div>
                    )}
                  </div>
                )}
              </CardContent>
            </Card>
          ))
        )}
      </div>
    </div>
  );
}
