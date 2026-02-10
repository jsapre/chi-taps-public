"use client";

import { useAuth } from "@/context/AuthContext";
import AuthOverlay from "@/components/auth/AuthOverlay";

export default function ThemeWrapper({ children }: { children: React.ReactNode }) {
    const { theme, showAuthModal } = useAuth();

    return (
        <div className={theme}>
            <div className="bg-[var(--bg-app)] text-[var(--text-main)] min-h-screen transition-colors duration-300">
                {showAuthModal && <AuthOverlay />}
                {children}
            </div>
        </div>
    );
}
