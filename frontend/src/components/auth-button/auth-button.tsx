"use client";

import { useAuth } from "@/hooks/Auth";
import { StylizedButton } from "@/components/ui/stylized-button";

interface AuthButtonProps {
  className?: string;
}

export function AuthButton({ className = "" }: AuthButtonProps) {
  const { session, signingIn, signInWithGoogle, signOut } = useAuth();

  return (
    <StylizedButton size="sm" onClick={session ? signOut : () => signInWithGoogle()} className={className}>
      {session ? "Sign Out" : signingIn ? "Signing you in..." : "Sign In"}
    </StylizedButton>
  );
}

export default AuthButton;
