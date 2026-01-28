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
            <main className="flex-1 bg-white border border-[var(--border)] m-[10px_10px_10px_0] rounded-lg p-8 flex flex-col shadow-sm h-[calc(100vh-20px)] items-center justify-center text-gray-400">
                Select a folder to create a note or select an existing note.
            </main>
        )
    }

    // Allow creating new note even if no note selected, as long as folder selected (handled by parent passing a 'draft' note or null)
    // Actually, parent handles 'New Note' by passing a stub or null. 
    // Let's assume if note is null but we want to edit, we are in "New Note" mode? 
    // Or parent should explicitly pass a 'new' note object?
    // Let's rely on parent passing a Note object (even if temporary ID).

    if (!note) {
        return (
            <main className="flex-1 bg-white border border-[var(--border)] m-[10px_10px_10px_0] rounded-lg p-8 flex flex-col shadow-sm h-fit min-h-[200px] items-center justify-center text-gray-400">
                Select a note to edit
            </main>
        );
    }

    if (isLoading) {
        return (
            <main className="flex-1 bg-white border border-[var(--border)] m-[10px_10px_10px_0] rounded-lg p-8 flex flex-col shadow-sm h-fit min-h-[200px] items-center justify-center text-gray-400">
                Loading note...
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
        <main className="flex-1 bg-white border border-[var(--border)] m-[10px_10px_10px_0] rounded-lg p-8 flex flex-col shadow-sm h-fit min-h-[300px]">
            <div className="border-b border-[var(--border)] pb-4 mb-4 flex justify-between items-start">
                <div className="flex-1 mr-4">
                    <input
                        type="text"
                        placeholder="Title"
                        value={title || ""}
                        maxLength={100}
                        onChange={e => { setTitle(e.target.value); setIsDirty(true); }}
                        className="text-3xl font-bold w-full outline-none bg-transparent placeholder-gray-300 text-[var(--text)]"
                    />
                    <input
                        type="text"
                        placeholder="Keywords (comma separated)"
                        value={keywords || ""}
                        maxLength={100}
                        onChange={e => { setKeywords(e.target.value); setIsDirty(true); }}
                        className="text-sm mt-2 text-[var(--text-light)] w-full outline-none bg-transparent"
                    />
                </div>
                <div className="flex flex-col items-end gap-2 shrink-0">
                    <div className="flex items-center gap-2">
                        {isDirty && <span className="text-amber-500 text-xs font-bold">Unsaved</span>}
                        <span className="text-xs text-[var(--text-light)] font-mono">
                            {note.updated_at && note.updated_at !== "0001-01-01T00:00:00Z" ? new Date(note.updated_at).toLocaleString() : 'New Draft'}
                        </span>
                    </div>
                    <div className="flex gap-2">
                        <button
                            onClick={handleSave}
                            disabled={!isDirty || isSaving}
                            className="bg-[var(--primary)] text-white px-4 py-1.5 rounded text-sm font-bold hover:opacity-90 transition-opacity shadow-sm disabled:opacity-50 disabled:cursor-not-allowed"
                        >
                            {isSaving ? 'Saving...' : 'Save'}
                        </button>
                        <button
                            onClick={handleDelete}
                            className="text-red-500 border border-red-200 px-3 py-1.5 rounded text-sm hover:bg-red-50 hover:border-red-300 transition-all"
                        >
                            Delete
                        </button>
                    </div>
                </div>
            </div>

            {note.is_binary ? (
                <div className="flex-1 flex flex-col items-center justify-center bg-gray-50 border border-dashed border-gray-300 rounded m-2">
                    <span className="text-gray-500 mb-4 text-center px-4">
                        This is a binary file ({note.mime_type || 'Unknown Type'})
                        <br />
                        Preview not available.
                    </span>
                    <button
                        onClick={() => api.download(`/notes/${note.id}/download`, note.title || 'download')}
                        className="bg-[var(--primary)] text-white px-6 py-2 rounded font-bold hover:opacity-90"
                    >
                        Download File
                    </button>
                </div>
            ) : (
                <>
                    <textarea
                        ref={textareaRef}
                        className="w-full resize-none outline-none text-lg leading-relaxed bg-transparent text-[var(--text)] overflow-hidden min-h-[100px]"
                        placeholder="Start typing..."
                        value={body || ""}
                        onChange={e => { setBody(e.target.value); setIsDirty(true); }}
                    ></textarea>

                    <div className="flex justify-between items-center text-xs text-[var(--text-light)] mt-4 pt-2 border-t border-gray-100">
                        <span className="opacity-50">{new TextEncoder().encode(body).length} bytes</span>
                        <span className="opacity-50">Words: {body.split(/\s+/).filter(w => w.length > 0).length}</span>
                    </div>
                </>
            )}
        </main>
    );
}
