"use client";

import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import type { Session } from "@supabase/supabase-js";
import { supabase } from "@/lib/supabase";

interface AuthContextValue {
  session: Session | null;
  /** False until the stored session has been read, so pages can wait before fetching. */
  ready: boolean;
  /** True for a Supabase anonymous (guest) session: it can claim and comment, but has no account. */
  isGuest: boolean;
  signingIn: boolean;
  showSignOutAlert: boolean;
  signInWithGoogle: (redirectTo?: string) => void;
  /**
   * Starts an anonymous guest session (Supabase anonymous sign-ins, which must be
   * enabled in the Supabase dashboard). Returns the session, or null if it failed.
   */
  signInAsGuest: () => Promise<Session | null>;
  signOut: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

/** Tracks the Supabase session once and shares it with the rest of the app. */
export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(null);
  const [ready, setReady] = useState(false);
  const [signingIn, setSigningIn] = useState(false);
  const [showSignOutAlert, setShowSignOutAlert] = useState(false);

  useEffect(() => {
    supabase.auth.getSession().then(({ data: { session } }) => {
      setSession(session);
      setReady(true);
    });

    const {
      data: { subscription },
    } = supabase.auth.onAuthStateChange((_event, session) => {
      setSession(session);
      setReady(true);
    });

    return () => subscription.unsubscribe();
  }, []);

  const signInWithGoogle = (redirectTo?: string) => {
    setSigningIn(true);
    supabase.auth.signInWithOAuth({
      provider: "google",
      options: redirectTo ? { redirectTo } : undefined,
    });
  };

  const signInAsGuest = async () => {
    const { data, error } = await supabase.auth.signInAnonymously();
    if (error) {
      console.error("anonymous sign-in failed:", error.message);
      return null;
    }
    return data.session;
  };

  const signOut = async () => {
    const { error } = await supabase.auth.signOut();

    if (!error) {
      setShowSignOutAlert(true);
      setTimeout(() => setShowSignOutAlert(false), 3000);
    }
  };

  const isGuest = session?.user.is_anonymous ?? false;

  return (
    <AuthContext.Provider
      value={{ session, ready, isGuest, signingIn, showSignOutAlert, signInWithGoogle, signInAsGuest, signOut }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return ctx;
}
