"use client";

import { useState, useEffect } from "react";
import { useAuth } from "@/context/AuthContext";
import { api } from "@/lib/api";
import { X, User, Lock, Mail, Smartphone, Calendar, CheckCircle } from "lucide-react";

export default function AuthOverlay() {
    const { loginUser, registerUser, verifyEmail, user, setShowAuthModal } = useAuth();
    const [activeTab, setActiveTab] = useState<"login" | "register">("login");
    const [error, setError] = useState("");
    const [loading, setLoading] = useState(false);
    const [showVerification, setShowVerification] = useState(false);
    const [otp, setOtp] = useState("");
    const [verificationUsername, setVerificationUsername] = useState("");

    // Form States
    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");

    // Register fields
    const [firstName, setFirstName] = useState("");
    const [lastName, setLastName] = useState("");
    const [email, setEmail] = useState("");
    const [mobile, setMobile] = useState("");
    const [dob, setDob] = useState("");
    const [humanVerified, setHumanVerified] = useState(false);
    const [captcha, setCaptcha] = useState({ q: "", a: 0 });
    const [captchaInput, setCaptchaInput] = useState("");

    const generateCaptcha = () => {
        const a = Math.floor(Math.random() * 10) + 1;
        const b = Math.floor(Math.random() * 10) + 1;
        setCaptcha({ q: `${a} + ${b} = ?`, a: a + b });
    };

    useEffect(() => {
        generateCaptcha();
    }, []);

    useEffect(() => {
        setError("");
        setCaptchaInput("");
        setOtp("");
        setShowVerification(false);
    }, [activeTab]);

    if (user) return null; // Don't show if logged in

    const handleLogin = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        setLoading(true);
        try {
            await loginUser({ username, password });
            setShowAuthModal(false);
        } catch (err: any) {
            if (err.message === "email not verified") {
                setShowVerification(true);
                setVerificationUsername(username);
                setError("Please verify your email to continue.");
            } else {
                setError(err.message);
            }
        } finally {
            setLoading(false);
        }
    };

    const handleVerify = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        setLoading(true);
        try {
            await verifyEmail(verificationUsername, otp);
            alert("Email verified successfully! You can now login.");
            setShowVerification(false);
            setError("");
        } catch (err: any) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    };

    const handleRegister = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");

        // Constraints
        if (password.length < 10) {
            setError("Password must be at least 10 characters long.");
            return;
        }
        if (!/^[a-zA-Z0-9._-]+$/.test(username)) {
            setError("Username can only contain letters, numbers, dots, dashes and underscores.");
            return;
        }
        if (parseInt(captchaInput) !== captcha.a) {
            setError("Human verification failed. Please check the sum.");
            generateCaptcha();
            return;
        }

        setLoading(true);
        try {
            await registerUser({
                username,
                password,
                first_name: firstName,
                last_name: lastName,
                email,
                mobile,
                dob,
                human_token: "human-verified" // Mocking the token logic
            });
            alert("Registration successful! Please login.");
            setActiveTab("login");
        } catch (err: any) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="fixed inset-0 bg-black/70 z-[100] flex items-center justify-center p-4 backdrop-blur-sm">
            <div className="bg-[var(--bg-editor)] border border-[var(--border-main)] p-8 rounded-2xl shadow-2xl w-[400px] max-w-full max-h-[90vh] overflow-y-auto relative">
                <button
                    onClick={() => setShowAuthModal(false)}
                    className="absolute top-4 right-4 text-[var(--text-secondary)] hover:text-[var(--text-main)] transition-colors"
                >
                    <X size={24} />
                </button>

                <h2 className="text-3xl font-black text-[var(--accent)] text-center mb-8 tracking-tight">ChiNotes</h2>

                {/* Tabs */}
                <div className="flex bg-[var(--bg-app)] p-1.5 rounded-xl mb-8 border border-[var(--border-main)]">
                    <button
                        onClick={() => { setActiveTab("login"); setError(""); }}
                        className={`flex-1 py-2.5 text-sm font-bold rounded-lg transition-all ${activeTab === "login" ? "bg-[var(--accent)] text-white shadow-lg" : "text-[var(--text-secondary)] hover:text-[var(--text-main)]"}`}
                    >
                        Login
                    </button>
                    <button
                        onClick={() => { setActiveTab("register"); setError(""); }}
                        className={`flex-1 py-2.5 text-sm font-bold rounded-lg transition-all ${activeTab === "register" ? "bg-[var(--accent)] text-white shadow-lg" : "text-[var(--text-secondary)] hover:text-[var(--text-main)]"}`}
                    >
                        Register
                    </button>
                </div>

                {error && (
                    <div className="bg-red-50 text-red-600 text-sm p-3 rounded mb-4 border border-red-200">
                        {error}
                    </div>
                )}

                {activeTab === "login" ? (
                    <form onSubmit={handleLogin} className="space-y-5">
                        <div className="relative">
                            <User size={18} className="absolute left-3.5 top-3.5 text-[var(--text-secondary)]" />
                            <input
                                type="text"
                                placeholder="Username"
                                className="w-full pl-11 pr-4 py-3 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none transition-all"
                                value={username}
                                onChange={e => setUsername(e.target.value)}
                                required
                            />
                        </div>
                        <div className="relative">
                            <Lock size={18} className="absolute left-3.5 top-3.5 text-[var(--text-secondary)]" />
                            <input
                                type="password"
                                placeholder="Password"
                                className="w-full pl-11 pr-4 py-3 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none transition-all"
                                value={password}
                                onChange={e => setPassword(e.target.value)}
                                required
                            />
                        </div>
                        <button
                            type="submit"
                            disabled={loading}
                            className="w-full bg-[var(--accent)] text-white py-3 rounded-xl font-black hover:opacity-90 transition-all shadow-lg shadow-blue-500/20 disabled:opacity-50 mt-2 uppercase tracking-wider"
                        >
                            {loading ? "Logging in..." : "Login"}
                        </button>

                        {showVerification && (
                            <div className="mt-6 p-4 bg-blue-50 rounded border border-blue-200">
                                <h3 className="text-sm font-bold text-blue-800 mb-2">Email Verification</h3>
                                <p className="text-xs text-blue-600 mb-3">Enter the 6-digit code sent to your email.</p>
                                <div className="space-y-3">
                                    <input
                                        type="text"
                                        placeholder="Verification Code"
                                        className="w-full px-3 py-2 border border-blue-300 rounded focus:border-blue-500 focus:outline-none text-sm"
                                        value={otp}
                                        onChange={e => setOtp(e.target.value)}
                                        maxLength={6}
                                        required
                                    />
                                    <button
                                        onClick={handleVerify}
                                        disabled={loading}
                                        className="w-full bg-blue-600 text-white py-2 rounded text-sm font-bold hover:bg-blue-700 transition-colors"
                                    >
                                        Verify Email
                                    </button>
                                    <button
                                        onClick={() => setShowVerification(false)}
                                        className="w-full text-xs text-blue-600 hover:underline"
                                    >
                                        Back to Login
                                    </button>
                                </div>
                            </div>
                        )}
                    </form>
                ) : (
                    <form onSubmit={handleRegister} className="space-y-4">
                        <div className="grid grid-cols-2 gap-4">
                            <div>
                                <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">First Name</label>
                                <input
                                    type="text"
                                    className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                    value={firstName}
                                    onChange={e => setFirstName(e.target.value)}
                                    required
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">Last Name</label>
                                <input
                                    type="text"
                                    className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                    value={lastName}
                                    onChange={e => setLastName(e.target.value)}
                                    required
                                />
                            </div>
                        </div>
                        <div>
                            <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">Username</label>
                            <input
                                type="text"
                                className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                value={username}
                                onChange={e => setUsername(e.target.value)}
                                required
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">Email Address</label>
                            <input
                                type="email"
                                className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                value={email}
                                onChange={e => setEmail(e.target.value)}
                                required
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">Password (Min 10 chars)</label>
                            <input
                                type="password"
                                className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                value={password}
                                onChange={e => setPassword(e.target.value)}
                                required
                            />
                        </div>
                        <div className="grid grid-cols-2 gap-4">
                            <div>
                                <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">Mobile</label>
                                <input
                                    type="text"
                                    className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                    value={mobile}
                                    onChange={e => setMobile(e.target.value)}
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-bold text-[var(--text-secondary)] mb-1.5 ml-1">Date of Birth</label>
                                <input
                                    type="date"
                                    className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                    value={dob}
                                    onChange={e => setDob(e.target.value)}
                                />
                            </div>
                        </div>

                        <div className="p-4 bg-[var(--bg-app)] rounded-xl border border-[var(--border-main)]">
                            <label className="block text-xs font-bold text-[var(--text-secondary)] mb-2.5 ml-1">Are you human? Solve: {captcha.q}</label>
                            <input
                                type="number"
                                placeholder="Answer"
                                className="w-full px-4 py-2.5 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl text-[var(--text-main)] focus:border-[var(--accent)] focus:outline-none text-sm transition-all"
                                value={captchaInput}
                                onChange={e => setCaptchaInput(e.target.value)}
                                required
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={loading}
                            className="w-full bg-[var(--accent)] text-white py-3 rounded-xl font-black hover:opacity-90 transition-all shadow-lg shadow-blue-500/20 disabled:opacity-50 mt-4 uppercase tracking-wider"
                        >
                            {loading ? "Registering..." : "Create Account"}
                        </button>
                    </form>
                )}
            </div>
        </div>
    );
}
