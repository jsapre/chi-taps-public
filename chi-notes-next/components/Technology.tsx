"use client";

export default function Technology() {
    return (
        <div className="flex-1 p-8 bg-[#111111] m-[10px] rounded-lg shadow-sm overflow-y-auto h-[calc(100vh-100px)]">
            <h1 className="text-3xl font-bold mb-6 text-pink-400">Built with Modern Tech</h1>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6 max-w-5xl">
                <div className="p-6 bg-[#1a1c1e] rounded-lg border border-gray-800">
                    <h2 className="text-xl font-semibold mb-3 text-gray-200">Frontend</h2>
                    <ul className="space-y-2 text-sm text-gray-400">
                        <li><strong className="text-gray-200">Next.js 15</strong>: The power of React with server-side rendering and routing.</li>
                        <li><strong className="text-gray-200">React 19</strong>: Leveraging the latest features of the UI library.</li>
                        <li><strong className="text-gray-200">Tailwind CSS</strong>: Modern utility-first styling for a sleek design.</li>
                        <li><strong className="text-gray-200">Lucide React</strong>: Beautiful and consistent iconography.</li>
                    </ul>
                </div>
                <div className="p-6 bg-[#1a1c1e] rounded-lg border border-gray-800">
                    <h2 className="text-xl font-semibold mb-3 text-gray-200">Backend</h2>
                    <ul className="space-y-2 text-sm text-gray-400">
                        <li><strong className="text-gray-200">Go (Golang)</strong>: High-performance systems programming.</li>
                        <li><strong className="text-gray-200">Chi Router</strong>: Lightweight and idiomatic routing for Go.</li>
                        <li><strong className="text-gray-200">SQLite</strong>: Reliable and fast embedded database.</li>
                        <li><strong className="text-gray-200">FTS5</strong>: Lightning-fast full-text search integration.</li>
                    </ul>
                </div>
                <div className="p-6 bg-[#1a1c1e] rounded-lg border border-gray-800">
                    <h2 className="text-xl font-semibold mb-3 text-gray-200">Security</h2>
                    <ul className="space-y-2 text-sm text-gray-400">
                        <li><strong className="text-gray-200">Argon2</strong>: Industry-standard password hashing.</li>
                        <li><strong className="text-gray-200">JWT</strong>: Secure stateless authentication.</li>
                        <li><strong className="text-gray-200">Session Management</strong>: Robust protection against common web threats.</li>
                    </ul>
                </div>
                <div className="p-6 bg-[#1a1c1e] rounded-lg border border-gray-800">
                    <h2 className="text-xl font-semibold mb-3 text-gray-200">Architecture</h2>
                    <p className="text-sm text-gray-400">
                        A clean separation of concerns between a robust Go API and a responsive Next.js frontend,
                        ensuring scalability and maintainability.
                    </p>
                </div>
            </div>
        </div>
    );
}
