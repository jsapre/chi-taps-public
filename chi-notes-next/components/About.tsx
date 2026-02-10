"use client";

export default function About() {
    return (
        <div className="flex-1 p-12 bg-[var(--bg-editor)] border border-[var(--border-main)] m-[10px] rounded-[3rem] shadow-xl overflow-y-auto h-[calc(100vh-20px)] transition-all duration-300">
            <h1 className="text-5xl font-black mb-10 text-[var(--accent)] uppercase tracking-tighter">About ChiNotes</h1>
            <div className="space-y-8 text-[var(--text-secondary)] leading-relaxed max-w-4xl text-lg font-medium">
                <p>
                    <strong className="text-[var(--text-main)] font-black uppercase">ChiNotes</strong> is a secure, fast, and light-weight notes application designed for maximum productivity.
                    It allows you to organize your thoughts in folders, search through your notes with full-text search,
                    and manage your storage efficiently.
                </p>
                <div className="p-8 bg-[var(--bg-app)]/50 rounded-3xl border border-[var(--border-main)] shadow-inner">
                    <h2 className="text-2xl font-black mb-6 text-[var(--text-main)] uppercase tracking-tight">Key Features</h2>
                    <ul className="grid grid-cols-1 md:grid-cols-2 gap-6">
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Folder Organization</strong>
                            <span className="text-sm opacity-80">Categorize your notes systematically and elegantly.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Full-Text Search</strong>
                            <span className="text-sm opacity-80">Find anything instantly across all your notes.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Keyword Tagging</strong>
                            <span className="text-sm opacity-80">Use keywords to filter and organize content.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Auth & Sync</strong>
                            <span className="text-sm opacity-80">Your data is secured and synced in real-time.</span>
                        </li>
                    </ul>
                </div>
                <p className="italic opacity-60 text-sm">
                    Our mission is to provide a distraction-free environment for your digital garden.
                    Whether you're jotting down quick ideas or building a complex knowledge base,
                    ChiNotes is built to keep up with your pace.
                </p>
            </div>
        </div>
    );
}
