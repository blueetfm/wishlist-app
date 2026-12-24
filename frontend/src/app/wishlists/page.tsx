"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { Plus } from "lucide-react";
import { StylizedButton } from "@/components/ui/stylized-button";
import WishlistCard from "@/components/wishlist-card/wishlist-card";
import GiftBox from "@/components/gift-box/gift-box";
import { Sparkle } from "@/components/sparkle/sparkle";
import { useToast } from "@/components/wishlist-view/toast";
import { useAuth } from "@/hooks/Auth";
import { useIsMobile } from "@/hooks/isMobile";
import { API_BASE_URL } from "@/config/api"
import { api } from "@/lib/api";
import type { Wishlist } from "@/types/wishlist";
import { WishlistListSchema } from "@/types/wishlist";
import "./page.css";

export default function Page() {
    const { session } = useAuth();
    const isMobile = useIsMobile();
    const router = useRouter();
    const [wishlists, setWishlists] = useState<Wishlist[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [isCreating, setIsCreating] = useState(false);
    const { show: showError, toast } = useToast();

    // 1. use a ref to generate an idempotency key once per click
    // refs survives re-renders, and it doesn't trigger unnecssary re-renders
    const isCreatingRef = useRef(false);
    const idempotencyKeyRef = useRef<string | null>(null);

    // 2. Fetch available wishlists from backend
    const fetchMyWishlists = async() => {
        try {
            const response = await fetch(`${API_BASE_URL}/wishlists/me`, {
                headers: {
                    Authorization: `Bearer ${session?.access_token}`,
                },
            });
            
            if (!response.ok) {
                throw new Error(`HTTP error! Status: ${response.status}`);
            }

            const data = await response.json();
            return WishlistListSchema.parse(data);

        } catch (error) {
            console.error(error);
        }
        
        
    }

    // 2. Create a new wishlist
    const handleCreateWishlist = async () => {
        // a. Ignore clicks while a create is already in flight (double clicks)
        if (isCreatingRef.current) {
            return;
        }
        isCreatingRef.current = true;
        setIsCreating(true);
        
        // assign value only if its null or undefined
        idempotencyKeyRef.current ??= crypto.randomUUID();

        try {
            const response = await fetch(`${API_BASE_URL}/wishlists`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    Authorization: `Bearer ${session?.access_token}`,
                    "Idempotency-Key": idempotencyKeyRef.current,
                },
                body: JSON.stringify({ title: "Untitled Wishlist", description: "" }),
            });

            // c. Remove the key if it was a success or any other error that is not a 409 conflictA definite answer ends this action, so the next click is a new
            // 409 conflict means the same key is still in flight, so keep it            
            if (response.ok || (response.status >= 400 && response.status < 500 && response.status !== 409)) {
                idempotencyKeyRef.current = null;
            }

            if (!response.ok) {
                throw new Error(`HTTP error! Status: ${response.status}`);
            }

            const created = await response.json();
            router.push(`/wishlists/${created.id}`);
        } catch (error) {
            console.error(error);
        } finally {
            // free to start another request
            isCreatingRef.current = false;
            setIsCreating(false);
        }
    }


    // 3. Delete a wishlist (the card asks for confirmation first)
    const handleDeleteWishlist = async (wishlist: Wishlist) => {
        try {
            await api(`/wishlists/${wishlist.id}`, { method: "DELETE", token: session?.access_token });
            setWishlists((prev) => prev.filter((w) => w.id !== wishlist.id));
        } catch (error) {
            showError(error);
            throw error; // tells the card to stay put
        }
    }

    useEffect(() => {
        if (!session) {
            return;
        }

        setIsLoading(true);
        fetchMyWishlists().then((data) => {
            if (data) {
                // sort wishlists by created_at timestamp, descending (newest first)
                setWishlists(
                    [...data].sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime())
                );
            }
            setIsLoading(false);
        });
    }, [session]);

    return (
        <main className="wishlists-page">
            <div className="wishlists-page__content">
                <div className="wishlists-page__title-row">
                    <div className="wishlists-page__title-block">
                        <p className="wishlists-page__eyebrow">
                            <Sparkle size={12} color="var(--brand-coral)" />
                            Your collection
                        </p>
                        <h1 className="wishlists-page__heading">My Wishlists</h1>
                    </div>
                    {isMobile ? (
                        <button
                            className="wishlists-page__create-button"
                            onClick={handleCreateWishlist}
                            disabled={isCreating}
                            aria-label="Create a new wishlist"
                        >
                            <Plus strokeWidth={2} />
                        </button>
                    ) : (
                        <StylizedButton variant="solid" size="sm" onClick={handleCreateWishlist} disabled={isCreating}>
                            <Plus size={16} strokeWidth={2.25} /> New wishlist
                        </StylizedButton>
                    )}
                </div>

                <div className="wishlists-page__divider" />

                {isLoading ? (
                    <div className="wishlists-page__wishlist-list" aria-busy="true" aria-label="Loading your wishlists">
                        {[0, 1, 2].map((i) => (
                            <div key={i} className="wishlists-page__skeleton" />
                        ))}
                    </div>
                ) : wishlists.length === 0 ? (
                    <div className="wishlists-page__empty-state">
                        <div className="wishlists-page__empty-box">
                            <GiftBox boxClassName="wishlists-page__empty-gift" ribbonStrokeWidth={16}>
                                <Sparkle size={36} color="var(--brand-apricot)" />
                            </GiftBox>
                        </div>
                        <h2 className="wishlists-page__empty-heading">Nothing on the list yet</h2>
                        <p className="wishlists-page__empty-subtext">
                            Start a wishlist, add the things you&apos;ve been eyeing, then share it with friends.
                        </p>
                        <StylizedButton variant="solid" onClick={handleCreateWishlist} disabled={isCreating}>
                            Create your first wishlist
                        </StylizedButton>
                    </div>
                ) : (
                    <div className="wishlists-page__wishlist-list">
                        {wishlists.map((wishlist) => (
                            <WishlistCard key={wishlist.id} wishlist={wishlist} onDelete={handleDeleteWishlist} />
                        ))}
                    </div>
                )}
            </div>
            {toast}
        </main>
    )
}
