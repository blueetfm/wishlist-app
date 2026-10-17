"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import WishlistItem from "@/components/wishlist-item/wishlist-item-detail";
import { StylizedButton } from "@/components/ui/stylized-button";
import { useHeaderActions } from "@/components/basic-page/basic-page";
import fujifilmImg from '../assets/fujifilm.webp';
import "./page.css";
import { useAuth } from "@/hooks/Auth";
import { API_BASE_URL } from "@/config/api"

export default function Page() {
  const { session, signingIn, signInWithGoogle, signOut } = useAuth();
  const router = useRouter();
  const [shareToken, setShareToken] = useState("");
  const [isResolvingToken, setIsResolvingToken] = useState(false);
  const [tokenError, setTokenError] = useState<string | null>(null);
  // Tracks the in-flight lookup so a newer action can cancel a stale one.
  const abortControllerRef = useRef<AbortController | null>(null);

  // Abort any pending lookup if the user navigates away mid-request.
  useEffect(() => {
    return () => abortControllerRef.current?.abort();
  }, []);

  const handleShareToken = async (e: React.FormEvent) => {
    // 1. call the backend
    const response = await fetch(`${API_BASE_URL}/shared/${shareToken}`)
    
    // 2. handle errors
    if (!response.ok) {

    }

    // 3. pass data to new page
    return
  };

  const handleViewMyWishlists = () => {
    if (session) {
      router.push("/wishlists")
      return;
    }

    signInWithGoogle(`${window.location.origin}/wishlists`)
  }
  const handleCreateWishlist = () => {
    if (session) {
      router.push("/wishlists");
      return;
    }

    signInWithGoogle(`${window.location.origin}/wishlists`);
  }

  // Lift these header buttons into the parent header layout
  useHeaderActions(
    useMemo(() => (
      <>
        <StylizedButton size="sm" onClick={handleViewMyWishlists} disabled={isResolvingToken}>
          My Wishlists
        </StylizedButton>
        <StylizedButton size="sm" onClick={session ? signOut : () => signInWithGoogle()} disabled={isResolvingToken}>
          {session ? "Sign Out" : signingIn ? "Signing you in..." : "Sign In"}
        </StylizedButton>
      </>
    ), [session, signingIn, isResolvingToken])
  );

  return (
      <main className="page">

        {/* Main Content Split */}
        <div className="page__content">
          
          {/* Left Column: WishlistItem Example */}
          <div className="page__left-column">
            <div className="page__rotate-wrapper">
              <WishlistItem 
                name="Fujifilm X100VI"
                description="been wanting this for ages..."
                price={1599}
                imageUrl={fujifilmImg.src}
                // comments={[
                //   { id: "1", author: "Alex", text: "I can pitch in $50!" },
                //   { id: "2", author: "Sam", text: "Great choice." }
                // ]}
              />
            </div>
          </div>

          {/* Right Column: Typography & Actions */}
          <div className="page__right-column">
            <h1 className="page__heading">
              Let your friends <br />
              know what <br />
              <span className="page__heading-italic">you're wishing for!</span>
            </h1>

            {/* Action Buttons & Inputs */}
            <div className="page__actions">
              
              {/* Create Wishlist Button */}
              <StylizedButton
                variant="solid"
                size="default"
                className="page__create-button"
                onClick={handleCreateWishlist}
                disabled={isResolvingToken}
              >
                Create a Wishlist
              </StylizedButton>

              <div className="page__divider">
                <div className="page__divider-line"></div>
                <span className="page__divider-text">or</span>
                <div className="page__divider-line"></div>
              </div>

              {/* Guest Share Token Entry */}
              <form onSubmit={handleShareToken} className="page__form">
                <label htmlFor="token" className="page__label">
                  View someone's wishlist
                </label>
                <div className="page__input-row">
                  <input
                    id="token"
                    type="text"
                    value={shareToken}
                    onChange={(e) => setShareToken(e.target.value)}
                    placeholder="Enter share token or URL..."
                    className="page__input"
                    disabled={isResolvingToken}
                  />
                  <StylizedButton type="submit" className="page__view-button" disabled={isResolvingToken}>
                    {isResolvingToken ? "Loading..." : "View"}
                  </StylizedButton>
                </div>
                {tokenError && <p className="page__token-error">{tokenError}</p>}
              </form>
              
            </div>
          </div>
        </div>
      </main>
  );
}

