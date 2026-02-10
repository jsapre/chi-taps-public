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
            <aside className="w-[250px] bg-[#0a0a0a] border-r border-gray-800 flex flex-col m-[10px] rounded-lg shadow-sm">
                <div className="p-4 flex justify-between items-center border-b border-gray-800">
                    <h3 className="text-lg font-semibold text-gray-200">Folders</h3>
                    <button
                        onClick={handleCreateFolder}
                        className="p-1 hover:bg-gray-800 rounded text-gray-400 transition-colors"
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
                        className={`p-3 border-b border-gray-800 cursor-pointer font-medium transition-colors ${selectedFolderId === null ? 'bg-gray-800 border-l-4 border-l-blue-500' : 'hover:bg-gray-900'}`}
                    >
                        <span className={selectedFolderId === null ? 'text-blue-400' : 'text-gray-400'}>All Notes</span>
                    </li>

                    {folders.map(folder => (
                        <li
                            key={folder.id}
                            onClick={() => {
                                setSelectedNoteIds([]);
                                onSelectFolder(folder.id);
                            }}
                            className={`p-3 border-b border-gray-800 cursor-pointer flex justify-between group transition-colors ${selectedFolderId === folder.id ? 'bg-gray-800 border-l-4 border-l-blue-500' : 'hover:bg-gray-900'}`}
                        >
                            <span className={selectedFolderId === folder.id ? 'text-blue-400' : 'text-gray-400'}>{folder.name}</span>
                            <div className="flex gap-1 group-hover:opacity-100 opacity-60 transition-opacity">
                                <button
                                    onClick={(e) => handleRenameFolder(e, folder.id, folder.name)}
                                    className="text-gray-600 hover:text-blue-400"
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

            </aside>

            {/* Notes Sidebar */}
            <aside className="w-[300px] bg-[#111111] border border-gray-800 flex flex-col m-[10px_10px_10px_0] rounded-lg shadow-sm">
                <div className="p-4 border-b border-gray-800 flex flex-col gap-2 bg-[#0d0d0d]">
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
                                        className="pl-8 pr-8 py-1 text-sm border border-gray-700 bg-gray-900 text-gray-100 rounded flex-1 focus:border-blue-500 outline-none"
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
                                <div className="flex flex-col gap-2 p-2 bg-[#0d0d0d] rounded border border-gray-800">
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="keyword-search" className="text-[10px] font-bold text-gray-500 uppercase">Keywords</label>
                                        <input
                                            id="keyword-search"
                                            value={keywordSearch}
                                            onChange={e => setKeywordSearch(e.target.value)}
                                            placeholder="Comma separated..."
                                            className="px-2 py-1 text-xs border border-gray-700 bg-gray-900 text-gray-100 rounded"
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
                                                className="w-full px-2 py-1 text-xs border border-gray-700 bg-gray-900 text-gray-100 rounded"
                                            />
                                        </div>
                                        <div className="flex-1 flex flex-col gap-1">
                                            <label htmlFor="end-date" className="text-[10px] font-bold text-gray-500 uppercase">From</label>
                                            <input
                                                id="end-date"
                                                type="date"
                                                value={endDate}
                                                onChange={e => setEndDate(e.target.value)}
                                                className="w-full px-2 py-1 text-xs border border-gray-700 bg-gray-900 text-gray-100 rounded"
                                            />
                                        </div>
                                    </div>
                                </div>
                            )}

                            {/* Action Buttons - All in one row */}
                            <div className="flex gap-2 items-center">
                                <button
                                    onClick={() => setShowAdvancedSearch(!showAdvancedSearch)}
                                    className="p-1 text-xs hover:bg-gray-800 rounded text-gray-400 border border-gray-700"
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
                                    className="p-1 hover:bg-gray-800 rounded text-gray-400 transition-colors"
                                    title="Upload"
                                >
                                    <Upload size={18} />
                                </button>
                                <button
                                    onClick={onNewNote}
                                    className="p-1 hover:bg-gray-800 rounded text-gray-400 transition-colors"
                                    title="New Note"
                                >
                                    <Plus size={18} />
                                </button>
                            </div>
                        </>
                    )}
                </div>

                <div className="bg-[#0d0d0d] px-4 py-2 text-xs font-semibold text-gray-400 border-b border-gray-800">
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
                            className={`p-3 border-b border-gray-800 cursor-pointer transition-colors flex gap-2 items-start ${selectedNoteId === note.id ? 'bg-gray-800' : 'hover:bg-gray-900'}`}
                        >
                            <input
                                type="checkbox"
                                checked={selectedNoteIds.includes(note.id)}
                                onClick={(e) => e.stopPropagation()}
                                onChange={(e) => toggleNoteSelection(e as any, note.id)}
                                className="mt-1.5 cursor-pointer"
                            />
                            <div className="flex-1 overflow-hidden">
                                <div className="font-medium truncate text-gray-200">{note.title || "Untitled"}</div>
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
                    <div className="fixed inset-0 bg-black/70 z-50 flex items-center justify-center">
                        <div className="bg-[#111111] p-6 rounded-lg shadow-xl w-[400px] max-w-[90%] border border-gray-800">
                            <h3 className="text-lg font-bold mb-4 text-gray-100">Move {selectedNoteIds.length} Note(s)</h3>
                            <label className="block text-sm font-semibold text-gray-400 mb-2">
                                Select Destination Folder:
                            </label>
                            <select
                                value={selectedDestFolder}
                                onChange={e => setSelectedDestFolder(e.target.value)}
                                className="w-full border border-gray-700 bg-gray-900 text-gray-100 rounded p-2 mb-4"
                            >
                                <option value="">-- Select Folder --</option>
                                {folders.filter(f => f.id !== selectedFolderId).map(folder => (
                                    <option key={folder.id} value={folder.id} className="bg-gray-900 text-gray-100">{folder.name}</option>
                                ))}
                            </select>
                            <div className="flex gap-2 justify-end">
                                <button
                                    onClick={() => { setShowMoveModal(false); setSelectedDestFolder(""); }}
                                    className="px-4 py-2 border border-gray-700 rounded text-gray-400 hover:bg-gray-800"
                                >
                                    Cancel
                                </button>
                                <button
                                    onClick={handleBulkMove}
                                    className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 transition-colors"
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
