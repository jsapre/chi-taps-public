"use client";

import { useState, useEffect, useRef } from "react";
import { Note } from "@/lib/types";
import { api } from "@/lib/api";

type EditorProps = {
    note: Note | null;
    onSave: (note: Note) => void;
    onDelete: (id: string) => void;
    folderId: string | null;
    isDirty: boolean;
    setIsDirty: (dirty: boolean) => void;
};

export default function Editor({ note, onSave, onDelete, folderId, isDirty, setIsDirty }: EditorProps) {
    const [title, setTitle] = useState("");
    const [body, setBody] = useState("");
    const [keywords, setKeywords] = useState("");
    const [isSaving, setIsSaving] = useState(false);
    const [isLoading, setIsLoading] = useState(false);
    const textareaRef = useRef<HTMLTextAreaElement>(null);

    // Sync state when note changes
    useEffect(() => {
        if (note) {
            // If note doesn't have body_text (from list), fetch full note
            if (!note.body_text && !note.is_binary && !note.id.startsWith('new-')) {
                setIsLoading(true);
                api.get<Note>(`/notes/${note.id}`)
                    .then(fullNote => {
                        setTitle(fullNote.title || "");
                        setBody(fullNote.body_text || "");
                        setKeywords(fullNote.keywords || "");
                        setIsLoading(false);
                    })
                    .catch(err => {
                        console.error("Failed to fetch note body:", err);
                        setTitle(note.title || "");
                        setBody("");
                        setKeywords(note.keywords || "");
                        setIsLoading(false);
                    });
            } else {
                setTitle(note.title || "");
                setBody(note.body_text || "");
                setKeywords(note.keywords || "");
            }
        } else {
            setTitle("");
            setBody("");
            setKeywords("");
        }
        setIsDirty(false);
    }, [note]);

    // Auto-resize textarea
    useEffect(() => {
        if (textareaRef.current) {
            textareaRef.current.style.height = "auto";
            textareaRef.current.style.height = `${textareaRef.current.scrollHeight}px`;
        }
    }, [body, note]);

    if (!note && !folderId) {
        return (
            <main className="flex-1 bg-[var(--bg-editor)] border border-[var(--border-main)] m-[10px_10px_10px_0] rounded-[2.5rem] p-10 flex flex-col shadow-sm h-screen items-center justify-center text-[var(--text-secondary)] font-bold uppercase tracking-widest opacity-50">
                Select a folder to create a note or select an existing note.
            </main>
        )
    }

    if (!note) {
        return (
            <main className="flex-1 bg-[var(--bg-editor)] border border-[var(--border-main)] m-[10px_10px_10px_0] rounded-[2.5rem] p-10 flex flex-col shadow-sm h-screen items-center justify-center text-[var(--text-secondary)] font-bold uppercase tracking-widest opacity-50">
                Select a note to edit
            </main>
        );
    }

    if (isLoading) {
        return (
            <main className="flex-1 bg-[var(--bg-editor)] border border-[var(--border-main)] m-[10px_10px_10px_0] rounded-[2.5rem] p-10 flex flex-col shadow-sm h-screen items-center justify-center text-[var(--text-secondary)] font-bold uppercase tracking-widest opacity-50">
                <div className="animate-pulse">Loading note...</div>
            </main>
        );
    }

    const handleSave = async () => {
        setIsSaving(true);
        try {
            const payload = {
                title,
                body_text: body,
                keywords: keywords,
                folder_id: note.folder_id,
                is_binary: note.is_binary
            };

            let savedNote: Note;
            if (note.id.startsWith('new-')) {
                // Create
                savedNote = await api.post<Note>('/notes', payload);
            } else {
                // Update
                savedNote = await api.patch<Note>(`/notes/${note.id}`, payload);
            }
            onSave(savedNote);
            // Updating props will trigger useEffect, but we need to ensure local state is preserved or synced correctly.
            // Actually, if we update 'note' prop, the useEffect at line 22 runs.
            // If 'savedNote' has empty body (which it shouldn't), that's a backend issue.
            // BUT, wait. 'handleNoteSaved' in page.tsx updates 'selectedNote'.
            // Then 'Editor' re-renders with new 'note' prop.
            // Then useEffect runs: setTitle(note.title), setBody(note.body_text).
            // If backend returns empty body, it clears it.
            // Check if backend returns body. Previous debugging said: "UpdateNote handler was not returning a JSON body".
            // That was fixed? "Return updated note in UpdateNote handler." - Yes.
            // Maybe the issue is state race condition.
            // Let's rely on local state if IDs match? No, successful save should be truth.
            // Let's fix the Date issue first.
            setIsDirty(false);
        } catch (e) {
            alert('Failed to save: ' + (e as Error).message);
        } finally {
            setIsSaving(false);
        }
    };

    const handleDelete = async () => {
        if (confirm('Are you sure you want to delete this note?')) {
            if (!note.id.startsWith('new-')) {
                await api.del(`/notes/${note.id}`);
            }
            onDelete(note.id);
        }
    };

    return (
        <div className="flex-1 bg-[var(--bg-editor)] border border-[var(--border-main)] m-[10px_10px_10px_0] rounded-[2.5rem] p-10 flex flex-col shadow-sm min-h-full transition-colors duration-300">
            <div className="flex gap-6 items-start mb-8">
                <div className="flex-1 space-y-6">
                    {/* Title Row */}
                    <div className="flex items-center gap-6">
                        <label className="text-[var(--text-main)] font-black text-xl min-w-[100px] uppercase tracking-tighter">Title</label>
                        <input
                            type="text"
                            placeholder="Title..."
                            value={title || ""}
                            maxLength={100}
                            onChange={e => { setTitle(e.target.value); setIsDirty(true); }}
                            className="flex-1 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl px-4 py-2 text-[var(--text-main)] outline-none focus:border-[var(--accent)] font-bold transition-all"
                        />
                    </div>
                    {/* Keywords Row */}
                    <div className="flex items-center gap-6">
                        <label className="text-[var(--text-main)] font-black text-xl min-w-[100px] uppercase tracking-tighter">Keywords</label>
                        <input
                            type="text"
                            placeholder="Keywords..."
                            value={keywords || ""}
                            maxLength={100}
                            onChange={e => { setKeywords(e.target.value); setIsDirty(true); }}
                            className="flex-1 bg-[var(--bg-input)] border border-[var(--border-main)] rounded-xl px-4 py-2 text-[var(--text-main)] outline-none focus:border-[var(--accent)] font-medium max-w-[600px] transition-all"
                        />
                    </div>
                </div>

                {/* Status/Time Box */}
                <div className="bg-[var(--bg-input)] border border-[var(--border-main)] rounded-2xl p-4 min-w-[220px] h-[120px] flex flex-col items-center justify-center text-center shadow-sm">
                    <div className="text-[10px] font-mono text-[var(--text-secondary)] mb-4">
                        {note.updated_at && note.updated_at !== "0001-01-01T00:00:00Z" ? new Date(note.updated_at).toLocaleString() : 'New Draft'}
                    </div>
                    <div className="flex gap-3">
                        <button
                            onClick={handleSave}
                            disabled={!isDirty || isSaving}
                            className="px-6 py-2.5 bg-[var(--accent)] text-white rounded-xl text-xs font-black hover:opacity-90 disabled:opacity-30 transition-all shadow-lg shadow-blue-500/20 uppercase tracking-widest"
                        >
                            {isSaving ? 'SAVING...' : 'SAVE'}
                        </button>
                        <button
                            onClick={handleDelete}
                            className="px-6 py-2.5 bg-red-600 text-white rounded-xl text-xs font-black hover:bg-red-700 transition-all shadow-lg shadow-red-500/20 uppercase tracking-widest"
                        >
                            DELETE
                        </button>
                    </div>
                    {isDirty && <div className="mt-2 text-[9px] font-black text-amber-500 italic uppercase tracking-tighter">UNSAVED CHANGES</div>}
                </div>
            </div>

            {/* Main Body Area */}
            <div className="flex-1 bg-[var(--bg-input)] border-2 border-[#D97706] rounded-3xl p-8 flex flex-col shadow-inner overflow-hidden relative min-h-[400px]">
                {note.is_binary ? (
                    <div className="flex-1 flex flex-col items-center justify-center bg-[var(--bg-app)] border border-dashed border-[var(--border-main)] rounded-2xl">
                        <span className="text-[var(--text-secondary)] mb-6 text-center px-4 font-bold uppercase tracking-tight">
                            Binary file ({note.mime_type || 'Unknown Type'})
                            <br />
                            <span className="text-[10px] opacity-50">Preview not available.</span>
                        </span>
                        <button
                            onClick={() => api.download(`/notes/${note.id}/download`, note.title || 'download')}
                            className="bg-[#D97706] text-white px-8 py-3 rounded-xl font-black hover:bg-amber-600 transition-all shadow-xl uppercase tracking-widest"
                        >
                            DOWNLOAD FILE
                        </button>
                    </div>
                ) : (
                    <>
                        <textarea
                            ref={textareaRef}
                            className="w-full h-full resize-none outline-none text-lg leading-relaxed bg-transparent text-[var(--text-main)] placeholder-[var(--text-secondary)] font-medium"
                            placeholder="Start typing your note..."
                            value={body || ""}
                            onChange={e => { setBody(e.target.value); setIsDirty(true); }}
                        ></textarea>

                        <div className="absolute top-6 right-8 flex gap-6 text-[11px] font-black text-[var(--accent)] uppercase tracking-[0.2em] bg-[var(--bg-editor)]/80 px-4 py-1.5 rounded-full border border-[var(--border-main)] shadow-sm z-10 transition-all">
                            <span>{new TextEncoder().encode(body).length} BYTES</span>
                            <span>{body.split(/\s+/).filter(w => w.length > 0).length} WORDS</span>
                        </div>
                    </>
                )}
            </div>
        </div>
    );
}
