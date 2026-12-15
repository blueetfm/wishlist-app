"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { Plus } from "lucide-react";
import { StylizedButton } from "@/components/ui/stylized-button";
import WishlistCard from "@/components/wishlist-card/wishlist-card";
import { useAuth } from "@/hooks/Auth";
import { useIsMobile } from "@/hooks/isMobile";
import { API_BASE_URL } from "@/config/api"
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


    useEffect(() => {
        if (!session) {
            return;
        }

        setIsLoading(true);
        fetchMyWishlists().then((data) => {
            if (data) {
                // sort wishlists by created_at timestamp, descending (newest first)
                setWishlists(
                    [...data].sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
                );
            }
            setIsLoading(false);
        });
    }, [session]);

    return (
        <main className="page">
            <div className="page__content">
                {isMobile ? 
                    <div className="page__title-row">
                        <h1 className="page__heading">My Wishlists</h1>
                        <button
                            className="page__create-button"
                            onClick={handleCreateWishlist}
                            disabled={isCreating}
                            aria-label="Create a new wishlist"
                        >
                            <Plus strokeWidth={1.5} />
                        </button>
                    </div>
                : <div className="page__title-row">
                    <h1 className="page__heading">My Wishlists</h1>
                    <StylizedButton variant="solid" size="sm" onClick={handleCreateWishlist} disabled={isCreating}>
                        + Create a new wishlist
                    </StylizedButton>
                </div>
                
                }
                

                <div className="page__divider">
                    <div className="page__divider-line"></div>
                </div>

                {isLoading ? (
                    <p className="page__empty-subtext">Loading your wishlists...</p>
                ) : wishlists.length === 0 ? (
                    <div className="page__empty-state">
                        <p className="page__empty-subtext">
                            You don&apos;t have any wishlists yet.
                        </p>
                        <StylizedButton variant="solid" onClick={handleCreateWishlist} disabled={isCreating}>
                            Create your first wishlist
                        </StylizedButton>
                    </div>
                ) : (
                    <div className="page__wishlist-list">
                        {wishlists.map((wishlist) => (
                            <WishlistCard key={wishlist.id} wishlist={wishlist} />
                        ))}
                    </div>
                )}
            </div>
        </main>
    )
}
