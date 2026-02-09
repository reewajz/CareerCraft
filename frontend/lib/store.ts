import { create } from "zustand";
import { User, Resume, JobDescription, Match } from "@/types";
import { api } from "./api";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  hasOpenAIKey: boolean;
  
  setUser: (user: User | null) => void;
  setHasOpenAIKey: (hasKey: boolean) => void;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string, name: string) => Promise<void>;
  logout: () => void;
  checkAuth: () => Promise<void>;
  handleOAuthCallback: (accessToken: string, refreshToken: string) => Promise<void>;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  isAuthenticated: false,
  isLoading: true,
  hasOpenAIKey: false,

  setUser: (user) => set({ user, isAuthenticated: !!user }),
  setHasOpenAIKey: (hasKey) => set({ hasOpenAIKey: hasKey }),

  login: async (email, password) => {
    const response = await api.login(email, password);
    set({ user: response.user, isAuthenticated: true });
  },

  register: async (email, password, name) => {
    const response = await api.register(email, password, name);
    set({ user: response.user, isAuthenticated: true });
  },

  logout: () => {
    api.logout();
    set({ user: null, isAuthenticated: false, hasOpenAIKey: false });
  },

  checkAuth: async () => {
    set({ isLoading: true });
    try {
      if (!api.getAccessToken()) {
        set({ isLoading: false });
        return;
      }
      const response = await api.getProfile();
      set({ 
        user: response.user, 
        isAuthenticated: true, 
        hasOpenAIKey: response.has_openai_key,
        isLoading: false 
      });
    } catch {
      api.logout();
      set({ user: null, isAuthenticated: false, isLoading: false });
    }
  },

  handleOAuthCallback: async (accessToken, refreshToken) => {
    api.setAccessToken(accessToken);
    if (typeof window !== "undefined") {
      localStorage.setItem("refresh_token", refreshToken);
    }
    const response = await api.getProfile();
    set({ 
      user: response.user, 
      isAuthenticated: true,
      hasOpenAIKey: response.has_openai_key 
    });
  },
}));

interface DataState {
  resumes: Resume[];
  jobs: JobDescription[];
  matches: Match[];
  isLoading: boolean;

  fetchResumes: () => Promise<void>;
  fetchJobs: () => Promise<void>;
  fetchMatches: () => Promise<void>;
  addResume: (resume: Resume) => void;
  addJob: (job: JobDescription) => void;
  addMatch: (match: Match) => void;
  removeResume: (id: string) => void;
  removeJob: (id: string) => void;
  removeMatch: (id: string) => void;
}

export const useDataStore = create<DataState>((set, get) => ({
  resumes: [],
  jobs: [],
  matches: [],
  isLoading: false,

  fetchResumes: async () => {
    set({ isLoading: true });
    try {
      const response = await api.getResumes();
      set({ resumes: response.resumes || [] });
    } finally {
      set({ isLoading: false });
    }
  },

  fetchJobs: async () => {
    set({ isLoading: true });
    try {
      const response = await api.getJobs();
      set({ jobs: response.jobs || [] });
    } finally {
      set({ isLoading: false });
    }
  },

  fetchMatches: async () => {
    set({ isLoading: true });
    try {
      const response = await api.getMatches();
      set({ matches: response.matches || [] });
    } finally {
      set({ isLoading: false });
    }
  },

  addResume: (resume) => set({ resumes: [resume, ...get().resumes] }),
  addJob: (job) => set({ jobs: [job, ...get().jobs] }),
  addMatch: (match) => set({ matches: [match, ...get().matches] }),

  removeResume: (id) => set({ resumes: get().resumes.filter((r) => r.id !== id) }),
  removeJob: (id) => set({ jobs: get().jobs.filter((j) => j.id !== id) }),
  removeMatch: (id) => set({ matches: get().matches.filter((m) => m.id !== id) }),
}));
