"use client";

import { useState, useEffect, useRef } from "react";
import { Plus, Search, Upload, Folder as FolderIcon, Trash2, Edit2, LogOut, User as UserIcon } from 'lucide-react';
import { api } from "@/lib/api";
import { Folder, Note } from "@/lib/types";
import { useAuth } from "@/context/AuthContext";
import ProfileModal from "@/components/auth/ProfileModal";

type SidebarProps = {
    selectedFolderId: string | null;
    selectedNoteId: string | null;
    onSelectFolder: (id: string | null) => void;
    onSelectNote: (note: Note) => void;
    onNewNote: () => void;
    onUpload: (file: File) => Promise<void>;
    onCreateFolder: (name: string) => Promise<void>;
    onDeleteFolder: (id: string) => Promise<void>;
    onRenameFolder: (id: string, newName: string) => Promise<void>;
    onBulkDelete: (ids: string[]) => Promise<void>;
    onMoveNotes: (noteIds: string[], folderId: string) => Promise<void>;
    refreshTrigger: number;
};

export default function Sidebar({
    selectedFolderId,
    selectedNoteId,
    onSelectFolder,
    onSelectNote,
    onNewNote,
    onUpload,
    onCreateFolder,
    onDeleteFolder,
    onRenameFolder,
    onBulkDelete,
    onMoveNotes,
    refreshTrigger
}: SidebarProps) {
    const { user, logout } = useAuth();
    const [showProfile, setShowProfile] = useState(false);

    const [folders, setFolders] = useState<Folder[]>([]);
    const [notes, setNotes] = useState<Note[]>([]);
    const [searchQuery, setSearchQuery] = useState("");
    const [selectedNoteIds, setSelectedNoteIds] = useState<string[]>([]);
    const fileInputRef = useRef<HTMLInputElement>(null);

    // Fetch folders on mount and refresh
    useEffect(() => {
        if (!user) return;
        api.get<Folder[]>('/folders').then(data => setFolders(data || [])).catch(console.error);
    }, [user, refreshTrigger]);

    // Fetch notes when folder changes or refresh triggers
    useEffect(() => {
        if (!user) return;
        const endpoint = selectedFolderId
            ? `/notes?folder_id=${selectedFolderId}`
            : '/notes'; // All notes

        api.get<Note[]>(endpoint).then((data) => {
            // Sort by updated_at desc (frontend sort to be safe)
            const notesList = data || [];
            const sorted = notesList.sort((a, b) => {
                const dA = new Date(a.updated_at || a.created_at || 0);
                const dB = new Date(b.updated_at || b.created_at || 0);
                return dB.getTime() - dA.getTime();
            });
            setNotes(sorted);
        }).catch(console.error);
    }, [user, selectedFolderId, refreshTrigger]);

    const handleCreateFolder = async () => {
        const name = prompt("Enter folder name:");
        if (name) {
            await onCreateFolder(name);
            // Refresh folders
            api.get<Folder[]>('/folders').then(data => setFolders(data || [])).catch(console.error);
        }
    };

    const handleDeleteFolder = async (e: React.MouseEvent, id: string) => {
        e.stopPropagation();
        if (confirm("Delete this folder and all its notes?")) {
            // Optimistic update
            setFolders(prev => prev.filter(f => f.id !== id));
            if (selectedFolderId === id) onSelectFolder(null);

            // Actual delete
            await onDeleteFolder(id);
            // No need to re-fetch if optimistic worked, but maybe safer to fetch? 
            // Let's rely on refreshTrigger from parent if parent triggers it? 
            // Parent 'onDeleteFolder' assumes it just calls API. 
            // If we don't trigger refresh from parent, we should fetch here to be safe or just trust optimistic.
            // Trust optimistic for UI responsiveness.
        }
    }

    const handleRenameFolder = async (e: React.MouseEvent, id: string, oldName: string) => {
        e.stopPropagation();
        const newName = prompt("Enter new folder name:", oldName);
        if (newName && newName !== oldName) {
            // Optimistic update
            setFolders(prev => prev.map(f => f.id === id ? { ...f, name: newName } : f));
            await onRenameFolder(id, newName);
        }
    }

    const toggleNoteSelection = (e: React.MouseEvent, id: string) => {
        e.stopPropagation();
        setSelectedNoteIds(prev =>
            prev.includes(id) ? prev.filter(i => i !== id) : [...prev, id]
        );
    };

    const handleBulkMove = async () => {
        const folderName = prompt("Enter destination folder name:");
        if (!folderName) return;
        const targetFolder = folders.find(f => f.name.toLowerCase() === folderName.toLowerCase());
        if (!targetFolder) {
            alert("Folder not found!");
            return;
        }
        await onMoveNotes(selectedNoteIds, targetFolder.id);
        setSelectedNoteIds([]);
    };

    const handleBulkDelete = async () => {
        if (confirm(`Delete ${selectedNoteIds.length} notes?`)) {
            await onBulkDelete(selectedNoteIds);
            setSelectedNoteIds([]);
        }
    };

    const handleSearch = async () => {
        if (!searchQuery.trim()) {
            setNotes([]); // Or fetch all? 'All Notes' mode usually fetches all. 
            // Better: reload current folder notes or all notes if no folder.
            const endpoint = selectedFolderId ? `/notes?folder_id=${selectedFolderId}` : '/notes';
            api.get<Note[]>(endpoint).then(data => setNotes(data || [])).catch(console.error);
            return;
        }
        try {
            const results = await api.get<Note[]>(`/search?q=${encodeURIComponent(searchQuery)}`);
            const sorted = (results || []).sort((a, b) => {
                const dA = new Date(a.updated_at || a.created_at || 0);
                const dB = new Date(b.updated_at || b.created_at || 0);
                return dB.getTime() - dA.getTime();
            });
            setNotes(sorted);
        } catch (err) {
            console.error(err);
        }
    };

    return (
        <div className="flex h-full relative">
            {/* Folder Sidebar */}
            <aside className="w-[250px] bg-[var(--light-bg)] border-r border-[var(--border)] flex flex-col m-[10px] rounded-lg shadow-sm">
                <div className="p-4 flex justify-between items-center border-b border-[var(--border)]">
                    <h3 className="text-lg font-semibold text-[var(--primary)]">Folders</h3>
                    <button
                        onClick={handleCreateFolder}
                        className="p-1 hover:bg-[var(--hover)] rounded text-[var(--text-light)] transition-colors"
                    >
                        <Plus size={20} />
                    </button>
                </div>
                <ul className="flex-1 overflow-y-auto list-none">
                    <li
                        onClick={() => onSelectFolder(null)}
                        className={`p-3 border-b border-[var(--border)] cursor-pointer font-medium transition-colors ${selectedFolderId === null ? 'bg-[var(--selected)] border-l-4 border-l-[var(--primary)]' : 'hover:bg-[var(--hover)]'}`}
                    >
                        <span className={selectedFolderId === null ? 'text-[var(--primary)]' : ''}>All Notes</span>
                    </li>

                    {folders.map(folder => (
                        <li
                            key={folder.id}
                            onClick={() => onSelectFolder(folder.id)}
                            className={`p-3 border-b border-[var(--border)] cursor-pointer flex justify-between group transition-colors ${selectedFolderId === folder.id ? 'bg-[var(--selected)] border-l-4 border-l-[var(--primary)]' : 'hover:bg-[var(--hover)]'}`}
                        >
                            <span className={selectedFolderId === folder.id ? 'text-[var(--primary)]' : ''}>{folder.name}</span>
                            <div className="flex gap-1 group-hover:opacity-100 opacity-60 transition-opacity">
                                <button
                                    onClick={(e) => handleRenameFolder(e, folder.id, folder.name)}
                                    className="text-gray-400 hover:text-[var(--primary)]"
                                    title="Rename"
                                >
                                    <Edit2 size={14} />
                                </button>
                                <button
                                    onClick={(e) => handleDeleteFolder(e, folder.id)}
                                    className="text-gray-400 hover:text-red-600"
                                    title="Delete"
                                >
                                    <Trash2 size={14} />
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>

                {/* Profile Section */}
                <div
                    onClick={() => setShowProfile(true)}
                    className="p-3 border-t border-[var(--border)] bg-gray-50 flex items-center justify-between cursor-pointer hover:bg-gray-100 transition-colors"
                >
                    <div className="flex items-center gap-2 overflow-hidden">
                        <div className="bg-[var(--primary)] text-white p-1 rounded-full">
                            <UserIcon size={16} />
                        </div>
                        <span className="text-sm font-medium truncate text-gray-700">{user?.username || "Guest User"}</span>
                    </div>
                    <button
                        onClick={(e) => { e.stopPropagation(); logout(); }}
                        className="p-1.5 hover:bg-white rounded text-gray-500 hover:text-red-500 transition-colors shadow-sm border border-transparent hover:border-gray-200"
                        title="Logout"
                    >
                        <LogOut size={16} />
                    </button>
                </div>
            </aside>

            {/* Notes Sidebar */}
            <aside className="w-[300px] bg-white border border-[var(--border)] flex flex-col m-[10px_10px_10px_0] rounded-lg shadow-sm">
                <div className="p-4 border-b border-[var(--border)] flex justify-between items-center bg-gray-50/50">
                    {selectedNoteIds.length > 0 ? (
                        <div className="flex items-center justify-between w-full">
                            <span className="text-sm font-semibold text-[var(--primary)]">{selectedNoteIds.length} Selected</span>
                            <div className="flex gap-2">
                                <button
                                    onClick={(e) => { e.stopPropagation(); handleBulkMove(); }}
                                    className="p-1 px-2 text-xs bg-[var(--primary)] text-white rounded hover:opacity-90"
                                >
                                    Move
                                </button>
                                <button
                                    onClick={(e) => { e.stopPropagation(); handleBulkDelete(); }}
                                    className="p-1 px-2 text-xs bg-red-500 text-white rounded hover:opacity-90"
                                >
                                    Delete
                                </button>
                                <button
                                    onClick={() => setSelectedNoteIds([])}
                                    className="p-1 text-gray-500 hover:text-gray-700"
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    ) : (
                        <>
                            <div className="flex gap-2 relative">
                                <input
                                    value={searchQuery}
                                    onChange={e => setSearchQuery(e.target.value)}
                                    onKeyDown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                                    placeholder="Full Text Search..."
                                    className="pl-8 pr-8 py-1 text-sm border rounded w-[160px] focus:w-[200px] transition-all outline-none focus:border-[var(--primary)]"
                                />
                                <Search size={14} className="absolute left-2 top-2 text-gray-400" />
                                {searchQuery && (
                                    <button
                                        onClick={() => { setSearchQuery(""); handleSearch(); }}
                                        className="absolute right-8 top-1.5 text-gray-400 hover:text-gray-600"
                                    >
                                        <span className="text-xs">✕</span>
                                    </button>
                                )}
                                <button
                                    onClick={handleSearch}
                                    className="p-1 px-2 text-xs bg-gray-100 hover:bg-gray-200 border rounded text-gray-600"
                                    title="Search Content & Keywords"
                                >
                                    <Search size={14} />
                                </button>
                            </div>
                            <div className="flex gap-2">
                                <input
                                    type="file"
                                    ref={fileInputRef}
                                    className="hidden"
                                    onChange={async (e) => {
                                        if (e.target.files?.[0]) {
                                            await onUpload(e.target.files[0]);
                                            e.target.value = ''; // Reset
                                        }
                                    }}
                                />
                                <button
                                    onClick={() => fileInputRef.current?.click()}
                                    className="p-1 hover:bg-[var(--hover)] rounded text-[var(--text-light)] transition-colors"
                                    title="Upload"
                                >
                                    <Upload size={18} />
                                </button>
                                <button
                                    onClick={onNewNote}
                                    className="p-1 hover:bg-[var(--hover)] rounded text-[var(--text-light)] transition-colors"
                                    title="New Note"
                                >
                                    <Plus size={18} />
                                </button>
                            </div>
                        </>
                    )}
                </div>

                <div className="bg-[var(--hover)] px-4 py-2 text-xs font-semibold text-gray-500 border-b border-[var(--border)]">
                    {searchQuery ? `Search Results` : (selectedFolderId ? folders.find(f => f.id === selectedFolderId)?.name || 'Folder' : 'All Notes')}
                </div>

                <ul className="flex-1 overflow-y-auto">
                    {notes.map(note => (
                        <li
                            key={note.id}
                            onClick={() => onSelectNote(note)}
                            className={`p-3 border-b border-[var(--border)] cursor-pointer transition-colors flex gap-2 items-start ${selectedNoteId === note.id ? 'bg-[var(--selected)]' : 'hover:bg-[var(--hover)]'}`}
                        >
                            <input
                                type="checkbox"
                                checked={selectedNoteIds.includes(note.id)}
                                onChange={(e) => toggleNoteSelection(e as any, note.id)}
                                className="mt-1.5 cursor-pointer"
                            />
                            <div className="flex-1 overflow-hidden">
                                <div className="font-medium truncate text-gray-800">{note.title || "Untitled"}</div>
                                <div className="text-xs text-gray-500 font-mono mt-1">
                                    {new Date(note.updated_at || note.created_at || "").toLocaleDateString()} {new Date(note.updated_at || note.created_at || "").toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                                </div>
                            </div>
                        </li>
                    ))}
                    {notes.length === 0 && (
                        <div className="p-8 text-center text-gray-400 text-sm">No notes found</div>
                    )}
                </ul>
            </aside>

            <ProfileModal isOpen={showProfile} onClose={() => setShowProfile(false)} />
        </div>
    );
}
