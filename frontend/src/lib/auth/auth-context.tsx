"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import {
  getMe,
  login as loginRequest,
  register as registerRequest,
  type AuthPayload,
} from "@/lib/api/auth";
import { APIClientError } from "@/lib/api/client";
import type {
  AuthContextValue,
  LoginInput,
  RegisterInput,
  Session,
  UserRole,
} from "@/lib/auth/types";

const AuthContext = createContext<AuthContextValue | null>(null);
const sessionStorageKey = "tradieconnect.session";

interface AuthProviderProps {
  children: ReactNode;
}

export function AuthProvider({ children }: AuthProviderProps) {
  const [session, setSessionState] = useState<Session | null>(() =>
    readSessionFromStorage()
  );

  const setSession = useCallback((nextSession: Session | null) => {
    setSessionState(nextSession);
    writeSessionToStorage(nextSession);
  }, []);

  const login = useCallback(
    async (input: LoginInput) => {
      const response = await loginRequest(input);
      const nextSession = toSession(response.data);
      setSession(nextSession);
      return nextSession;
    },
    [setSession]
  );

  const register = useCallback(
    async (input: RegisterInput) => {
      const response = await registerRequest(input);
      const nextSession = toSession(response.data);
      setSession(nextSession);
      return nextSession;
    },
    [setSession]
  );

  const logout = useCallback(() => {
    setSession(null);
  }, [setSession]);

  const getCurrentUser = useCallback(async () => {
    if (!session?.token) {
      return null;
    }
    if (isSessionExpired(session.expiresAt)) {
      setSession(null);
      return null;
    }

    try {
      const me = await getMe(session.token);
      const nextSession: Session = {
        userId: String(me.data.user.id),
        email: me.data.user.email,
        role: normalizeRole(me.data.user.role),
        token: session.token,
        expiresAt: session.expiresAt,
      };

      setSession(nextSession);
      return nextSession;
    } catch (error) {
      if (error instanceof APIClientError && error.status === 401) {
        setSession(null);
        return null;
      }
      throw error;
    }
  }, [session, setSession]);

  const role: UserRole = session?.role ?? "guest";

  const value = useMemo<AuthContextValue>(
    () => ({
      session,
      role,
      isAuthenticated: Boolean(session),
      isLoading: false,
      login,
      register,
      logout,
      getCurrentUser,
      setSession,
    }),
    [getCurrentUser, login, logout, register, role, session, setSession]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuthContext() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuthContext must be used within an AuthProvider");
  }

  return context;
}

function toSession(payload: AuthPayload): Session {
  return {
    userId: String(payload.user.id),
    email: payload.user.email,
    role: normalizeRole(payload.user.role),
    token: payload.token,
    expiresAt: payload.expires_at,
  };
}

function normalizeRole(role: string): UserRole {
  if (role === "customer" || role === "tradie" || role === "admin") {
    return role;
  }
  return "guest";
}

function readSessionFromStorage(): Session | null {
  if (typeof window === "undefined") {
    return null;
  }

  const raw = window.localStorage.getItem(sessionStorageKey);
  if (!raw) {
    return null;
  }

  try {
    const parsed = JSON.parse(raw) as Session;
    if (!parsed?.token || !parsed?.userId || !parsed?.role) {
      return null;
    }
    if (isSessionExpired(parsed.expiresAt)) {
      window.localStorage.removeItem(sessionStorageKey);
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

function writeSessionToStorage(session: Session | null) {
  if (typeof window === "undefined") {
    return;
  }

  if (!session) {
    window.localStorage.removeItem(sessionStorageKey);
    return;
  }

  window.localStorage.setItem(sessionStorageKey, JSON.stringify(session));
}

function isSessionExpired(expiresAt?: string) {
  if (!expiresAt) {
    return false;
  }

  const parsed = Date.parse(expiresAt);
  if (Number.isNaN(parsed)) {
    return false;
  }

  return Date.now() >= parsed;
}
