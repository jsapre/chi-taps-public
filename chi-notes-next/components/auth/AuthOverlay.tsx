"use client";

import { useState } from "react";
import { useAuth } from "@/context/AuthContext";
import { X, User, Lock, Mail, Smartphone, Calendar, CheckCircle } from "lucide-react";

export default function AuthOverlay() {
    const { loginUser, registerUser, user } = useAuth();
    const [activeTab, setActiveTab] = useState<"login" | "register">("login");
    const [error, setError] = useState("");
    const [loading, setLoading] = useState(false);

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

    if (user) return null; // Don't show if logged in

    const handleLogin = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        setLoading(true);
        try {
            await loginUser({ username, password });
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
        if (!humanVerified) {
            setError("Please verify you are human.");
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
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center">
            <div className="bg-white p-8 rounded-lg shadow-xl w-[350px] max-w-[90%]">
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
                    </form>
                ) : (
                    <form onSubmit={handleRegister} className="space-y-3">
                        <div className="flex gap-2">
                            <div className="flex-1">
                                <input
                                    type="text"
                                    placeholder="First Name"
                                    className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={firstName}
                                    onChange={e => setFirstName(e.target.value)}
                                    required
                                />
                            </div>
                            <div className="flex-1">
                                <input
                                    type="text"
                                    placeholder="Last Name"
                                    className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={lastName}
                                    onChange={e => setLastName(e.target.value)}
                                    required
                                />
                            </div>
                        </div>
                        <input
                            type="text"
                            placeholder="Username"
                            className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                            value={username}
                            onChange={e => setUsername(e.target.value)}
                            required
                        />
                        <input
                            type="email"
                            placeholder="Email"
                            className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                            value={email}
                            onChange={e => setEmail(e.target.value)}
                            required
                        />
                        <input
                            type="password"
                            placeholder="Password"
                            className="w-full px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                            value={password}
                            onChange={e => setPassword(e.target.value)}
                            required
                        />
                        <div className="flex gap-2">
                            <input
                                type="text"
                                placeholder="Mobile"
                                className="flex-1 px-3 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                value={mobile}
                                onChange={e => setMobile(e.target.value)}
                            />
                            <div className="flex-1 relative">
                                <Calendar size={14} className="absolute left-2 top-3 text-gray-400 pointer-events-none" />
                                <input
                                    type="date"
                                    placeholder="DOB"
                                    className="w-full pl-7 pr-2 py-2 border border-gray-300 rounded focus:border-[var(--primary)] focus:outline-none text-sm"
                                    value={dob}
                                    onChange={e => setDob(e.target.value)}
                                />
                            </div>
                        </div>

                        <div className="flex items-center gap-2 mt-2">
                            <input
                                type="checkbox"
                                id="human-check"
                                checked={humanVerified}
                                onChange={e => setHumanVerified(e.target.checked)}
                                className="cursor-pointer"
                            />
                            <label htmlFor="human-check" className="text-sm text-gray-600 cursor-pointer select-none">
                                I am a human
                            </label>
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
