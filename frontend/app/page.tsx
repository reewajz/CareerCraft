"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { useAuthStore } from "@/lib/store";
import {
  Target,
  Upload,
  FileText,
  Sparkles,
  CheckCircle,
  ArrowRight,
} from "lucide-react";

export default function HomePage() {
  const { isAuthenticated } = useAuthStore();

  const features = [
    {
      icon: Upload,
      title: "Upload Your Resume",
      description:
        "Simply upload your resume in PDF or DOCX format. Our AI extracts and analyzes your skills, experience, and qualifications.",
    },
    {
      icon: FileText,
      title: "Paste Job Description",
      description:
        "Copy and paste any job description you're interested in. We'll parse it to understand exactly what the employer is looking for.",
    },
    {
      icon: Sparkles,
      title: "AI-Powered Analysis",
      description:
        "Our AI compares your resume against the job requirements, identifying matches, gaps, and opportunities for improvement.",
    },
    {
      icon: Target,
      title: "Actionable Insights",
      description:
        "Get a detailed match score with specific recommendations to improve your resume for each job application.",
    },
  ];

  const benefits = [
    "Understand exactly why you match (or don't match) a job",
    "Identify missing skills and how to acquire them",
    "Get specific resume improvement suggestions",
    "Plain English explanations, no AI jargon",
    "Track multiple resumes and job applications",
    "Use your own OpenAI key or our free tier",
  ];

  return (
    <div className="flex flex-col">
      {/* Hero Section */}
      <section className="py-20 px-4 bg-gradient-to-b from-primary/5 to-background">
        <div className="container mx-auto text-center max-w-4xl">
          <h1 className="text-4xl md:text-6xl font-bold tracking-tight mb-6">
            Stop Guessing If You&apos;re
            <span className="text-primary"> Qualified</span>
          </h1>
          <p className="text-xl text-muted-foreground mb-8 max-w-2xl mx-auto">
            AI-powered resume analysis that tells you exactly how well you match
            a job and what to improve. No more wondering why you didn&apos;t get the
            interview.
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            {isAuthenticated ? (
              <Link href="/dashboard">
                <Button size="lg" className="text-lg px-8">
                  Go to Dashboard
                  <ArrowRight className="ml-2 h-5 w-5" />
                </Button>
              </Link>
            ) : (
              <>
                <Link href="/register">
                  <Button size="lg" className="text-lg px-8">
                    Get Started Free
                    <ArrowRight className="ml-2 h-5 w-5" />
                  </Button>
                </Link>
                <Link href="/login">
                  <Button size="lg" variant="outline" className="text-lg px-8">
                    Log In
                  </Button>
                </Link>
              </>
            )}
          </div>
        </div>
      </section>

      {/* How It Works */}
      <section className="py-20 px-4">
        <div className="container mx-auto max-w-6xl">
          <h2 className="text-3xl font-bold text-center mb-12">How It Works</h2>
          <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-6">
            {features.map((feature, index) => (
              <Card key={index} className="relative">
                <CardContent className="pt-6">
                  <div className="absolute -top-4 left-6 bg-primary text-primary-foreground w-8 h-8 rounded-full flex items-center justify-center font-bold">
                    {index + 1}
                  </div>
                  <feature.icon className="h-10 w-10 text-primary mb-4" />
                  <h3 className="font-semibold text-lg mb-2">{feature.title}</h3>
                  <p className="text-muted-foreground text-sm">
                    {feature.description}
                  </p>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>
      </section>

      {/* Benefits */}
      <section className="py-20 px-4 bg-muted/50">
        <div className="container mx-auto max-w-4xl">
          <h2 className="text-3xl font-bold text-center mb-12">
            Why Use ResumeMatch AI?
          </h2>
          <div className="grid sm:grid-cols-2 gap-4">
            {benefits.map((benefit, index) => (
              <div key={index} className="flex items-start gap-3">
                <CheckCircle className="h-6 w-6 text-green-600 flex-shrink-0" />
                <span>{benefit}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className="py-20 px-4">
        <div className="container mx-auto text-center max-w-2xl">
          <h2 className="text-3xl font-bold mb-4">
            Ready to Improve Your Job Applications?
          </h2>
          <p className="text-muted-foreground mb-8">
            Join thousands of job seekers who are using AI to land their dream jobs.
          </p>
          {!isAuthenticated && (
            <Link href="/register">
              <Button size="lg" className="text-lg px-8">
                Start Matching For Free
                <ArrowRight className="ml-2 h-5 w-5" />
              </Button>
            </Link>
          )}
        </div>
      </section>

      {/* Footer */}
      <footer className="py-8 px-4 border-t">
        <div className="container mx-auto text-center text-sm text-muted-foreground">
          <p>Built with Go, Next.js, and AI.</p>
        </div>
      </footer>
    </div>
  );
}
