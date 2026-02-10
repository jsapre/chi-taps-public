"use client";

import { useState, useEffect } from "react";
import { useAuth } from "@/context/AuthContext";
import { api } from "@/lib/api";
import { X, Save, Lock, User } from "lucide-react";

interface ProfileModalProps {
    isOpen: boolean;
    onClose: () => void;
}

export default function ProfileModal({ isOpen, onClose }: ProfileModalProps) {
    const { user, login, verifyEmail } = useAuth();
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState("");
    const [error, setError] = useState("");

    // Profile States
    const [firstName, setFirstName] = useState("");
    const [lastName, setLastName] = useState("");
    const [email, setEmail] = useState("");
    const [mobile, setMobile] = useState("");
    const [dob, setDob] = useState("");
    const [isEmailVerified, setIsEmailVerified] = useState(true);

    // Verification States
    const [showVerifyInput, setShowVerifyInput] = useState(false);
    const [otp, setOtp] = useState("");

    // Password States
    const [oldPassword, setOldPassword] = useState("");
    const [newPassword, setNewPassword] = useState("");

    useEffect(() => {
        if (isOpen) {
            // Fetch fresh profile data from API
            api.get<any>('/profile')
                .then(profileData => {
                    setFirstName(profileData.first_name || "");
                    setLastName(profileData.last_name || "");
                    setEmail(profileData.email || "");
                    setMobile(profileData.mobile || "");
                    setDob(profileData.dob || "");
                    setIsEmailVerified(profileData.email_verified);
                    setMessage("");
                    setError("");
                })
                .catch(err => {
                    setError("Failed to load profile: " + err.message);
                });
        }
    }, [isOpen]);

    if (!isOpen || !user) return null;

    const handleVerifyEmail = async (e: React.FormEvent) => {
        e.preventDefault();
        setLoading(true);
        setError("");
        setMessage("");
        try {
            await verifyEmail(user.username, otp);
            setIsEmailVerified(true);
            setShowVerifyInput(false);
            setMessage("Email verified successfully!");
            // Update local user in context
            if (user) login(localStorage.getItem("token") || "", { ...user, email_verified: true });
        } catch (e: any) {
            setError(e.message);
        } finally {
            setLoading(false);
        }
    };

    const handleUpdateProfile = async (e: React.FormEvent) => {
        e.preventDefault();
        setLoading(true);
        setError("");
        setMessage("");

        try {
            await api.patch('/profile', {
                first_name: firstName,
                last_name: lastName,
                email,
                mobile,
                dob
            });
            // Update local context
            const updatedUser = { ...user, first_name: firstName, last_name: lastName, email, mobile, dob: dob };
            // Hack: re-login to update context? Or just manual update?
            // login() takes token. We have it in localStorage.
            const token = localStorage.getItem("token");
            if (token) login(token, updatedUser);

            setMessage("Profile updated successfully.");
        } catch (e: any) {
            setError(e.message);
        } finally {
            setLoading(false);
        }
    };

    const handleUpdatePassword = async (e: React.FormEvent) => {
        e.preventDefault();
        if (newPassword.length < 10) {
            setError("New password must be at least 10 characters.");
            return;
        }
        setLoading(true);
        setError("");
        setMessage("");

        try {
            await api.post('/password', {
                old_password: oldPassword,
                new_password: newPassword
            });
            setMessage("Password updated successfully.");
            setOldPassword("");
            setNewPassword("");
        } catch (e: any) {
            setError(e.message);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="fixed inset-0 bg-black/60 z-[100] flex items-center justify-center backdrop-blur-sm transition-all duration-300">
            <div className="bg-[var(--bg-editor)] p-10 rounded-[2.5rem] shadow-2xl w-[550px] max-w-[95%] max-h-[90vh] overflow-y-auto border border-[var(--border-main)]">
                <div className="flex justify-between items-center mb-8 pb-4 border-b border-[var(--border-main)]">
                    <h2 className="text-2xl font-black flex items-center gap-3 uppercase tracking-tighter text-[var(--accent)]">
                        <User size={24} />
                        Profile Settings
                    </h2>
                    <button onClick={onClose} className="text-[var(--text-secondary)] hover:text-[var(--text-main)] p-2 hover:bg-[var(--hover)] rounded-xl transition-all">
                        <X size={24} />
                    </button>
                </div>

                {message && <div className="bg-green-500/10 text-green-500 border border-green-500/20 p-4 rounded-xl mb-6 text-xs font-bold uppercase tracking-widest text-center">{message}</div>}
                {error && <div className="bg-red-500/10 text-red-500 border border-red-500/20 p-4 rounded-xl mb-6 text-xs font-bold uppercase tracking-widest text-center">{error}</div>}

                <form onSubmit={handleUpdateProfile} className="space-y-6 mb-10 pb-10 border-b border-[var(--border-main)]">
                    <div className="grid grid-cols-2 gap-6">
                        <div className="flex flex-col gap-1.5">
                            <label className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">First Name</label>
                            <input
                                value={firstName}
                                onChange={e => setFirstName(e.target.value)}
                                className="w-full bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                                required
                            />
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <label className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">Last Name</label>
                            <input
                                value={lastName}
                                onChange={e => setLastName(e.target.value)}
                                className="w-full bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                                required
                            />
                        </div>
                    </div>
                    <div>
                        <div className="flex justify-between items-center mb-1.5">
                            <label className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">Email Address</label>
                            {isEmailVerified ? (
                                <span className="text-[8px] font-black text-green-500 bg-green-500/10 px-2 py-0.5 rounded-full border border-green-500/20 tracking-widest">VERIFIED</span>
                            ) : (
                                <span className="text-[8px] font-black text-red-500 bg-red-500/10 px-2 py-0.5 rounded-full border border-red-500/20 tracking-widest">UNVERIFIED</span>
                            )}
                        </div>
                        <div className="flex gap-3">
                            <input
                                type="email"
                                value={email}
                                onChange={e => setEmail(e.target.value)}
                                className="flex-1 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                                required
                            />
                            {!isEmailVerified && !showVerifyInput && (
                                <button
                                    type="button"
                                    onClick={() => setShowVerifyInput(true)}
                                    className="bg-[var(--accent)] text-white px-5 rounded-xl text-[10px] font-black uppercase tracking-widest hover:opacity-90 shadow-lg shadow-blue-500/20"
                                >
                                    Verify
                                </button>
                            )}
                        </div>
                    </div>

                    {showVerifyInput && (
                        <div className="bg-[var(--bg-app)]/50 p-5 rounded-2xl border border-[var(--accent)]/30">
                            <label className="block text-[9px] font-black text-[var(--accent)] uppercase tracking-[0.2em] mb-3">Enter OTP sent to your email</label>
                            <div className="flex gap-3">
                                <input
                                    value={otp}
                                    onChange={e => setOtp(e.target.value)}
                                    placeholder="6-digit code"
                                    className="flex-1 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)]"
                                    maxLength={6}
                                />
                                <button
                                    type="button"
                                    onClick={handleVerifyEmail}
                                    disabled={loading}
                                    className="bg-[var(--accent)] text-white px-6 rounded-xl text-[10px] font-black uppercase tracking-widest hover:opacity-90 shadow-lg shadow-blue-500/20"
                                >
                                    Confirm
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setShowVerifyInput(false)}
                                    className="text-[var(--text-secondary)] hover:text-[var(--text-main)] text-[10px] font-black uppercase px-2"
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    )}
                    <div className="grid grid-cols-2 gap-6">
                        <div className="flex flex-col gap-1.5">
                            <label className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">Mobile</label>
                            <input
                                value={mobile}
                                onChange={e => setMobile(e.target.value)}
                                className="w-full bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                            />
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <label className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">Date of Birth</label>
                            <input
                                type="date"
                                value={dob}
                                onChange={e => setDob(e.target.value)}
                                className="w-full bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                            />
                        </div>
                    </div>
                    <button
                        type="submit"
                        disabled={loading}
                        className="w-full bg-[var(--accent)] text-white px-6 py-4 rounded-xl text-xs font-black uppercase tracking-widest hover:opacity-90 flex items-center justify-center gap-3 shadow-xl shadow-blue-500/20 transition-all"
                    >
                        <Save size={18} /> Update Profile Information
                    </button>
                </form>

                <form onSubmit={handleUpdatePassword} className="space-y-5">
                    <h3 className="text-sm font-black flex items-center gap-2 text-[var(--text-main)] uppercase tracking-widest">
                        <Lock size={18} className="text-[var(--accent)]" /> Security Settings
                    </h3>
                    <div className="space-y-4">
                        <input
                            type="password"
                            placeholder="Current Password"
                            value={oldPassword}
                            onChange={e => setOldPassword(e.target.value)}
                            className="w-full bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                            required
                        />
                        <input
                            type="password"
                            placeholder="New Password (min 10 chars)"
                            value={newPassword}
                            onChange={e => setNewPassword(e.target.value)}
                            className="w-full bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl p-3 text-sm font-bold text-[var(--text-main)] outline-none focus:border-[var(--accent)] transition-all"
                            required
                        />
                    </div>
                    <button
                        type="submit"
                        disabled={loading}
                        className="w-full bg-[var(--bg-app)] border border-[var(--border-main)] text-[var(--text-main)] px-6 py-4 rounded-xl text-xs font-black uppercase tracking-widest hover:bg-[var(--hover)] transition-all"
                    >
                        Update Security Credentials
                    </button>
                </form>
            </div>
        </div>
    );
}
