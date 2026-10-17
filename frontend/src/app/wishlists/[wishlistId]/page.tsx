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

    
}