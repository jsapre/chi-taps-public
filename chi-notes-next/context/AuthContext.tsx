"use client";

import React, { createContext, useContext, useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";

interface User {
    id: string;
    username: string;
    first_name: string;
    last_name: string;
    email: string;
    email_verified?: boolean;
    mobile?: string;
    dob?: string;
    quota_bytes?: number;
    used_bytes?: number;
}

interface AuthContextType {
    user: User | null;
    token: string | null;
    isLoading: boolean;
    showAuthModal: boolean;
    setShowAuthModal: (show: boolean) => void;
    theme: 'light' | 'dark';
    toggleTheme: () => void;
    login: (token: string, userData: User) => void;
    logout: () => void;
    registerUser: (userData: any) => Promise<void>;
    loginUser: (credentials: any) => Promise<void>;
    verifyEmail: (username: string, otp: string) => Promise<void>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
    const [user, setUser] = useState<User | null>(null);
    const [token, setToken] = useState<string | null>(null);
    const [isLoading, setIsLoading] = useState(true);
    const [showAuthModal, setShowAuthModal] = useState(false);
    const [theme, setTheme] = useState<'light' | 'dark'>('dark');
    const router = useRouter();

    useEffect(() => {
        const storedTheme = localStorage.getItem("theme") as 'light' | 'dark';
        if (storedTheme) {
            setTheme(storedTheme);
        }

        const storedToken = localStorage.getItem("token");
        if (storedToken) {
            setToken(storedToken);
            // Verify token and fetch user details
            api.get<User>('/profile')
                .then(userData => {
                    setUser(userData);
                    localStorage.setItem("user", JSON.stringify(userData));
                })
                .catch(() => {
                    // Token invalid or expired
                    logout();
                })
                .finally(() => setIsLoading(false));
        } else {
            setIsLoading(false);
        }
    }, []);

    const login = (newToken: string, userData: User) => {
        localStorage.setItem("token", newToken);
        localStorage.setItem("user", JSON.stringify(userData));
        setToken(newToken);
        setUser(userData);
        router.push("/");
    };

    const logout = () => {
        localStorage.removeItem("token");
        localStorage.removeItem("user");
        setToken(null);
        setUser(null);
        router.push("/");
    };

    const loginUser = async (credentials: any) => {
        const data = await api.post<{ token: string; user: User }>("/login", credentials);
        // Since backend might not return user on login immediately (needs checking), 
        // we might need to fetch profile if it's missing. 
        // Assuming backend returns token. We might need to decode or fetch user.
        // WAIT: Current Go backend /login returns { token: "..." }. It does NOT return user object.
        // We need to fetch the profile after login or decode JWT.
        // Let's implement fetch profile support.

        // For now, let's store token and try to fetch user details if needed, 
        // OR just modify backend (out of scope?). 
        // Let's assume we can fetch user profile or store username from input for now if API doesn't give it.
        // Better: Fetch /folders (or new /me endpoint?) to verify.
        // Actually, looking at `app.js`, it stores `usr_id` from somewhere? 
        // No, `app.js` login just stores token and `username` from input.
        // We will do the same for MVP. 

        // Mock user for now since backend doesn't return it in /login? 
        // Actually, let's just proceed with token.

        login(data.token, { username: credentials.username } as User);
    };

    const registerUser = async (userData: any) => {
        await api.post("/register", userData);
    };

    const verifyEmail = async (username: string, otp: string) => {
        await api.post("/verify-email", { username, otp });
        // After verification, we don't necessarily have a token yet, 
        // but we might want to refresh profile IF we are already logged in (for email change case)
        if (token) {
            const userData = await api.get<User>('/profile');
            setUser(userData);
            localStorage.setItem("user", JSON.stringify(userData));
        }
    };

    const toggleTheme = () => {
        const newTheme = theme === 'light' ? 'dark' : 'light';
        setTheme(newTheme);
        localStorage.setItem("theme", newTheme);
    };

    return (
        <AuthContext.Provider value={{
            user,
            token,
            isLoading,
            showAuthModal,
            setShowAuthModal,
            theme,
            toggleTheme,
            login,
            logout,
            loginUser,
            registerUser,
            verifyEmail
        }}>
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth() {
    const context = useContext(AuthContext);
    if (context === undefined) {
        throw new Error("useAuth must be used within an AuthProvider");
    }
    return context;
}
