"use client";

import { useState, useEffect } from "react";
import { useAuth } from "@/context/AuthContext";
import { api } from "@/lib/api";
import { X, User, Lock, Mail, Smartphone, Calendar, CheckCircle } from "lucide-react";

export default function AuthOverlay() {
    const { loginUser, registerUser, verifyEmail, user } = useAuth();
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
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
            <div className="bg-white p-8 rounded-lg shadow-xl w-[400px] max-w-full max-h-[90vh] overflow-y-auto">
                <h2 className="text-2xl font-bold text-[var(--primary)] text-center mb-6">ChiNotes</h2>

                {/* Tabs */}
                <div className="flex bg-gray-100 p-1 rounded-lg mb-6">
                    <button
                        onClick={() => { setActiveTab("login"); setError(""); }}
                        className={`flex-1 py-2 text-sm font-semibold rounded-md transition-all ${activeTab === "login" ? "bg-white text-[var(--primary)] shadow-sm" : "text-gray-500 hover:text-gray-700"}`}
                    >
                        Login
                    </button>
                    <button
                        onClick={() => { setActiveTab("register"); setError(""); }}
                        className={`flex-1 py-2 text-sm font-semibold rounded-md transition-all ${activeTab === "register" ? "bg-white text-[var(--primary)] shadow-sm" : "text-gray-500 hover:text-gray-700"}`}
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
                    <form onSubmit={handleLogin} className="space-y-4">
                        <div className="relative">
                            <User size={18} className="absolute left-3 top-3 text-gray-400" />
                            <input
                                type="text"
                                placeholder="Username"
                                className="w-full pl-10 pr-4 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none"
                                value={username}
                                onChange={e => setUsername(e.target.value)}
                                required
                            />
                        </div>
                        <div className="relative">
                            <Lock size={18} className="absolute left-3 top-3 text-gray-400" />
                            <input
                                type="password"
                                placeholder="Password"
                                className="w-full pl-10 pr-4 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none"
                                value={password}
                                onChange={e => setPassword(e.target.value)}
                                required
                            />
                        </div>
                        <button
                            type="submit"
                            disabled={loading}
                            className="w-full bg-[var(--primary)] text-white py-2 rounded font-bold hover:opacity-90 transition-opacity disabled:opacity-50"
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
                                <label className="block text-xs font-semibold text-gray-500 mb-1">First Name</label>
                                <input
                                    type="text"
                                    className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={firstName}
                                    onChange={e => setFirstName(e.target.value)}
                                    required
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-gray-500 mb-1">Last Name</label>
                                <input
                                    type="text"
                                    className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={lastName}
                                    onChange={e => setLastName(e.target.value)}
                                    required
                                />
                            </div>
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">Username</label>
                            <input
                                type="text"
                                className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                value={username}
                                onChange={e => setUsername(e.target.value)}
                                required
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">Email</label>
                            <input
                                type="email"
                                className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                value={email}
                                onChange={e => setEmail(e.target.value)}
                                required
                            />
                        </div>
                        <div>
                            <label className="block text-xs font-semibold text-gray-500 mb-1">Password</label>
                            <input
                                type="password"
                                className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                value={password}
                                onChange={e => setPassword(e.target.value)}
                                required
                            />
                        </div>
                        <div className="grid grid-cols-2 gap-4">
                            <div>
                                <label className="block text-xs font-semibold text-gray-500 mb-1">Mobile</label>
                                <input
                                    type="text"
                                    className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={mobile}
                                    onChange={e => setMobile(e.target.value)}
                                />
                            </div>
                            <div>
                                <label className="block text-xs font-semibold text-gray-500 mb-1">Date of Birth</label>
                                <input
                                    type="date"
                                    className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={dob}
                                    onChange={e => setDob(e.target.value)}
                                />
                            </div>
                        </div>

                        <div className="p-3 bg-gray-50 rounded border border-gray-200">
                            <label className="block text-xs font-semibold text-gray-500 mb-2">Are you human? Solve: {captcha.q}</label>
                            <input
                                type="number"
                                placeholder="Answer"
                                className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                value={captchaInput}
                                onChange={e => setCaptchaInput(e.target.value)}
                                required
                            />
                        </div>

                        <button
                            type="submit"
                            disabled={loading}
                            className="w-full bg-[var(--primary)] text-white py-2 rounded font-bold hover:opacity-90 transition-opacity disabled:opacity-50 mt-2"
                        >
                            {loading ? "Registering..." : "Create Account"}
                        </button>
                    </form>
                )}
            </div>
        </div>
    );
}
