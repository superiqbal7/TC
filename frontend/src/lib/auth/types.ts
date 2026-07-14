export type UserRole = "guest" | "customer" | "tradie" | "admin";

export interface Session {
  userId: string;
  email: string;
  role: UserRole;
  token: string;
  expiresAt?: string;
}

export interface LoginInput {
  email: string;
  password: string;
}

export interface RegisterInput {
  email: string;
  password: string;
  role: "customer" | "tradie";
}

export interface AuthContextValue {
  session: Session | null;
  role: UserRole;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (input: LoginInput) => Promise<Session>;
  register: (input: RegisterInput) => Promise<Session>;
  logout: () => void;
  getCurrentUser: () => Promise<Session | null>;
  setSession: (session: Session | null) => void;
}
