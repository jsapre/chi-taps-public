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
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center">
            <div className="bg-white p-6 rounded-lg shadow-xl w-[500px] max-w-[95%] max-h-[90vh] overflow-y-auto">
                <div className="flex justify-between items-center mb-6">
                    <h2 className="text-xl font-bold flex items-center gap-2">
                        <User size={20} />
                        User Profile
                    </h2>
                    <button onClick={onClose} className="text-gray-400 hover:text-gray-600">
                        <X size={20} />
                    </button>
                </div>

                {message && <div className="bg-green-50 text-green-600 p-3 rounded mb-4 text-sm">{message}</div>}
                {error && <div className="bg-red-50 text-red-600 p-3 rounded mb-4 text-sm">{error}</div>}

                <form onSubmit={handleUpdateProfile} className="space-y-4 mb-8 border-b pb-8">
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">First Name</label>
                            <input
                                value={firstName}
                                onChange={e => setFirstName(e.target.value)}
                                className="w-full border rounded p-2 text-sm"
                                required
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">Last Name</label>
                            <input
                                value={lastName}
                                onChange={e => setLastName(e.target.value)}
                                className="w-full border rounded p-2 text-sm"
                                required
                            />
                        </div>
                    </div>
                    <div>
                        <div className="flex justify-between items-center mb-1">
                            <label className="block text-xs font-semibold text-gray-500">Email</label>
                            {isEmailVerified ? (
                                <span className="text-[10px] font-bold text-green-600 bg-green-50 px-1 rounded">VERIFIED</span>
                            ) : (
                                <span className="text-[10px] font-bold text-red-600 bg-red-50 px-1 rounded">UNVERIFIED</span>
                            )}
                        </div>
                        <div className="flex gap-2">
                            <input
                                type="email"
                                value={email}
                                onChange={e => setEmail(e.target.value)}
                                className="flex-1 border rounded p-2 text-sm"
                                required
                            />
                            {!isEmailVerified && !showVerifyInput && (
                                <button
                                    type="button"
                                    onClick={() => setShowVerifyInput(true)}
                                    className="bg-blue-600 text-white px-3 py-1 rounded text-xs font-bold hover:opacity-90"
                                >
                                    Verify
                                </button>
                            )}
                        </div>
                    </div>

                    {showVerifyInput && (
                        <div className="bg-blue-50 p-3 rounded border border-blue-200">
                            <label className="block text-xs font-semibold text-blue-700 mb-2">Enter OTP sent to your email</label>
                            <div className="flex gap-2">
                                <input
                                    value={otp}
                                    onChange={e => setOtp(e.target.value)}
                                    placeholder="6-digit code"
                                    className="flex-1 border rounded p-2 text-sm"
                                    maxLength={6}
                                />
                                <button
                                    type="button"
                                    onClick={handleVerifyEmail}
                                    disabled={loading}
                                    className="bg-blue-600 text-white px-4 py-2 rounded text-sm font-bold hover:opacity-90"
                                >
                                    Confirm
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setShowVerifyInput(false)}
                                    className="text-gray-500 text-xs"
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    )}
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">Mobile</label>
                            <input
                                value={mobile}
                                onChange={e => setMobile(e.target.value)}
                                className="w-full border rounded p-2 text-sm"
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">Date of Birth</label>
                            <input
                                type="date"
                                value={dob}
                                onChange={e => setDob(e.target.value)}
                                className="w-full border rounded p-2 text-sm"
                            />
                        </div>
                    </div>
                    <button
                        type="submit"
                        disabled={loading}
                        className="bg-[var(--primary)] text-white px-4 py-2 rounded text-sm font-bold hover:opacity-90 flex items-center gap-2"
                    >
                        <Save size={16} /> Update Profile
                    </button>
                </form>

                <form onSubmit={handleUpdatePassword} className="space-y-4">
                    <h3 className="font-semibold flex items-center gap-2 text-gray-700">
                        <Lock size={16} /> Change Password
                    </h3>
                    <div>
                        <input
                            type="password"
                            placeholder="Current Password"
                            value={oldPassword}
                            onChange={e => setOldPassword(e.target.value)}
                            className="w-full border rounded p-2 text-sm"
                            required
                        />
                    </div>
                    <div>
                        <input
                            type="password"
                            placeholder="New Password (min 10 chars)"
                            value={newPassword}
                            onChange={e => setNewPassword(e.target.value)}
                            className="w-full border rounded p-2 text-sm"
                            required
                        />
                    </div>
                    <button
                        type="submit"
                        disabled={loading}
                        className="bg-gray-800 text-white px-4 py-2 rounded text-sm font-bold hover:opacity-90"
                    >
                        Update Password
                    </button>
                </form>
            </div>
        </div>
    );
}
