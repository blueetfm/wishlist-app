"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import WishlistItemDetail from "@/components/wishlist-item/wishlist-item-detail";
import { StylizedButton } from "@/components/ui/stylized-button";
import { Sparkle } from "@/components/sparkle/sparkle";
import { useHeaderActions } from "@/components/basic-page/basic-page";
import CommentSection from "@/components/comment/comment-section";
import fujifilmImg from '../assets/fujifilm.webp';
import "./page.css";
import { useAuth } from "@/hooks/Auth";
import { api, ApiError, errorMessage } from "@/lib/api";

export default function Page() {
  const { session, isGuest, signingIn, signInWithGoogle, signOut } = useAuth();
  // A guest (anonymous) session from opening a share link has no account or wishlists
  const hasAccount = Boolean(session) && !isGuest;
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

  /** Cleans up share token link
   */
  const extractShareToken = (input: string): string | null => {
    const trimmed = input.trim();

    // No "/" at all: it's the token itself
    if (!trimmed.includes("/")) return trimmed;

    try {
      // The base only applies when the input is a path without a host
      const url = new URL(trimmed, window.location.origin);

      // Must be exactly /wishlists/shared/<token> 
      const segments = url.pathname.split("/").filter(Boolean);
      if (segments.length === 3 && segments[0] === "wishlists" && segments[1] === "shared") {
        return decodeURIComponent(segments[2]); // throws on a malformed %-escape
      }
      return null;
    } catch {
      return null;
    }
  };

  const handleShareToken = async (e: React.FormEvent) => {
    e.preventDefault();
    const token = extractShareToken(shareToken);
    if (token === null) {
      setTokenError("That isn't a share link. Share links look like …/wishlists/shared/<code>.");
      return;
    }
    if (!token) {
      setTokenError("Paste the share link or token you were sent.");
      return;
    }

    // Cancel any earlier lookup still in flight
    abortControllerRef.current?.abort();
    const controller = new AbortController();
    abortControllerRef.current = controller;

    setIsResolvingToken(true);
    setTokenError(null);
    try {
      // Check the link here first, so a typo shows an error on this page
      await api(`/shared/${encodeURIComponent(token)}`, { signal: controller.signal });
      router.push(`/wishlists/shared/${encodeURIComponent(token)}`);
    } catch (error) {
      if (controller.signal.aborted) return;
      setTokenError(
        error instanceof ApiError && error.status === 404
          ? "That link doesn't work. It may have been turned off, or copied incorrectly."
          : errorMessage(error),
      );
    } finally {
      if (!controller.signal.aborted) setIsResolvingToken(false);
    }
  };

  const handleViewMyWishlists = () => {
    if (hasAccount) {
      router.push("/wishlists")
      return;
    }

    signInWithGoogle(`${window.location.origin}/wishlists`)
  }
  const handleCreateWishlist = () => {
    if (hasAccount) {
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
        <StylizedButton size="sm" onClick={hasAccount ? signOut : () => signInWithGoogle()} disabled={isResolvingToken}>
          {hasAccount ? "Sign Out" : signingIn ? "Signing you in..." : "Sign In"}
        </StylizedButton>
      </>
    ), [hasAccount, signingIn, isResolvingToken])
  );

  return (
      <main className="home">
        <div className="home__content">

          {/* Copy & actions (first on mobile, right-hand column on desktop) */}
          <section className="home__copy">
            <h1 className="home__heading">
              Let your friends <br />
              know what <br />
              <em className="home__heading-italic">you&apos;re wishing for!</em>
            </h1>

            <p className="home__lede">
              Make a list, share a link, and let friends claim a gift or chip in
              together. No more duplicate presents.
            </p>

            {/* Action Buttons & Inputs */}
            <div className="home__actions">

              {/* Create Wishlist Button */}
              <StylizedButton
                variant="solid"
                size="default"
                className="home__create-button"
                onClick={handleCreateWishlist}
                disabled={isResolvingToken}
              >
                Create a Wishlist
              </StylizedButton>

              <div className="home__divider">
                <div className="home__divider-line"></div>
                <span className="home__divider-text">or</span>
                <div className="home__divider-line"></div>
              </div>

              {/* Guest Share Token Entry */}
              <form onSubmit={handleShareToken} className="home__form">
                <label htmlFor="token" className="home__label">
                  View someone&apos;s wishlist
                </label>
                <div className="home__input-row">
                  <input
                    id="token"
                    type="text"
                    value={shareToken}
                    onChange={(e) => setShareToken(e.target.value)}
                    placeholder="Paste a share link or token"
                    className="home__input"
                    disabled={isResolvingToken}
                  />
                  <StylizedButton type="submit" className="home__view-button" disabled={isResolvingToken}>
                    {isResolvingToken ? "Loading..." : "View"}
                  </StylizedButton>
                </div>
                {tokenError && <p className="home__token-error">{tokenError}</p>}
              </form>

            </div>
          </section>

          {/* Example item, pinned to a sticky note like the logo */}
          <section className="home__visual" aria-label="Example wishlist item">
            <div className="home__note" aria-hidden="true" />
            <Sparkle className="home__sparkle home__sparkle--a" size={34} color="var(--brand-sage)" />
            <Sparkle className="home__sparkle home__sparkle--b" size={22} color="var(--brand-coral)" />
            <Sparkle className="home__sparkle home__sparkle--c" size={26} color="var(--brand-apricot)" />
            <div className="home__rotate-wrapper">
              <WishlistItemDetail
                name="Fujifilm X100VI"
                description="been wanting this for ages..."
                price={1599}
                imageUrl={fujifilmImg.src}
              >
                <CommentSection
                  comments={[{
                    id: "1", content: "This would be perfect for the trip!", authorId: null, authorName: null,
                    isAnonymous: true, createdAt: new Date(), isMine: false, isDeleted: false, children: [],
                  }]}
                  onCreate={async () => {}}
                  onEdit={async () => {}}
                  onDelete={async () => {}}
                  canPost={false}
                />
              </WishlistItemDetail>            
              </div>
          </section>
        </div>
      </main>
  );
}
