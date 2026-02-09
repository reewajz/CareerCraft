"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/lib/store";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { Badge } from "@/components/ui/badge";
import { Loader2, Key, User, Shield, Check } from "lucide-react";

export default function SettingsPage() {
  const router = useRouter();
  const { user, isAuthenticated, isLoading: authLoading, hasOpenAIKey, setHasOpenAIKey } = useAuthStore();

  const [name, setName] = useState("");
  const [openaiKey, setOpenaiKey] = useState("");
  const [isUpdatingProfile, setIsUpdatingProfile] = useState(false);
  const [isUpdatingKey, setIsUpdatingKey] = useState(false);
  const [profileSuccess, setProfileSuccess] = useState(false);
  const [keySuccess, setKeySuccess] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!authLoading && !isAuthenticated) {
      router.push("/login");
    }
  }, [isAuthenticated, authLoading, router]);

  useEffect(() => {
    if (user) {
      setName(user.name);
    }
  }, [user]);

  const handleUpdateProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsUpdatingProfile(true);
    setError(null);
    setProfileSuccess(false);

    try {
      await api.updateProfile(name);
      setProfileSuccess(true);
      setTimeout(() => setProfileSuccess(false), 3000);
    } catch (err: any) {
      setError(err.message || "Failed to update profile");
    } finally {
      setIsUpdatingProfile(false);
    }
  };

  const handleUpdateApiKey = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!openaiKey) return;

    setIsUpdatingKey(true);
    setError(null);
    setKeySuccess(false);

    try {
      await api.updateApiKey(openaiKey);
      setHasOpenAIKey(true);
      setKeySuccess(true);
      setOpenaiKey("");
      // Also store locally for immediate use
      localStorage.setItem("user_openai_key", openaiKey);
      setTimeout(() => setKeySuccess(false), 3000);
    } catch (err: any) {
      setError(err.message || "Failed to update API key");
    } finally {
      setIsUpdatingKey(false);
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
    <div className="container mx-auto px-4 py-8 max-w-2xl">
      <div className="mb-8">
        <h1 className="text-3xl font-bold mb-2">Settings</h1>
        <p className="text-muted-foreground">
          Manage your account settings and API keys
        </p>
      </div>

      {error && (
        <Card className="mb-6 border-destructive">
          <CardContent className="py-4">
            <p className="text-destructive">{error}</p>
          </CardContent>
        </Card>
      )}

      {/* Profile Settings */}
      <Card className="mb-6">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <User className="h-5 w-5" />
            Profile
          </CardTitle>
          <CardDescription>
            Update your personal information
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleUpdateProfile} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                type="email"
                value={user?.email || ""}
                disabled
                className="bg-muted"
              />
              <p className="text-xs text-muted-foreground">
                Email cannot be changed
              </p>
            </div>
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Your name"
              />
            </div>
            <div className="flex items-center gap-2">
              <Badge variant="secondary">{user?.provider}</Badge>
              <span className="text-sm text-muted-foreground">
                Sign-in provider
              </span>
            </div>
            <Button type="submit" disabled={isUpdatingProfile}>
              {isUpdatingProfile ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  Saving...
                </>
              ) : profileSuccess ? (
                <>
                  <Check className="mr-2 h-4 w-4" />
                  Saved!
                </>
              ) : (
                "Save Changes"
              )}
            </Button>
          </form>
        </CardContent>
      </Card>

      {/* API Key Settings */}
      <Card className="mb-6">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Key className="h-5 w-5" />
            OpenAI API Key
          </CardTitle>
          <CardDescription>
            Add your own OpenAI API key for better AI analysis. Your key is encrypted and stored securely.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="mb-4">
            <Badge variant={hasOpenAIKey ? "success" : "secondary"}>
              {hasOpenAIKey ? "API Key Configured" : "Using Free Tier"}
            </Badge>
          </div>
          <form onSubmit={handleUpdateApiKey} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="openaiKey">
                {hasOpenAIKey ? "Update API Key" : "Add API Key"}
              </Label>
              <Input
                id="openaiKey"
                type="password"
                value={openaiKey}
                onChange={(e) => setOpenaiKey(e.target.value)}
                placeholder="sk-..."
              />
              <p className="text-xs text-muted-foreground">
                Get your API key from{" "}
                <a
                  href="https://platform.openai.com/api-keys"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-primary hover:underline"
                >
                  OpenAI Platform
                </a>
              </p>
            </div>
            <Button type="submit" disabled={isUpdatingKey || !openaiKey}>
              {isUpdatingKey ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  Saving...
                </>
              ) : keySuccess ? (
                <>
                  <Check className="mr-2 h-4 w-4" />
                  Saved!
                </>
              ) : (
                hasOpenAIKey ? "Update Key" : "Save Key"
              )}
            </Button>
          </form>
        </CardContent>
      </Card>

      {/* Security Info */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Shield className="h-5 w-5" />
            Security
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="font-medium">API Key Encryption</p>
              <p className="text-sm text-muted-foreground">
                Your OpenAI key is encrypted using AES-256 before storage
              </p>
            </div>
            <Badge variant="success">Active</Badge>
          </div>
          <Separator />
          <div className="flex items-center justify-between">
            <div>
              <p className="font-medium">Data Storage</p>
              <p className="text-sm text-muted-foreground">
                Your resumes and job descriptions are stored securely
              </p>
            </div>
            <Badge variant="success">Encrypted</Badge>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
