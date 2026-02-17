"use client";

export default function Technology() {
    return (
        <div className="flex-1 p-12 bg-[var(--bg-editor)] border border-[var(--border-main)] m-[10px] rounded-[3rem] shadow-xl overflow-y-auto h-[calc(100vh-20px)] transition-all duration-300">
            <h1 className="text-5xl font-black mb-10 text-[var(--accent)] uppercase tracking-tighter">Technology</h1>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-8 max-w-6xl">
                <div className="p-8 bg-[var(--bg-app)]/50 rounded-3xl border border-[var(--border-main)] shadow-sm hover:border-[var(--accent)] transition-all group">
                    <h2 className="text-xl font-black mb-5 text-[var(--text-main)] uppercase tracking-widest group-hover:text-[var(--accent)] transition-colors">Frontend Stack</h2>
                    <ul className="space-y-3 text-sm text-[var(--text-secondary)]">
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">Next.js 15:</strong> The power of React with SSR.</li>
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">React 19:</strong> The latest React features.</li>
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">Tailwind:</strong> Utility-first styling.</li>
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">Lucide:</strong> Consistent iconography.</li>
                    </ul>
                </div>
                <div className="p-8 bg-[var(--bg-app)]/50 rounded-3xl border border-[var(--border-main)] shadow-sm hover:border-[var(--accent)] transition-all group">
                    <h2 className="text-xl font-black mb-5 text-[var(--text-main)] uppercase tracking-widest group-hover:text-[var(--accent)] transition-colors">Backend Core</h2>
                    <ul className="space-y-3 text-sm text-[var(--text-secondary)]">
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">Go Stdlib:</strong> High-performance HTTP 2.0 compatible routing.</li>
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">Hexagonal:</strong> Clean architecture for maximum testability.</li>
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">SQLite Shards:</strong> Horizontal storage scaling and reliability.</li>
                        <li className="flex gap-2 items-center"><div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)]"></div><strong className="text-[var(--text-main)] font-black uppercase text-[10px] tracking-widest w-24 shrink-0">FTS5:</strong> Instant full-text search integrated with search highlights.</li>
                    </ul>
                </div>
                <div className="p-8 bg-[var(--bg-app)]/50 rounded-3xl border border-[var(--border-main)] shadow-sm hover:border-[var(--accent)] transition-all group lg:col-span-2">
                    <h2 className="text-xl font-black mb-5 text-[var(--text-main)] uppercase tracking-widest group-hover:text-[var(--accent)] transition-colors">Security Architecture</h2>
                    <p className="text-sm text-[var(--text-secondary)] font-medium mb-4">
                        A defense-in-depth security model ensuring privacy and protection at every layer.
                    </p>
                    <div className="flex flex-wrap gap-4">
                        <span className="px-3 py-1 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-full text-[10px] font-black uppercase text-[var(--accent)] tracking-widest">AES-256-GCM Encryption</span>
                        <span className="px-3 py-1 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-full text-[10px] font-black uppercase text-[var(--accent)] tracking-widest">PBKDF2 Key Derivation</span>
                        <span className="px-3 py-1 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-full text-[10px] font-black uppercase text-[var(--accent)] tracking-widest">Bcrypt Pwd Hashing</span>
                        <span className="px-3 py-1 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-full text-[10px] font-black uppercase text-[var(--accent)] tracking-widest">JWT Auth</span>
                        <span className="px-3 py-1 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-full text-[10px] font-black uppercase text-[var(--accent)] tracking-widest">Rate Limiting</span>
                        <span className="px-3 py-1 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-full text-[10px] font-black uppercase text-[var(--accent)] tracking-widest">SSL In-Flight Encryption</span>
                    </div>
                </div>
            </div>
        </div>
    );
}
