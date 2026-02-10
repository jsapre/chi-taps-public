"use client";

import { useAuth } from "@/context/AuthContext";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";

type TitleBarProps = {
    activeTab: 'notes' | 'about' | 'technology';
    onTabChange: (tab: 'notes' | 'about' | 'technology') => void;
    onProfileClick: () => void;
    refreshTrigger?: number;
};

export default function TitleBar({ activeTab, onTabChange, onProfileClick, refreshTrigger }: TitleBarProps) {
    const { user, logout } = useAuth();
    const [quota, setQuota] = useState<{ used: number; total: number } | null>(null);

    useEffect(() => {
        if (user) {
            api.get<any>('/profile/quota').then(data => {
                if (data) {
                    setQuota({
                        used: data.used_bytes || 0,
                        total: data.quota_bytes || 0
                    });
                }
            }).catch(console.error);
        } else {
            setQuota(null);
        }
    }, [user, refreshTrigger]);

    return (
        <header className="flex items-center gap-2 p-2 bg-black text-white h-[80px] shrink-0 font-sans shadow-2xl border-b border-gray-900 overflow-x-auto overflow-y-hidden">
            {/* Logo */}
            <div
                className="bg-[#60A5FA] text-black font-extrabold px-3 py-2 rounded-full cursor-pointer hover:bg-blue-300 transition-all text-center flex items-center justify-center min-w-[120px] text-xs leading-tight h-12"
                onClick={() => onTabChange('notes')}
            >
                TnChi.com<br />Logo
            </div>

            {/* Tabs */}
            <nav className="flex gap-1">
                <button
                    onClick={() => onTabChange('about')}
                    className={`px-6 py-2 rounded text-sm font-bold transition-all h-12 ${activeTab === 'about' ? 'bg-[#92400E] border-2 border-[#D97706]' : 'bg-[#92400E] border-2 border-transparent hover:bg-[#B45309]'}`}
                    style={{ backgroundColor: activeTab === 'about' ? '#B45309' : '#92400E' }}
                >
                    About
                </button>

                <button
                    onClick={() => onTabChange('technology')}
                    className={`px-6 py-2 rounded text-sm font-bold transition-all h-12 ${activeTab === 'technology' ? 'bg-[#9D174D] border-2 border-[#DB2777]' : 'bg-[#9D174D] border-2 border-transparent hover:bg-[#BE185D]'}`}
                    style={{ backgroundColor: activeTab === 'technology' ? '#DB2777' : '#9D174D' }}
                >
                    Technology
                </button>
            </nav>

            {/* User Info Area */}
            <div className="flex-1 min-w-[150px] bg-black border border-gray-800 px-4 py-2 rounded-md font-bold text-gray-300 text-center tracking-wide h-12 flex items-center justify-center mx-2 truncate">
                {user?.username || "User Name"}
            </div>

            {/* Usage Bar Area */}
            <div className="min-w-[150px] bg-black border border-gray-800 px-4 py-2 rounded-md font-bold text-gray-400 text-center h-12 flex flex-col justify-center leading-none mx-1">
                <span className="text-[10px] text-gray-500 mb-1">Usage/Quota</span>
                {quota ? (
                    <span className="text-xs text-gray-300">{(quota.used / (1024 * 1024)).toFixed(3)} / {(quota.total / (1024 * 1024)).toFixed(0)} MB</span>
                ) : (
                    <span className="text-[10px] text-gray-600 italic">Usage/Quota</span>
                )}
            </div>

            {/* Profile/Auth Actions */}
            <div className="flex gap-1 shrink-0">
                {user && (
                    <button
                        onClick={onProfileClick}
                        className="bg-[#A54B4B] hover:bg-[#BE185D] px-6 py-2 rounded text-sm font-bold transition-all text-white h-12 flex items-center"
                    >
                        Profile
                    </button>
                )}

                {!user ? (
                    <>
                        <button className="bg-[#7F1D1D] hover:bg-[#991B1B] px-4 py-2 rounded text-sm font-bold transition-all text-white h-12 flex items-center">
                            Register
                        </button>
                        <button className="bg-[#14532D] hover:bg-[#166534] px-4 py-2 rounded text-sm font-bold transition-all text-white h-12 flex items-center">
                            Login
                        </button>
                    </>
                ) : (
                    <button
                        onClick={logout}
                        className="bg-[#78350F] hover:bg-[#92400E] px-6 py-2 rounded text-sm font-bold transition-all text-white h-12 flex items-center"
                    >
                        Logout
                    </button>
                )}
            </div>
        </header>
    );
}
