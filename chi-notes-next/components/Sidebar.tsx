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
    onSelectNote: (note: Note | null) => void;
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
    const [quotaInfo, setQuotaInfo] = useState<{ used: number, total: number } | null>(null);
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
        if (!searchQuery.trim() && !keywordSearch.trim() && !startDate && !endDate) {
            // Clear search - reload current folder notes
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
        handleSearch();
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
                        onClick={() => {
                            setSelectedNoteIds([]);
                            onSelectFolder(null);
                        }}
                        className={`p-3 border-b border-[var(--border)] cursor-pointer font-medium transition-colors ${selectedFolderId === null ? 'bg-[var(--selected)] border-l-4 border-l-[var(--primary)]' : 'hover:bg-[var(--hover)]'}`}
                    >
                        <span className={selectedFolderId === null ? 'text-[var(--primary)]' : ''}>All Notes</span>
                    </li>

                    {folders.map(folder => (
                        <li
                            key={folder.id}
                            onClick={() => {
                                setSelectedNoteIds([]);
                                onSelectFolder(folder.id);
                            }}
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

                {quotaInfo && (
                    <div className="p-3 border-t border-[var(--border)] bg-gray-50/50">
                        <div className="flex justify-between items-center text-[10px] font-bold text-gray-500 mb-1 leading-none">
                            <span>STORAGE</span>
                            <span>{(quotaInfo.used / (1024 * 1024)).toFixed(3)}MB / {(quotaInfo.total / (1024 * 1024)).toFixed(3)}MB</span>
                        </div>
                        <div className="w-full h-1.5 bg-gray-200 rounded-full overflow-hidden">
                            <div
                                className={`h-full transition-all duration-300 ${(quotaInfo.used / quotaInfo.total) > 0.9 ? 'bg-red-500' :
                                    (quotaInfo.used / quotaInfo.total) > 0.7 ? 'bg-amber-500' : 'bg-[var(--primary)]'
                                    }`}
                                style={{ width: `${Math.min(100, (quotaInfo.used / quotaInfo.total) * 100)}%` }}
                            />
                        </div>
                    </div>
                )}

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
                <div className="p-4 border-b border-[var(--border)] flex flex-col gap-2 bg-gray-50/50">
                    {selectedNoteIds.length > 0 ? (
                        <div className="flex items-center justify-between w-full">
                            <span className="text-sm font-semibold text-[var(--primary)]">{selectedNoteIds.length} Selected</span>
                            <div className="flex gap-2">
                                <button
                                    onClick={(e) => { e.stopPropagation(); setShowMoveModal(true); }}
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
                            {/* Search Input */}
                            <div className="flex flex-col gap-1">
                                <label htmlFor="fts-search" className="text-[10px] font-bold text-gray-500 uppercase">Full Text Search</label>
                                <div className="flex gap-2 relative">
                                    <input
                                        id="fts-search"
                                        value={searchQuery}
                                        onChange={e => setSearchQuery(e.target.value)}
                                        onKeyDown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                                        placeholder="Search content..."
                                        className="pl-8 pr-8 py-1 text-sm border rounded flex-1 focus:border-[var(--primary)] outline-none"
                                    />
                                    <Search size={14} className="absolute left-2 top-2 text-gray-400" />
                                    {(searchQuery || keywordSearch || startDate || endDate) && (
                                        <button
                                            onClick={clearSearch}
                                            className="absolute right-2 top-1.5 text-gray-400 hover:text-gray-600"
                                        >
                                            <span className="text-xs">✕</span>
                                        </button>
                                    )}
                                </div>
                            </div>

                            {/* Advanced Search Filters */}
                            {showAdvancedSearch && (
                                <div className="flex flex-col gap-2 p-2 bg-gray-50 rounded border">
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="keyword-search" className="text-[10px] font-bold text-gray-500 uppercase">Keywords</label>
                                        <input
                                            id="keyword-search"
                                            value={keywordSearch}
                                            onChange={e => setKeywordSearch(e.target.value)}
                                            placeholder="Comma separated..."
                                            className="px-2 py-1 text-xs border rounded"
                                        />
                                    </div>
                                    <div className="flex gap-2">
                                        <div className="flex-1 flex flex-col gap-1">
                                            <label htmlFor="start-date" className="text-[10px] font-bold text-gray-500 uppercase">From</label>
                                            <input
                                                id="start-date"
                                                type="date"
                                                value={startDate}
                                                onChange={e => setStartDate(e.target.value)}
                                                className="w-full px-2 py-1 text-xs border rounded"
                                            />
                                        </div>
                                        <div className="flex-1 flex flex-col gap-1">
                                            <label htmlFor="end-date" className="text-[10px] font-bold text-gray-500 uppercase">To</label>
                                            <input
                                                id="end-date"
                                                type="date"
                                                value={endDate}
                                                onChange={e => setEndDate(e.target.value)}
                                                className="w-full px-2 py-1 text-xs border rounded"
                                            />
                                        </div>
                                    </div>
                                </div>
                            )}

                            {/* Action Buttons - All in one row */}
                            <div className="flex gap-2 items-center">
                                <button
                                    onClick={() => setShowAdvancedSearch(!showAdvancedSearch)}
                                    className="p-1 text-xs hover:bg-gray-100 rounded text-gray-600 border"
                                    title="Advanced Search"
                                >
                                    {showAdvancedSearch ? "−" : "+"}
                                </button>
                                <button
                                    onClick={handleSearch}
                                    className="p-1 px-3 text-xs bg-[var(--primary)] text-white rounded hover:opacity-90"
                                >
                                    Search
                                </button>
                                <div className="flex-1"></div>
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
                            onClick={() => {
                                setSelectedNoteIds([]); // Clear selection when opening a note
                                onSelectNote(note);
                            }}
                            className={`p-3 border-b border-[var(--border)] cursor-pointer transition-colors flex gap-2 items-start ${selectedNoteId === note.id ? 'bg-[var(--selected)]' : 'hover:bg-[var(--hover)]'}`}
                        >
                            <input
                                type="checkbox"
                                checked={selectedNoteIds.includes(note.id)}
                                onClick={(e) => e.stopPropagation()}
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
            </aside >

            {/* Move Notes Modal */}
            {
                showMoveModal && (
                    <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center">
                        <div className="bg-white p-6 rounded-lg shadow-xl w-[400px] max-w-[90%]">
                            <h3 className="text-lg font-bold mb-4">Move {selectedNoteIds.length} Note(s)</h3>
                            <label className="block text-sm font-semibold text-gray-600 mb-2">
                                Select Destination Folder:
                            </label>
                            <select
                                value={selectedDestFolder}
                                onChange={e => setSelectedDestFolder(e.target.value)}
                                className="w-full border rounded p-2 mb-4"
                            >
                                <option value="">-- Select Folder --</option>
                                {folders.filter(f => f.id !== selectedFolderId).map(folder => (
                                    <option key={folder.id} value={folder.id}>{folder.name}</option>
                                ))}
                            </select>
                            <div className="flex gap-2 justify-end">
                                <button
                                    onClick={() => { setShowMoveModal(false); setSelectedDestFolder(""); }}
                                    className="px-4 py-2 border rounded text-gray-600 hover:bg-gray-50"
                                >
                                    Cancel
                                </button>
                                <button
                                    onClick={handleBulkMove}
                                    className="px-4 py-2 bg-[var(--primary)] text-white rounded hover:opacity-90"
                                >
                                    Move
                                </button>
                            </div>
                        </div>
                    </div>
                )
            }

            <ProfileModal isOpen={showProfile} onClose={() => setShowProfile(false)} />
        </div >
    );
}
