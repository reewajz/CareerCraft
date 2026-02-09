import { AuthResponse, Resume, JobDescription, Match } from "@/types";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

class ApiClient {
  private baseUrl: string;
  private accessToken: string | null = null;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
    // Load token from localStorage on init (client-side only)
    if (typeof window !== "undefined") {
      this.accessToken = localStorage.getItem("access_token");
    }
  }

  setAccessToken(token: string | null) {
    this.accessToken = token;
    if (typeof window !== "undefined") {
      if (token) {
        localStorage.setItem("access_token", token);
      } else {
        localStorage.removeItem("access_token");
      }
    }
  }

  getAccessToken(): string | null {
    return this.accessToken;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseUrl}/api/v1${endpoint}`;
    const headers: HeadersInit = {
      ...options.headers,
    };

    // Add content-type for JSON requests (not for FormData)
    if (!(options.body instanceof FormData)) {
      (headers as Record<string, string>)["Content-Type"] = "application/json";
    }

    // Add auth header
    if (this.accessToken) {
      (headers as Record<string, string>)[
        "Authorization"
      ] = `Bearer ${this.accessToken}`;
    }

    // Add user's OpenAI key if available
    const openaiKey =
      typeof window !== "undefined"
        ? localStorage.getItem("user_openai_key")
        : null;
    if (openaiKey) {
      (headers as Record<string, string>)["X-OpenAI-Key"] = openaiKey;
    }

    const response = await fetch(url, {
      ...options,
      headers,
    });

    // Handle 401 - try to refresh token
    if (response.status === 401 && this.accessToken) {
      const refreshed = await this.refreshToken();
      if (refreshed) {
        // Retry the request
        (headers as Record<string, string>)[
          "Authorization"
        ] = `Bearer ${this.accessToken}`;
        const retryResponse = await fetch(url, { ...options, headers });
        if (!retryResponse.ok) {
          throw new Error(await this.getErrorMessage(retryResponse));
        }
        return retryResponse.json();
      }
    }

    if (!response.ok) {
      throw new Error(await this.getErrorMessage(response));
    }

    return response.json();
  }

  private async getErrorMessage(response: Response): Promise<string> {
    try {
      const data = await response.json();
      return data.error || `Request failed with status ${response.status}`;
    } catch {
      return `Request failed with status ${response.status}`;
    }
  }

  private async refreshToken(): Promise<boolean> {
    const refreshToken =
      typeof window !== "undefined"
        ? localStorage.getItem("refresh_token")
        : null;
    if (!refreshToken) {
      this.logout();
      return false;
    }

    try {
      const response = await fetch(`${this.baseUrl}/api/v1/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });

      if (!response.ok) {
        this.logout();
        return false;
      }

      const data = await response.json();
      this.setAccessToken(data.access_token);
      if (typeof window !== "undefined") {
        localStorage.setItem("refresh_token", data.refresh_token);
      }
      return true;
    } catch {
      this.logout();
      return false;
    }
  }

  logout() {
    this.accessToken = null;
    if (typeof window !== "undefined") {
      localStorage.removeItem("access_token");
      localStorage.removeItem("refresh_token");
    }
  }

  // Auth endpoints
  async register(
    email: string,
    password: string,
    name: string
  ): Promise<AuthResponse> {
    const data = await this.request<AuthResponse>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password, name }),
    });
    this.setAccessToken(data.access_token);
    if (typeof window !== "undefined") {
      localStorage.setItem("refresh_token", data.refresh_token);
    }
    return data;
  }

  async login(email: string, password: string): Promise<AuthResponse> {
    const data = await this.request<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
    this.setAccessToken(data.access_token);
    if (typeof window !== "undefined") {
      localStorage.setItem("refresh_token", data.refresh_token);
    }
    return data;
  }

  getGoogleAuthUrl(): string {
    return `${this.baseUrl}/api/v1/auth/google`;
  }

  getGitHubAuthUrl(): string {
    return `${this.baseUrl}/api/v1/auth/github`;
  }

  // User endpoints
  async getProfile(): Promise<{ user: AuthResponse["user"]; has_openai_key: boolean }> {
    return this.request("/user/profile");
  }

  async updateProfile(name: string, avatar_url?: string): Promise<{ user: AuthResponse["user"] }> {
    return this.request("/user/profile", {
      method: "PUT",
      body: JSON.stringify({ name, avatar_url }),
    });
  }

  async updateApiKey(openai_key: string): Promise<{ message: string }> {
    return this.request("/user/api-key", {
      method: "PUT",
      body: JSON.stringify({ openai_key }),
    });
  }

  // Resume endpoints
  async uploadResume(file: File): Promise<{ resume: Resume }> {
    const formData = new FormData();
    formData.append("file", file);
    return this.request("/resumes/upload", {
      method: "POST",
      body: formData,
    });
  }

  async getResumes(): Promise<{ resumes: Resume[] }> {
    return this.request("/resumes");
  }

  async getResume(id: string): Promise<{ resume: Resume }> {
    return this.request(`/resumes/${id}`);
  }

  async deleteResume(id: string): Promise<{ message: string }> {
    return this.request(`/resumes/${id}`, { method: "DELETE" });
  }

  // Job endpoints
  async createJob(
    title: string,
    company: string,
    location: string,
    description: string
  ): Promise<{ job: JobDescription }> {
    return this.request("/jobs", {
      method: "POST",
      body: JSON.stringify({ title, company, location, description }),
    });
  }

  async getJobs(): Promise<{ jobs: JobDescription[] }> {
    return this.request("/jobs");
  }

  async getJob(id: string): Promise<{ job: JobDescription }> {
    return this.request(`/jobs/${id}`);
  }

  async deleteJob(id: string): Promise<{ message: string }> {
    return this.request(`/jobs/${id}`, { method: "DELETE" });
  }

  // Match endpoints
  async createMatch(
    resume_id: string,
    job_id?: string,
    job_description?: string,
    job_title?: string,
    job_company?: string,
    job_location?: string
  ): Promise<{ match: Match; job?: JobDescription }> {
    return this.request("/matches", {
      method: "POST",
      body: JSON.stringify({
        resume_id,
        job_id,
        job_description,
        job_title,
        job_company,
        job_location,
      }),
    });
  }

  async getMatches(): Promise<{ matches: Match[] }> {
    return this.request("/matches");
  }

  async getMatch(id: string): Promise<{ match: Match }> {
    return this.request(`/matches/${id}`);
  }

  async deleteMatch(id: string): Promise<{ message: string }> {
    return this.request(`/matches/${id}`, { method: "DELETE" });
  }
}

export const api = new ApiClient(API_URL);
