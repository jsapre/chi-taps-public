"use client";

import { useAuth } from "@/context/AuthContext";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { Moon, Sun, User as UserIcon, LogOut, PanelLeftClose, PanelLeftOpen } from "lucide-react";

type TitleBarProps = {
    activeTab: 'notes' | 'about' | 'technology';
    onTabChange: (tab: 'notes' | 'about' | 'technology') => void;
    onProfileClick: () => void;
    refreshTrigger?: number;
    isSidebarOpen?: boolean;
    onToggleSidebar?: () => void;
};

export default function TitleBar({ activeTab, onTabChange, onProfileClick, refreshTrigger, isSidebarOpen, onToggleSidebar }: TitleBarProps) {
    const { user, logout, theme, toggleTheme, setShowAuthModal } = useAuth();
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
        <header className="flex items-center gap-3 p-3 bg-[var(--bg-header)] text-[var(--text-header)] h-[80px] shrink-0 font-sans shadow-xl border-b border-[var(--border-main)] overflow-x-auto overflow-y-hidden">
            {/* Sidebar Toggle */}
            {user && activeTab === 'notes' && (
                <button
                    onClick={onToggleSidebar}
                    className="p-3 rounded-xl bg-[var(--bg-app)] border border-[var(--border-main)] text-[var(--text-secondary)] hover:text-[var(--text-main)] transition-all h-12 flex items-center justify-center shrink-0"
                    title={isSidebarOpen ? "Hide Sidebar" : "Show Sidebar"}
                >
                    {isSidebarOpen ? <PanelLeftClose size={20} /> : <PanelLeftOpen size={20} />}
                </button>
            )}

            {/* Logo */}
            <div
                className="cursor-pointer hover:opacity-90 transition-all shrink-0"
                onClick={() => onTabChange('notes')}
                title="TnChi.com"
            >
                <img
                    src="/logo.jpg"
                    alt="TnChi Logo"
                    className="h-12 w-12 rounded-xl object-cover border border-[var(--border-main)]"
                />
            </div>

            {/* Tabs */}
            <nav className="flex gap-2">
                {user && (
                    <button
                        onClick={() => onTabChange('notes')}
                        className={`px-6 py-2 rounded-xl text-xs font-black uppercase tracking-widest transition-all h-12 border-2 ${activeTab === 'notes' ? 'bg-[#1e40af] border-[#3b82f6] text-white' : 'bg-transparent border-[var(--border-main)]/30 text-[var(--text-secondary)] brightness-125 hover:text-white hover:bg-[var(--hover)]'}`}
                    >
                        Home
                    </button>
                )}

                <button
                    onClick={() => onTabChange('about')}
                    className={`px-6 py-2 rounded-xl text-xs font-black uppercase tracking-widest transition-all h-12 border-2 ${activeTab === 'about' ? 'bg-[#92400E] border-[#D97706] text-white' : 'bg-transparent border-[var(--border-main)]/30 text-[var(--text-secondary)] brightness-125 hover:text-white hover:bg-[var(--hover)]'}`}
                >
                    About
                </button>

                <button
                    onClick={() => onTabChange('technology')}
                    className={`px-6 py-2 rounded-xl text-xs font-black uppercase tracking-widest transition-all h-12 border-2 ${activeTab === 'technology' ? 'bg-[#9D174D] border-[#DB2777] text-white' : 'bg-transparent border-[var(--border-main)]/30 text-[var(--text-secondary)] brightness-125 hover:text-white hover:bg-[var(--hover)]'}`}
                >
                    Technology
                </button>
            </nav>

            {/* Theme Toggle */}
            <button
                onClick={toggleTheme}
                className="p-3 rounded-xl bg-[var(--bg-app)] border border-[var(--border-main)] text-[var(--text-secondary)] hover:text-[var(--text-main)] transition-all h-12 flex items-center justify-center shrink-0"
                title={`Switch to ${theme === 'light' ? 'dark' : 'light'} mode`}
            >
                {theme === 'light' ? <Moon size={20} /> : <Sun size={20} />}
            </button>

            {/* User Info Area */}
            <div
                className={`bg-[var(--bg-app)] border border-[var(--border-main)] px-4 py-2 rounded-xl font-bold text-[var(--text-secondary)] text-center tracking-wide h-12 flex items-center justify-center mx-1 shrink-0 transition-all ${user ? 'cursor-pointer hover:bg-[var(--hover)] hover:border-[var(--accent)] group' : ''}`}
                onClick={() => user && onProfileClick()}
                title={user ? "View Profile" : ""}
            >
                {user ? (
                    <div className="flex items-center gap-2 max-w-[324px]">
                        <UserIcon size={16} className="text-[var(--accent)] shrink-0 group-hover:scale-110 transition-transform" />
                        <span className="text-[var(--text-main)] truncate">{user.username}</span>
                    </div>
                ) : (
                    <span className="opacity-50 text-[10px] font-black uppercase tracking-widest px-2">Guest</span>
                )}
            </div>

            {/* Usage Bar Area */}
            {user && (
                <div className="min-w-[120px] bg-[var(--bg-app)] border border-[var(--border-main)] px-4 py-2 rounded-xl font-bold text-[var(--text-secondary)] text-center h-12 flex flex-col justify-center leading-none">
                    <span className="text-[9px] text-[var(--text-secondary)] opacity-50 mb-1 uppercase tracking-tighter">Usage</span>
                    {quota ? (
                        <span className="text-xs text-[var(--text-main)]">{(quota.used / (1024 * 1024)).toFixed(3)} / {(quota.total / (1024 * 1024)).toFixed(0)} MB</span>
                    ) : (
                        <span className="text-[10px] italic opacity-30">N/A</span>
                    )}
                </div>
            )}

            <div className="flex-1"></div>

            {/* Profile/Auth Actions */}
            <div className="flex gap-2 shrink-0">
                {!user ? (
                    <button
                        onClick={() => setShowAuthModal(true)}
                        className="bg-[var(--accent)] hover:opacity-90 px-6 py-2 rounded-xl text-xs font-black uppercase tracking-widest transition-all text-white h-12 flex items-center shadow-lg shadow-blue-500/20"
                    >
                        [ Login / Register ]
                    </button>
                ) : (
                    <>
                        <button
                            onClick={logout}
                            className="bg-red-900/20 border border-red-900/50 hover:bg-red-900/40 px-5 py-2 rounded-xl text-xs font-black uppercase tracking-widest transition-all text-red-500 h-12 flex items-center gap-2"
                        >
                            <LogOut size={16} />
                            Logout
                        </button>
                    </>
                )}
            </div>
        </header>
    );
}
