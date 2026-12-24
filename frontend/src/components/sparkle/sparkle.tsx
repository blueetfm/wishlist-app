import React from "react";
import "./sparkle.css";

interface SparkleProps {
    /** Fill colour; defaults to the logo's sage green. */
    color?: string;
    /** Width and height in px. */
    size?: number;
    className?: string;
    style?: React.CSSProperties;
}

/** The four-point star from the logo, as a decoration. Hidden from screen readers. */
export function Sparkle({ color = "var(--brand-sage)", size = 20, className = "", style }: SparkleProps) {
    return (
        <svg
            className={`sparkle ${className}`.trim()}
            width={size}
            height={size}
            viewBox="0 0 24 24"
            aria-hidden="true"
            focusable="false"
            style={style}
        >
            <path
                d="M12 0 C12.9 7.2 16.8 11.1 24 12 C16.8 12.9 12.9 16.8 12 24 C11.1 16.8 7.2 12.9 0 12 C7.2 11.1 11.1 7.2 12 0 Z"
                fill={color}
            />
        </svg>
    );
}

export default Sparkle;
