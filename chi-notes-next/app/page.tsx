"use client";

import { useState, useEffect } from "react";
import Sidebar from "@/components/Sidebar";
import Editor from "@/components/Editor";
import TitleBar from "@/components/TitleBar";
import About from "@/components/About";
import Technology from "@/components/Technology";
import ProfileModal from "@/components/auth/ProfileModal";
import { Note, Folder } from "@/lib/types";
import { api } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";

export default function Home() {
  const { user } = useAuth();
  const [selectedFolderId, setSelectedFolderId] = useState<string | null>(null);
  const [selectedNote, setSelectedNote] = useState<Note | null>(null);
  const [isDirty, setIsDirty] = useState(false);
  const [activeTab, setActiveTab] = useState<'notes' | 'about' | 'technology'>('notes');
  const [showProfile, setShowProfile] = useState(false);
  const [refreshKey, setRefreshKey] = useState(0);
  const [isSidebarOpen, setIsSidebarOpen] = useState(true);
  const [searchTerms, setSearchTerms] = useState<string[]>([]);
  const [folders, setFolders] = useState<Folder[]>([]);

  // Effect to switch to Home tab after login
  useEffect(() => {
    if (user) {
      setActiveTab('notes');
    }
  }, [!!user]);

  // Fetch folders and sync
  useEffect(() => {
    if (!user) {
      setFolders([]);
      return;
    }
    api.get<Folder[]>('/folders').then(data => setFolders(data || [])).catch(console.error);
  }, [user, refreshKey]);

  const handleSelectFolder = (id: string | null) => {
    if (isDirty && !confirm("Unsaved changes will be lost. Continue?")) {
      return;
    }
    setSelectedFolderId(id);
    setSelectedNote(null); // Clear note selection on folder change
    setIsDirty(false);
    setSearchTerms([]); // Clear search terms on folder change
  };

  const handleSelectNote = (note: Note | null) => {
    if (isDirty && note?.id !== selectedNote?.id && !confirm("Unsaved changes will be lost. Continue?")) {
      return;
    }

    setSelectedNote(note);
    setIsDirty(false);
  };

  const handleNewNote = () => {
    if (!selectedFolderId) {
      alert("Please select a folder first.");
      return;
    }
    const newNote: Note = {
      id: `new-${Date.now()}`, // Temp ID
      title: "",
      body_text: "",
      folder_id: selectedFolderId,
      user_id: "", // filled by backend or ignored
      is_binary: false,
      created_at: new Date().toISOString()
    };
    setSelectedNote(newNote);
  };

  const handleNoteSaved = (savedNote: Note) => {
    setSelectedNote(savedNote);
    setRefreshKey(prev => prev + 1);
  };

  const handleNoteDeleted = (id: string) => {
    setSelectedNote(null);
    setRefreshKey(prev => prev + 1);
  };

  const handleCreateFolder = async (name: string) => {
    try {
      await api.post('/folders', { name });
      setRefreshKey(prev => prev + 1);
    } catch (e: any) {
      alert(e.message || "Failed to create folder");
      throw e;
    }
  };

  const handleDeleteFolder = async (id: string) => {
    try {
      await api.del(`/folders/${id}`);
      if (selectedFolderId === id) {
        setSelectedFolderId(null);
        setSelectedNote(null);
      }
      setRefreshKey(prev => prev + 1);
    } catch (e: any) {
      alert(e.message || "Failed to delete folder");
    }
  };

  const handleRenameFolder = async (id: string, name: string) => {
    try {
      await api.patch(`/folders/${id}`, { name });
      setRefreshKey(prev => prev + 1);
    } catch (e: any) {
      alert(e.message || "Failed to rename folder");
      throw e;
    }
  };

  const handleBulkDelete = async (ids: string[]) => {
    await api.post('/notes/bulk-delete', { note_ids: ids });
    if (selectedNote && ids.includes(selectedNote.id)) {
      setSelectedNote(null);
    }
    setRefreshKey(prev => prev + 1);
  }

  const handleMoveNotes = async (noteIds: string[], folderId: string) => {
    try {
      await api.post('/notes/move', { note_ids: noteIds, dest_folder_id: folderId });
      setRefreshKey(prev => prev + 1);
      // Clear selection after successful move
      setSelectedNote(null);
    } catch (e: any) {
      alert("Move failed: " + e.message);
    }
  }

  const handleBeforeSearch = () => {
    if (isDirty && !confirm("Unsaved changes will be lost. Continue with search?")) {
      return false;
    }
    setSelectedNote(null);
    setIsDirty(false);
    return true;
  };

  const handleUpload = async (file: File) => {
    if (!selectedFolderId) {
      alert('Please select a target folder first.');
      return;
    }
    try {
      const newNote = await api.upload<Note>('/notes', file, { folder_id: selectedFolderId });
      setSelectedNote(newNote);
      setRefreshKey(prev => prev + 1);
    } catch (e: any) {
      alert("Upload failed: " + e.message);
    }
  };

  // if (!user) return null;

  return (
    <div className="flex flex-col h-screen bg-[var(--bg-app)] overflow-hidden transition-colors duration-300">
      <TitleBar
        activeTab={user ? activeTab : (activeTab === 'notes' ? 'about' : activeTab)}
        onTabChange={(tab) => {
          if (isDirty && !confirm("Unsaved changes will be lost. Continue?")) return;
          setActiveTab(tab);
        }}
        onProfileClick={() => setShowProfile(true)}
        refreshTrigger={refreshKey}
        isSidebarOpen={isSidebarOpen}
        onToggleSidebar={() => setIsSidebarOpen(!isSidebarOpen)}
      />

      <div className="flex-1 flex overflow-hidden">
        {activeTab === 'notes' && user ? (
          <>
            <div className={`transition-all duration-300 ease-in-out flex ${isSidebarOpen ? 'w-auto' : 'w-0 overflow-hidden opacity-0'}`}>
              <Sidebar
                refreshTrigger={refreshKey}
                folders={folders}
                selectedFolderId={selectedFolderId}
                selectedNoteId={selectedNote?.id || null}
                onSelectFolder={handleSelectFolder}
                onSelectNote={handleSelectNote}
                onNewNote={handleNewNote}
                onUpload={handleUpload}
                onCreateFolder={handleCreateFolder}
                onDeleteFolder={handleDeleteFolder}
                onRenameFolder={handleRenameFolder}
                onBulkDelete={handleBulkDelete}
                onMoveNotes={handleMoveNotes}
                onSearchTermsChange={setSearchTerms}
                onBeforeSearch={handleBeforeSearch}
              />
            </div>
            <div className="flex-1 overflow-y-auto">
              <Editor
                note={selectedNote}
                folders={folders}
                folderId={selectedFolderId}
                onSave={handleNoteSaved}
                onDelete={handleNoteDeleted}
                isDirty={isDirty}
                setIsDirty={setIsDirty}
                searchTerms={searchTerms}
              />
            </div>
          </>
        ) : activeTab === 'technology' ? (
          <Technology />
        ) : (
          <About />
        )}
      </div>

      <ProfileModal isOpen={showProfile} onClose={() => setShowProfile(false)} />
    </div >
  );
}
