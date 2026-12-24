"use client";

import { useRouter } from "next/navigation";
import GiftBox from "@/components/gift-box/gift-box";
import { StylizedButton } from "@/components/ui/stylized-button";
import { Sparkle } from "@/components/sparkle/sparkle";
import "./not-found.css";

export default function NotFound() {
  const router = useRouter();

  return (
    <main className="not-found">
      <div className="not-found__content">
        <div className="not-found__box-wrapper">
          <Sparkle className="not-found__sparkle not-found__sparkle--a" size={26} color="var(--brand-sage)" />
          <Sparkle className="not-found__sparkle not-found__sparkle--b" size={18} color="var(--brand-coral)" />
          <GiftBox boxClassName="not-found__box">
            <span className="not-found__box-text">?</span>
          </GiftBox>
        </div>

        <h1 className="not-found__heading">
          Hmm, this gift <br />
          <em className="not-found__heading-italic">can&apos;t be found...</em>
        </h1>
        <p className="not-found__subtext">
          We couldn&apos;t find the page you were looking for.
        </p>

        <StylizedButton variant="solid" onClick={() => router.push("/")}>
          Back to Home
        </StylizedButton>
      </div>
    </main>
  );
}
