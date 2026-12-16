import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react";
import { type AuthSession, sessionSchema } from "./schema";

const STORAGE_KEY = "velto.session";

function readSession(): AuthSession | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return null;
    }
    const parsed = sessionSchema.safeParse(JSON.parse(raw));
    if (parsed.success) {
      return parsed.data;
    }
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    // The session can still work in memory if storage is unavailable.
  }
  return null;
}

interface AuthContextValue {
  session: AuthSession | null;
  signIn: (session: AuthSession) => boolean;
  signOut: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<AuthSession | null>(readSession);
  const signIn = useCallback((nextSession: AuthSession) => {
    setSession(nextSession);
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(nextSession));
      return true;
    } catch {
      return false;
    }
  }, []);
  const signOut = useCallback(() => {
    setSession(null);
    try {
      localStorage.removeItem(STORAGE_KEY);
    } catch {
      // Storage can be blocked by the WebView or browser.
    }
  }, []);
  const value = useMemo(
    () => ({ session, signIn, signOut }),
    [session, signIn, signOut]
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useSession() {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error("AuthProvider is missing");
  }
  return value;
}
