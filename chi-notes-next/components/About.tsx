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
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Secure Onboarding</strong>
                            <span className="text-sm opacity-80">Registration and email verification via OTP for guaranteed identity.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Seamless Access</strong>
                            <span className="text-sm opacity-80">Unified login system for all your secure note-taking operations.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Elegant Organization</strong>
                            <span className="text-sm opacity-80">Sophisticated folder management: create, rename, and delete with ease.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Powerful Note Ops</strong>
                            <span className="text-sm opacity-80">Full CRUD support, including multi-select for move and bulk delete.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Real-time Analytics</strong>
                            <span className="text-sm opacity-80">Live byte and word counts displayed instantly during the editing process.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Binary Support</strong>
                            <span className="text-sm opacity-80">Fully supported binary note upload and download alongside text content.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Advanced Search</strong>
                            <span className="text-sm opacity-80">FTS, keyword tagging, and search by date range for instant retrieval.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Visual Clarity</strong>
                            <span className="text-sm opacity-80">Search terms are highlighted directly within note contents for speed.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Maximizing Focus</strong>
                            <span className="text-sm opacity-80">Collapsible side panels provide more dedicated area for reading and editing.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Adaptive UI</strong>
                            <span className="text-sm opacity-80">Full native support for both dark and light high-contrast themes.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Resource Tracking</strong>
                            <span className="text-sm opacity-80">Update your profile and monitor storage usage/quota in real-time.</span>
                        </li>
                        <li className="flex flex-col gap-1">
                            <strong className="text-[var(--accent)] font-black uppercase text-xs tracking-widest">Performance First</strong>
                            <span className="text-sm opacity-80">Blazing fast FTS with in situ encryption for both binary and text notes.</span>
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
