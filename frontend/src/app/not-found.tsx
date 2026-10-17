"use client";

import { useRouter } from "next/navigation";
import GiftBox from "@/components/gift-box/gift-box";
import { StylizedButton } from "@/components/ui/stylized-button";
import "./not-found.css";

export default function NotFound() {
  const router = useRouter();

  return (
    <main className="not-found">
      <div className="not-found__content">
        <div className="not-found__box-wrapper">
          <GiftBox boxClassName="not-found__box">
            <span className="not-found__box-text">?</span>
          </GiftBox>
        </div>

        <h1 className="not-found__heading">
          Hmm, this gift <br />
          <span className="not-found__heading-italic">can't be found...</span>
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
