"use client";

import React, { createContext, useContext, useEffect, useState } from "react";
import Image from "next/image";
import Link from "next/link";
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
    const [headerActions, setHeaderActions] = useState<React.ReactNode>(null);

    return (
        <HeaderActionsContext.Provider value={setHeaderActions}>
            <div className="basic-page">
                <header className="basic-page__header">
                    <Link href="/" className="basic-page__logo" aria-label="Wishlist home">
                        {/* logo-name.png is square with lots of empty space above and below
                            the artwork, so crop it to a banner with object-fit. */}
                        <Image
                            src="/logo-name.png"
                            alt="wish list"
                            width={500}
                            height={500}
                            priority
                            className="basic-page__logo-img"
                        />
                    </Link>
                    {headerActions && (
                        <div className="basic-page__actions">{headerActions}</div>
                    )}
                </header>
                <div className="basic-page__body">
                    {children}
                </div>
            </div>
        </HeaderActionsContext.Provider>
    )
}
