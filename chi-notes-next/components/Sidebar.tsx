"use client";

import { useState, useEffect, useRef } from "react";
import { Plus, Search, Upload, Folder as FolderIcon, Trash2, Edit2, LogOut, User as UserIcon } from 'lucide-react';
import { api } from "@/lib/api";
import { Folder, Note } from "@/lib/types";
import { useAuth } from "@/context/AuthContext";


type SidebarProps = {
    selectedFolderId: string | null;
    selectedNoteId: string | null;
    onSelectFolder: (id: string | null) => void;
    onSelectNote: (note: Note | null) => void;
    onNewNote: () => void;
    onUpload: (file: File) => Promise<void>;
    onCreateFolder: (name: string) => Promise<void>;
    onDeleteFolder: (id: string) => Promise<void>;
    onRenameFolder: (id: string, newName: string) => Promise<void>;
    onBulkDelete: (ids: string[]) => Promise<void>;
    onMoveNotes: (noteIds: string[], folderId: string) => Promise<void>;
    onSearchTermsChange?: (terms: string[]) => void;
    onBeforeSearch?: () => boolean;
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
    onSearchTermsChange,
    onBeforeSearch,
    refreshTrigger
}: SidebarProps) {
    const { user, logout } = useAuth();


    const [folders, setFolders] = useState<Folder[]>([]);
    const [notes, setNotes] = useState<Note[]>([]);
    const [searchQuery, setSearchQuery] = useState("");
    const [selectedNoteIds, setSelectedNoteIds] = useState<string[]>([]);
    const [quotaInfo, setQuotaInfo] = useState<{ used: number, total: number } | null>(null);
    const [isSearchResult, setIsSearchResult] = useState(false);
    const fileInputRef = useRef<HTMLInputElement>(null);

    // Fetch folders on mount and refresh
    useEffect(() => {
        if (!user) return;
        api.get<Folder[]>('/folders').then(data => setFolders(data || [])).catch(console.error);
        api.get<any>('/profile/quota').then(data => {
            if (data) {
                setQuotaInfo({
                    used: data.used_bytes || 0,
                    total: data.quota_bytes || 0
                });
            }
        }).catch(console.error);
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
            try {
                await onCreateFolder(name);
                // Refresh folders
                api.get<Folder[]>('/folders').then(data => setFolders(data || [])).catch(console.error);
            } catch (e) {
                // Error already shown by parent
            }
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
            const originalFolders = [...folders];
            setFolders(prev => prev.map(f => f.id === id ? { ...f, name: newName } : f));
            try {
                await onRenameFolder(id, newName);
            } catch (e) {
                // Revert optimistic update on 409 or any error
                setFolders(originalFolders);
            }
        }
    }

    const toggleNoteSelection = (e: React.MouseEvent, id: string) => {
        e.stopPropagation();
        // If we are checking a box (adding to selection), clear the editor
        if (!selectedNoteIds.includes(id)) {
            onSelectNote(null);
        }
        setSelectedNoteIds(prev =>
            prev.includes(id) ? prev.filter(i => i !== id) : [...prev, id]
        );
    };

    const [showMoveModal, setShowMoveModal] = useState(false);
    const [selectedDestFolder, setSelectedDestFolder] = useState("");

    const handleBulkMove = async () => {
        if (!selectedDestFolder) {
            alert("Please select a destination folder");
            return;
        }
        await onMoveNotes(selectedNoteIds, selectedDestFolder);
        setSelectedNoteIds([]);
        setShowMoveModal(false);
        setSelectedDestFolder("");
    };

    const handleBulkDelete = async () => {
        if (confirm(`Delete ${selectedNoteIds.length} notes?`)) {
            await onBulkDelete(selectedNoteIds);
            setSelectedNoteIds([]);
        }
    };

    const [showAdvancedSearch, setShowAdvancedSearch] = useState(false);
    const [keywordSearch, setKeywordSearch] = useState("");
    const [startDate, setStartDate] = useState("");
    const [endDate, setEndDate] = useState("");

    const handleSearch = async () => {
        if (onBeforeSearch && !onBeforeSearch()) return;

        if (!searchQuery.trim() && !keywordSearch.trim() && !startDate && !endDate) {
            // Clear search - reload current folder notes
            setIsSearchResult(false);
            onSearchTermsChange?.([]);
            const endpoint = selectedFolderId ? `/notes?folder_id=${selectedFolderId}` : '/notes';
            api.get<Note[]>(endpoint).then(data => setNotes(data || [])).catch(console.error);
            return;
        }
        try {
            // Build query params
            const params = new URLSearchParams();
            if (searchQuery.trim()) params.append('q', searchQuery);
            if (keywordSearch.trim()) params.append('keyword', keywordSearch);
            if (startDate) params.append('start_date', new Date(startDate).toISOString());
            if (endDate) params.append('end_date', new Date(endDate).toISOString());

            const results = await api.get<Note[]>(`/notes?${params.toString()}`);
            const sorted = (results || []).sort((a, b) => {
                const dA = new Date(a.updated_at || a.created_at || 0);
                const dB = new Date(b.updated_at || b.created_at || 0);
                return dB.getTime() - dA.getTime();
            });
            setNotes(sorted);
            setIsSearchResult(true);

            // Extract terms for highlighting
            const terms: string[] = [];
            if (searchQuery.trim()) terms.push(...searchQuery.trim().split(/\s+/));
            if (keywordSearch.trim()) terms.push(...keywordSearch.trim().split(/\s*,\s*/));
            onSearchTermsChange?.(terms);
        } catch (err) {
            console.error(err);
        }
    };

    const clearSearch = () => {
        setSearchQuery("");
        setKeywordSearch("");
        setStartDate("");
        setEndDate("");
        setShowAdvancedSearch(false);
        setIsSearchResult(false);
        handleSearch();
    };

    return (
        <div className="flex h-full relative transition-colors duration-300">
            {/* Folder Sidebar */}
            <aside className="w-[250px] bg-[var(--bg-sidebar-folders)] border-r border-[var(--border-main)] flex flex-col m-[10px] rounded-2xl shadow-sm overflow-hidden">
                <div className="p-4 flex justify-between items-center border-b border-[var(--border-main)] bg-[var(--bg-app)]/50">
                    <h3 className="text-xs font-black uppercase tracking-[0.2em] text-[var(--text-secondary)]">Folders</h3>
                    <button
                        onClick={handleCreateFolder}
                        className="p-2 bg-[var(--accent)] hover:opacity-90 rounded-xl text-white transition-all shadow-lg shadow-blue-500/20"
                        title="New Folder"
                    >
                        <Plus size={18} />
                    </button>
                </div>
                <ul className="flex-1 overflow-y-auto list-none">
                    <li
                        onClick={() => {
                            setSelectedNoteIds([]);
                            setIsSearchResult(false);
                            onSelectFolder(null);
                        }}
                        className={`p-3 border-b border-[var(--border-main)] cursor-pointer font-bold text-xs tracking-widest transition-all ${selectedFolderId === null ? 'bg-[var(--selected)] border-l-4 border-l-[var(--accent)] text-[var(--accent)]' : 'hover:bg-[var(--hover)] text-[var(--text-secondary)]'}`}
                    >
                        All Notes
                    </li>

                    {folders.map(folder => (
                        <li
                            key={folder.id}
                            onClick={() => {
                                setSelectedNoteIds([]);
                                setIsSearchResult(false);
                                onSelectFolder(folder.id);
                            }}
                            className={`p-3 border-b border-[var(--border-main)] cursor-pointer flex justify-between group transition-all text-xs font-bold tracking-wide ${selectedFolderId === folder.id ? 'bg-[var(--selected)] border-l-4 border-l-[var(--accent)] text-[var(--accent)]' : 'hover:bg-[var(--hover)] text-[var(--text-secondary)]'}`}
                        >
                            <span className="truncate">{folder.name}</span>
                            <div className="flex gap-1 group-hover:opacity-100 opacity-0 transition-opacity">
                                <button
                                    onClick={(e) => handleRenameFolder(e, folder.id, folder.name)}
                                    className="text-[var(--text-secondary)] hover:text-[var(--accent)] p-1"
                                    title="Rename"
                                >
                                    <Edit2 size={12} />
                                </button>
                                <button
                                    onClick={(e) => handleDeleteFolder(e, folder.id)}
                                    className="text-[var(--text-secondary)] hover:text-red-500 p-1"
                                    title="Delete"
                                >
                                    <Trash2 size={12} />
                                </button>
                            </div>
                        </li>
                    ))}
                </ul>

            </aside>

            {/* Notes Sidebar */}
            <aside className="w-[300px] bg-[var(--bg-sidebar-notes)] border border-[var(--border-main)] flex flex-col m-[10px_10px_10px_0] rounded-2xl shadow-sm overflow-hidden">
                <div className="p-4 border-b border-[var(--border-main)] flex flex-col gap-4 bg-[var(--bg-app)]/50">
                    {selectedNoteIds.length > 0 ? (
                        <div className="flex items-center justify-between w-full bg-[var(--accent)]/10 p-2 rounded-xl">
                            <span className="text-xs font-black uppercase tracking-tighter text-[var(--accent)]">{selectedNoteIds.length} Selected</span>
                            <div className="flex gap-2">
                                <button
                                    onClick={(e) => { e.stopPropagation(); setShowMoveModal(true); }}
                                    className="p-1 px-3 text-[10px] font-black uppercase bg-[var(--accent)] text-white rounded-lg hover:opacity-90 shadow-md shadow-blue-500/20"
                                >
                                    Move
                                </button>
                                <button
                                    onClick={(e) => { e.stopPropagation(); handleBulkDelete(); }}
                                    className="p-1 px-3 text-[10px] font-black uppercase bg-red-600 text-white rounded-lg hover:opacity-90 shadow-md shadow-red-500/20"
                                >
                                    Delete
                                </button>
                                <button
                                    onClick={() => setSelectedNoteIds([])}
                                    className="p-1.5 text-[var(--text-secondary)] hover:text-[var(--text-main)]"
                                >
                                    <span className="text-xs font-black">✕</span>
                                </button>
                            </div>
                        </div>
                    ) : (
                        <>
                            {/* Notes Header Row */}
                            <div className="flex justify-between items-center">
                                <h3 className="text-xs font-black uppercase tracking-[0.2em] text-[var(--text-secondary)]">Notes</h3>
                                <div className="flex gap-2 items-center">
                                    <input
                                        type="file"
                                        ref={fileInputRef}
                                        className="hidden"
                                        onChange={async (e) => {
                                            if (e.target.files?.[0]) {
                                                await onUpload(e.target.files[0]);
                                                e.target.value = '';
                                            }
                                        }}
                                    />
                                    <button
                                        onClick={() => fileInputRef.current?.click()}
                                        className="p-2 hover:bg-[var(--hover)] rounded-xl text-[var(--accent)] transition-all shadow-sm"
                                        title="Upload"
                                    >
                                        <Upload size={18} />
                                    </button>
                                    <button
                                        onClick={onNewNote}
                                        className="p-2 bg-[var(--accent)] hover:opacity-90 rounded-xl text-white transition-all shadow-lg shadow-blue-500/20"
                                        title="New Note"
                                    >
                                        <Plus size={18} />
                                    </button>
                                </div>
                            </div>

                            {/* Search Input */}
                            <div className="flex flex-col gap-1.5 mt-2">
                                <label htmlFor="fts-search" className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">Full Text Search</label>
                                <div className="flex gap-2 relative">
                                    <input
                                        id="fts-search"
                                        value={searchQuery}
                                        onChange={e => setSearchQuery(e.target.value)}
                                        onKeyDown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                                        placeholder="Search content..."
                                        className="pl-9 pr-9 py-2 text-xs border border-[var(--border-main)] bg-[var(--bg-input)] text-[var(--text-main)] rounded-xl flex-1 focus:border-[var(--accent)] outline-none transition-all"
                                    />
                                    <Search size={14} className="absolute left-3 top-2.5 text-[var(--text-secondary)]" />
                                    {(searchQuery || keywordSearch || startDate || endDate) && (
                                        <button
                                            onClick={clearSearch}
                                            className="absolute right-3 top-2.5 text-[var(--text-secondary)] hover:text-[var(--text-main)]"
                                        >
                                            <span className="text-xs">✕</span>
                                        </button>
                                    )}
                                </div>
                            </div>

                            {/* Advanced Search Filters */}
                            {showAdvancedSearch && (
                                <div className="flex flex-col gap-3 p-3 bg-[var(--bg-app)]/30 rounded-xl border border-[var(--border-main)]">
                                    <div className="flex flex-col gap-1.5">
                                        <label htmlFor="keyword-search" className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">Tags</label>
                                        <input
                                            id="keyword-search"
                                            value={keywordSearch}
                                            onChange={e => setKeywordSearch(e.target.value)}
                                            placeholder="Comma separated..."
                                            className="px-3 py-2 text-xs border border-[var(--border-main)] bg-[var(--bg-input)] text-[var(--text-main)] rounded-lg outline-none focus:border-[var(--accent)] transition-all"
                                        />
                                    </div>
                                    <div className="flex gap-2">
                                        <div className="flex-1 min-w-0 flex flex-col gap-1.5">
                                            <label htmlFor="start-date" className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">From</label>
                                            <input
                                                id="start-date"
                                                type="date"
                                                value={startDate}
                                                onChange={e => setStartDate(e.target.value)}
                                                className="w-full px-1.5 py-2 text-[10px] border border-[var(--border-main)] bg-[var(--bg-input)] text-[var(--text-main)] rounded-lg outline-none focus:border-[var(--accent)] transition-all"
                                            />
                                        </div>
                                        <div className="flex-1 min-w-0 flex flex-col gap-1.5">
                                            <label htmlFor="end-date" className="text-[9px] font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] ml-1">To</label>
                                            <input
                                                id="end-date"
                                                type="date"
                                                value={endDate}
                                                onChange={e => setEndDate(e.target.value)}
                                                className="w-full px-1.5 py-2 text-[10px] border border-[var(--border-main)] bg-[var(--bg-input)] text-[var(--text-main)] rounded-lg outline-none focus:border-[var(--accent)] transition-all"
                                            />
                                        </div>
                                    </div>
                                </div>
                            )}

                            {/* Search Button */}
                            <div className="flex gap-2 items-center">
                                <button
                                    onClick={() => setShowAdvancedSearch(!showAdvancedSearch)}
                                    className="p-1.5 px-3 text-[10px] font-black hover:bg-[var(--hover)] rounded-lg text-[var(--text-secondary)] border border-[var(--border-main)] transition-all uppercase tracking-tighter"
                                    title="Advanced Search"
                                >
                                    {showAdvancedSearch ? "Hide Filters" : "Filters"}
                                </button>
                                <button
                                    onClick={handleSearch}
                                    className="p-1.5 px-4 text-[10px] font-black bg-[var(--accent)] text-white rounded-lg hover:opacity-90 shadow-lg shadow-blue-500/20 uppercase tracking-widest transition-all"
                                >
                                    Search
                                </button>
                            </div>
                        </>
                    )}
                </div>

                <div className="bg-[var(--bg-app)]/30 px-4 py-2 text-[10px] font-black text-[var(--text-secondary)] border-b border-[var(--border-main)] uppercase tracking-[0.2em]">
                    {isSearchResult ? `Search Results` : (selectedFolderId ? folders.find(f => f.id === selectedFolderId)?.name || 'Folder' : 'All Notes')}
                </div>

                <ul className="flex-1 overflow-y-auto pt-2">
                    {notes.map(note => (
                        <li
                            key={note.id}
                            onClick={() => {
                                setSelectedNoteIds([]); // Clear selection when opening a note
                                onSelectNote(note);
                            }}
                            className={`p-4 border-b border-[var(--border-main)] cursor-pointer transition-all flex gap-3 items-start mx-2 rounded-xl mb-1 ${selectedNoteId === note.id ? 'bg-[var(--selected)] ring-1 ring-[var(--accent)]/30' : 'hover:bg-[var(--hover)]'}`}
                        >
                            <input
                                type="checkbox"
                                checked={selectedNoteIds.includes(note.id)}
                                onClick={(e) => e.stopPropagation()}
                                onChange={(e) => toggleNoteSelection(e as any, note.id)}
                                className="mt-1.5 cursor-pointer accent-[var(--accent)]"
                            />
                            <div className="flex-1 overflow-hidden">
                                <div className={`font-bold tracking-tight truncate ${selectedNoteId === note.id ? 'text-[var(--accent)]' : 'text-[var(--text-main)]'}`}>{note.title || "Untitled"}</div>
                                <div className="text-[10px] text-[var(--text-secondary)] font-mono mt-1 opacity-60">
                                    {new Date(note.updated_at || note.created_at || "").toLocaleDateString()} {new Date(note.updated_at || note.created_at || "").toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                                </div>
                            </div>
                        </li>
                    ))}
                    {notes.length === 0 && (
                        <div className="p-10 text-center text-[var(--text-secondary)] text-xs font-bold uppercase tracking-widest opacity-40">No notes found</div>
                    )}
                </ul>
            </aside >

            {/* Move Notes Modal */}
            {
                showMoveModal && (
                    <div className="fixed inset-0 bg-black/70 z-[100] flex items-center justify-center backdrop-blur-sm">
                        <div className="bg-[var(--bg-editor)] p-8 rounded-3xl shadow-2xl w-[400px] max-w-[90%] border border-[var(--border-main)]">
                            <h3 className="text-xl font-black uppercase tracking-tighter mb-6 text-[var(--accent)]">Move {selectedNoteIds.length} Note(s)</h3>
                            <label className="block text-xs font-black text-[var(--text-secondary)] uppercase tracking-[0.2em] mb-3 ml-1">
                                Destination Folder
                            </label>
                            <select
                                value={selectedDestFolder}
                                onChange={e => setSelectedDestFolder(e.target.value)}
                                className="w-full border border-[var(--border-main)] bg-[var(--bg-input)] text-[var(--text-main)] rounded-xl p-3 mb-8 outline-none focus:border-[var(--accent)] transition-all font-bold"
                            >
                                <option value="" className="bg-[var(--bg-app)]">-- Select Folder --</option>
                                {folders.filter(f => f.id !== selectedFolderId).map(folder => (
                                    <option key={folder.id} value={folder.id} className="bg-[var(--bg-app)]">{folder.name}</option>
                                ))}
                            </select>
                            <div className="flex gap-3 justify-end">
                                <button
                                    onClick={() => { setShowMoveModal(false); setSelectedDestFolder(""); }}
                                    className="px-6 py-2.5 bg-[var(--bg-app)] border border-[var(--border-main)] rounded-xl text-[var(--text-secondary)] font-black uppercase tracking-widest text-[10px] hover:bg-[var(--hover)] transition-all"
                                >
                                    Cancel
                                </button>
                                <button
                                    onClick={handleBulkMove}
                                    className="px-6 py-2.5 bg-[var(--accent)] text-white rounded-xl font-black uppercase tracking-widest text-[10px] hover:opacity-90 shadow-lg shadow-blue-500/20 transition-all"
                                >
                                    Move
                                </button>
                            </div>
                        </div>
                    </div>
                )
            }


        </div >
    );
}
