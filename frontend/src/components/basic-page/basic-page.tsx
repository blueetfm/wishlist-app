"use client";

import React, { createContext, useContext, useEffect, useState } from "react";
import Image from "next/image";
import { useRouter } from "next/navigation";
import "./basic-page.css";

type SetHeaderActions = (node: React.ReactNode) => void;

const HeaderActionsContext = createContext<SetHeaderActions>(() => {});

/** Lets a page render its own header buttons alongside the shared logo. */
export function useHeaderActions(node: React.ReactNode) {
    const setHeaderActions = useContext(HeaderActionsContext);

    useEffect(() => {
        setHeaderActions(node);
        return () => setHeaderActions(null);
    }, [node, setHeaderActions]);
}

export const BasicPage = ({children} : {children: React.ReactNode}) => {
    const router = useRouter();
    const [headerActions, setHeaderActions] = useState<React.ReactNode>(null);

    return (
        <HeaderActionsContext.Provider value={setHeaderActions}>
            <header className="basic-page__header">
                <div className="basic-page__logo" onClick={() => router.push("/")}>
                    <Image
                        src="/logo-name.png"
                        alt="Logo"
                        width={125}
                        height={125} />
                </div>
                {headerActions && (
                    <div className="basic-page__actions">{headerActions}</div>
                )}
            </header>
            {children}
        </HeaderActionsContext.Provider>
    )
}