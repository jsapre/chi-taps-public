"use client";

export default function About() {
    return (
        <div className="flex-1 p-8 bg-[#111111] m-[10px] rounded-lg shadow-sm overflow-y-auto h-[calc(100vh-100px)]">
            <h1 className="text-3xl font-bold mb-6 text-blue-400">About ChiNotes</h1>
            <div className="space-y-4 text-gray-300 leading-relaxed max-w-3xl">
                <p>
                    <strong>ChiNotes</strong> is a secure, fast, and lightweight notes application designed for productivity.
                    It allows you to organize your thoughts in folders, search through your notes with full-text search,
                    and manage your storage efficiently.
                </p>
                <p>
                    Our mission is to provide a distraction-free environment for your digital garden.
                    Whether you're jotting down quick ideas or building a complex knowledge base,
                    ChiNotes is built to keep up with your pace.
                </p>
                <div className="mt-8 p-6 bg-[#1a1c1e] rounded-lg border border-gray-800">
                    <h2 className="text-xl font-semibold mb-3 text-blue-300">Key Features</h2>
                    <ul className="list-disc list-inside space-y-2 text-gray-400">
                        <li><strong className="text-gray-200">Folder Organization</strong>: Categorize your notes systematically.</li>
                        <li><strong className="text-gray-200">Full-Text Search</strong>: Find anything instantly across all your notes.</li>
                        <li><strong className="text-gray-200">Keyword Tagging</strong>: Use keywords to filter and organize content.</li>
                        <li><strong className="text-gray-200">Binary Support</strong>: Upload and manage files alongside your text notes.</li>
                        <li><strong className="text-gray-200">Secure by Design</strong>: Your data is protected with modern security practices.</li>
                    </ul>
                </div>
            </div>
        </div>
    );
}
