const API_BASE = '';
let token = localStorage.getItem('token');
let currentFolderID = null;
let currentNoteID = null;
let saveTimeout = null;
let isDirty = false;
let isNewNote = false;
let pendingFile = null;
let regHumanVerified = false;
let loginHumanVerified = false;
let allNotes = []; // Local cache for currently viewed notes
const originalFetch = window.fetch;
window.fetch = async (...args) => {
    try {
        const response = await originalFetch(...args);
        if (response.status === 429) {
            alert('Too many requests. Please slow down and try again later.');
        }
        return response;
    } catch (error) {
        console.error('Fetch error:', error);
        alert('Server not available. Please check your connection or try again later.');
        throw new Error('Server not available. Please check your connection or try again later.');
    }
};

// DOM Elements
const app = {
    authOverlay: document.getElementById('auth-overlay'),
    mainLayout: document.getElementById('main-layout'),
    loginForm: document.getElementById('form-login'),
    registerForm: document.getElementById('form-register'),
    tabLogin: document.getElementById('tab-login'),
    tabRegister: document.getElementById('tab-register'),
    folderList: document.getElementById('folder-list'),
    noteList: document.getElementById('note-list'),
    editorEmpty: document.getElementById('editor-empty'),
    editorContent: document.getElementById('editor-content'),
    noteTitle: document.getElementById('note-title'),
    noteBody: document.getElementById('note-body'),
    noteDate: document.getElementById('note-date'),
    saveStatus: document.getElementById('save-status'),
    searchInput: document.getElementById('search-input'),
    fileInput: document.getElementById('note-file-input'),
    btnUpload: document.getElementById('btn-upload-note'),
    btnMoveSelected: document.getElementById('btn-move-selected'),
    moveModal: document.getElementById('move-modal'),
    moveFolderSelect: document.getElementById('move-folder-select'),
    btnConfirmMove: document.getElementById('btn-confirm-move'),
    btnCancelMove: document.getElementById('btn-cancel-move'),
    noteKeywords: document.getElementById('note-keywords'),
    btnToggleSearch: document.getElementById('btn-toggle-search'),
    searchBox: document.querySelector('.search-box'),
    notesContextTitle: document.getElementById('notes-context-title'),
    btnSaveNote: document.getElementById('btn-save-note'),
    btnDeleteSelected: document.getElementById('btn-delete-selected'),
    profileModal: document.getElementById('profile-modal'),
    btnProfile: document.getElementById('btn-profile'),
    btnSaveProfile: document.getElementById('btn-save-profile'),
    btnCloseProfile: document.getElementById('btn-close-profile'),
};

let selectedNoteIDs = new Set();
let allFolders = [];

function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('username');
    token = null;
    currentFolderID = null;
    currentNoteID = null;
    selectedNoteIDs.clear();
    updateBulkButtonsVisibility();

    // Clear UI state
    app.folderList.innerHTML = '';
    app.noteList.innerHTML = '';
    allNotes = [];
    app.editorContent.classList.add('hidden');
    app.editorEmpty.classList.remove('hidden');

    document.getElementById('login-human').checked = false;
    document.getElementById('reg-human').checked = false;
    loginHumanVerified = false;
    regHumanVerified = false;

    checkAuth();
}

// Auth Logic
// Auth Logic
function checkAuth() {
    if (token) {
        app.authOverlay.classList.add('hidden');
        app.mainLayout.classList.remove('hidden');
        document.getElementById('user-display').innerText = localStorage.getItem('username') || 'User';
        document.getElementById('auth-error').innerText = ''; // Clear error on successful auth state
        loadFolders();
    } else {
        app.authOverlay.classList.remove('hidden');
        app.mainLayout.classList.add('hidden');
        app.moveModal.classList.add('hidden');
    }
}

async function login(username, password) {
    try {
        if (!loginHumanVerified) throw new Error('Please confirm you are a human');

        const otpInput = document.getElementById('login-otp');
        const otp = otpInput.value;

        // If OTP is visible and has value, we are verifying 2FA
        if (document.getElementById('2fa-group').style.display !== 'none' && otp) {
            const res = await fetch(`${API_BASE}/verify-2fa`, {
                method: 'POST',
                body: JSON.stringify({ user_id: localStorage.getItem('temp_user_id'), otp }),
                headers: { 'Content-Type': 'application/json' }
            });
            if (!res.ok) {
                const data = await res.json().catch(() => ({}));
                throw new Error(data.message || 'Login failed');
            }
            const data = await res.json();
            token = data.token;
            localStorage.setItem('token', token);
            localStorage.setItem('username', username);
            checkAuth();
            return;
        }

        const res = await fetch(`${API_BASE}/login`, {
            method: 'POST',
            body: JSON.stringify({ username, password }),
            headers: { 'Content-Type': 'application/json' }
        });

        if (!res.ok) {
            const data = await res.json().catch(() => ({}));
            throw new Error(data.message || 'Login failed');
        }
        const data = await res.json();

        if (data.needs_2fa) {
            document.getElementById('2fa-group').style.display = 'block';
            localStorage.setItem('temp_user_id', data.user_id);
            alert("2FA Required: Please enter the code sent to your email (Mock: 123456)");
            return;
        }

        token = data.token;
        localStorage.setItem('token', token);
        localStorage.setItem('username', data.username);
        checkAuth();
    } catch (e) {
        document.getElementById('auth-error').innerText = e.message;
    }
}

async function register(username, password) {
    if (!regHumanVerified) throw new Error('Please confirm you are a human');

    const firstName = document.getElementById('reg-firstname').value;
    const lastName = document.getElementById('reg-lastname').value;
    const email = document.getElementById('reg-email').value;
    const mobile = document.getElementById('reg-mobile').value;

    try {
        const res = await fetch(`${API_BASE}/register`, {
            method: 'POST',
            body: JSON.stringify({
                username,
                password,
                first_name: firstName,
                last_name: lastName,
                email: email,
                mobile: mobile,
                human_token: regHumanVerified ? "human-verified" : ""
            }),
            headers: { 'Content-Type': 'application/json' }
        });
        if (!res.ok) {
            const data = await res.json();
            throw new Error(data.message || 'Registration failed');
        }
        // Auto login
        await login(username, password);
    } catch (e) {
        document.getElementById('auth-error').innerText = e.message;
    }
}

// Folders
async function loadFolders() {
    const res = await fetch(`${API_BASE}/folders`, {
        headers: { 'Authorization': `Bearer ${token}` }
    });
    if (res.status === 401) {
        logout();
        return;
    }
    const folders = await res.json();
    allFolders = folders || [];
    renderFolders(allFolders);
    if (allFolders.length > 0 && !currentFolderID) {
        selectFolder(allFolders[0].id);
    }
}

function renderFolders(folders) {
    app.folderList.innerHTML = '';
    folders.forEach(f => {
        const li = document.createElement('li');
        li.dataset.id = f.id;
        li.onclick = () => selectFolder(f.id);
        if (f.id === currentFolderID) li.classList.add('active');

        li.innerHTML = `
            <div class="folder-item">
                <span>${f.name}</span>
                <div class="folder-actions">
                    <button class="btn-rename-folder" title="Rename" style="font-size: 0.8rem;">✏️</button>
                    <button class="btn-delete-folder" title="Delete" style="font-size: 0.8rem;">🗑️</button>
                </div>
            </div>
        `;

        li.querySelector('.btn-rename-folder').onclick = (e) => {
            e.stopPropagation();
            renameFolder(f.id, f.name);
        };
        li.querySelector('.btn-delete-folder').onclick = (e) => {
            e.stopPropagation();
            deleteFolder(f.id, f.name);
        };

        app.folderList.appendChild(li);
    });
}

function updateContextTitle(title) {
    if (app.notesContextTitle) {
        app.notesContextTitle.innerText = title;
    }
}

async function renameFolder(id, oldName) {
    const newName = prompt("Enter new folder name:", oldName);
    if (!newName || newName === oldName) return;

    const res = await fetch(`${API_BASE}/folders/${id}`, {
        method: 'PATCH',
        body: JSON.stringify({ name: newName }),
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
        }
    });

    if (res.status === 409) return alert("Folder name already exists");
    if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        return alert(data.message || "Failed to rename folder");
    }

    loadFolders();
}

async function deleteFolder(id, name) {
    if (!confirm(`Are you sure you want to delete folder "${name}"? This will delete all notes within it.`)) return;

    const res = await fetch(`${API_BASE}/folders/${id}`, {
        method: 'DELETE',
        headers: { 'Authorization': `Bearer ${token}` }
    });

    if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        return alert(data.message || "Failed to delete folder");
    }

    if (currentFolderID === id) {
        currentFolderID = null;
        currentNoteID = null;
        renderEditorState();
        app.noteList.innerHTML = '';
    }
    loadFolders();
}

function selectFolder(id) {
    currentFolderID = id;
    currentNoteID = null;

    // Update UI active state
    Array.from(app.folderList.children).forEach(li => {
        li.classList.toggle('active', li.dataset.id === id);
    });

    const folder = allFolders.find(f => f.id === id);
    updateContextTitle(folder ? folder.name : 'Notes');
    loadNotes(id);
    renderEditorState();
}

function highlightFolder(id) {
    currentFolderID = id;
    Array.from(app.folderList.children).forEach(li => {
        li.classList.toggle('active', li.dataset.id === id);
    });
}

async function createFolder() {
    const name = prompt("Folder Name:");
    if (!name) return;
    const res = await fetch(`${API_BASE}/folders`, {
        method: 'POST',
        body: JSON.stringify({ name }),
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
        }
    });

    if (res.status === 409) {
        alert("A folder with this name already exists.");
        return;
    }

    if (!res.ok) {
        const data = await res.json().catch(() => ({}));
        alert(data.message || "Failed to create folder");
        return;
    }
    loadFolders();
}

// Notes
async function loadNotes(folderID, searchParams = {}) {
    let url = `${API_BASE}/notes?`;
    if (folderID) url += `folder_id=${folderID}&`;

    if (searchParams.q) url += `q=${encodeURIComponent(searchParams.q)}&`;
    if (searchParams.keyword) url += `keyword=${encodeURIComponent(searchParams.keyword)}&`;
    if (searchParams.start_date) url += `start_date=${encodeURIComponent(searchParams.start_date)}T00:00:00Z&`; // Append time for RFC3339
    if (searchParams.end_date) url += `end_date=${encodeURIComponent(searchParams.end_date)}T23:59:59Z&`;

    const res = await fetch(url, {
        headers: { 'Authorization': `Bearer ${token}` }
    });
    if (!res.ok) {
        if (res.status === 401) {
            logout();
            return;
        }
        console.error("Load Notes Failed", res.status);
        return;
    }
    allNotes = await res.json() || [];
    // Ensure sorting is correct even if API is off
    sortNotes(allNotes);
    selectedNoteIDs.clear();
    updateBulkButtonsVisibility();
    renderNotes(allNotes);
}

function renderNotes(notes) {
    app.noteList.innerHTML = '';

    // Add placeholder if creating a new note
    if (isNewNote) {
        const li = document.createElement('li');
        li.classList.add('note-li', 'active', 'draft');
        li.dataset.id = 'new';
        const title = app.noteTitle ? app.noteTitle.value : 'New Note';
        const icon = pendingFile ? '📎 ' : '';
        li.innerHTML = `
            <div class="note-item-content">
                <input type="checkbox" disabled class="note-checkbox">
                <span class="title" title="${title}">${icon}* ${title}</span>
                <span class="date">Draft</span>
            </div>
        `;
        app.noteList.appendChild(li);
    }

    notes.forEach(n => {
        const li = document.createElement('li');
        li.dataset.id = n.id;
        li.classList.add('note-li');
        if (n.id === currentNoteID) li.classList.add('active');

        const icon = n.is_binary ? '📎 ' : '';
        const fullTitle = n.title || 'Untitled';
        const displayTitle = fullTitle.length > 40 ? fullTitle.substring(0, 40) + '...' : fullTitle;
        const dateStr = n.updated_at || n.created_at;
        const date = new Date(dateStr).toLocaleDateString([], { month: '2-digit', day: '2-digit', year: 'numeric' });

        li.innerHTML = `
            <div class="note-item-content">
                <input type="checkbox" class="note-checkbox" data-id="${n.id}">
                <span class="title" title="${fullTitle}">${icon}${displayTitle}</span>
                <span class="date" title="Updated: ${new Date(dateStr).toLocaleString()}">${date}</span>
            </div>
        `;

        // Selection logic
        const cb = li.querySelector('.note-checkbox');
        cb.checked = selectedNoteIDs.has(n.id);
        cb.onclick = (e) => {
            e.stopPropagation();
            if (cb.checked) selectedNoteIDs.add(n.id);
            else selectedNoteIDs.delete(n.id);
            updateBulkButtonsVisibility();
        };

        li.onclick = async () => {
            if (await checkUnsavedChanges()) {
                selectNote(n);
            }
        };
        app.noteList.appendChild(li);
    });
}

function updateBulkButtonsVisibility() {
    if (selectedNoteIDs.size > 0) {
        app.btnMoveSelected.classList.remove('hidden');
        app.btnDeleteSelected.classList.remove('hidden');
    } else {
        app.btnMoveSelected.classList.add('hidden');
        app.btnDeleteSelected.classList.add('hidden');
    }
}

async function openMoveModal() {
    app.moveFolderSelect.innerHTML = '';
    allFolders.forEach(f => {
        const opt = document.createElement('option');
        opt.value = f.id;
        opt.innerText = f.name;
        // Don't disable current folder as user might be moving from search results
        app.moveFolderSelect.appendChild(opt);
    });
    app.moveModal.classList.remove('hidden');
}

async function moveSelectedNotes() {
    const destFolderID = app.moveFolderSelect.value;
    if (!destFolderID) return;

    try {
        const res = await fetch(`${API_BASE}/notes/move`, {
            method: 'POST',
            body: JSON.stringify({
                note_ids: Array.from(selectedNoteIDs),
                dest_folder_id: destFolderID
            }),
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            }
        });

        if (!res.ok) throw new Error('Failed to move notes');

        app.moveModal.classList.add('hidden');
        selectedNoteIDs.clear();
        updateBulkButtonsVisibility();

        // Reload current view
        if (currentFolderID) {
            loadNotes(currentFolderID);
        } else {
            // Global search reload (trigger search again)
            document.getElementById('btn-search').click();
        }
        alert('Notes moved successfully');
    } catch (e) {
        alert(e.message);
    }
}


async function selectNote(listNote) {
    currentNoteID = listNote.id;

    // Fetch full note details to get body/binary content
    const res = await fetch(`${API_BASE}/notes/${listNote.id}`, {
        headers: { 'Authorization': `Bearer ${token}` }
    });

    if (res.status === 401) {
        logout();
        return;
    }

    if (!res.ok) {
        console.error("Failed to fetch full note details");
        return;
    }
    const note = await res.json();

    // Highlight folder context if exists
    if (note.folder_id) {
        highlightFolder(note.folder_id);
    }

    // Update UI active state in list
    Array.from(app.noteList.children).forEach(li => {
        li.classList.toggle('active', li.dataset.id === note.id);
    });

    // Load into Editor
    renderEditorState(note);
    app.noteTitle.value = note.title || '';

    // Binary Handling
    const binView = document.getElementById('binary-viewer');
    if (note.is_binary) {
        app.noteBody.classList.add('hidden');
        app.noteBody.value = ''; // Ensure cleared so it doesn't get sent accidentally
        if (!binView) {
            // Create if missing
            const div = document.createElement('div');
            div.id = 'binary-viewer';
            div.style.padding = '20px';
            div.style.textAlign = 'center';
            app.editorContent.querySelector('.editor-header').after(div);
        }
        const viewer = document.getElementById('binary-viewer');
        viewer.classList.remove('hidden');
        // Create download link
        // SQLite stores BLOB. Go JSON marshaller encodes nil/[]byte as Base64 string.
        const mime = note.mime_type || 'application/octet-stream';
        viewer.innerHTML = `
            <p>This is a binary file (${mime})</p>
            <a href="data:${mime};base64,${note.body_binary}" download="${note.title}" style="display:inline-block; margin-top:10px; padding:10px 20px; background:#007bff; color:white; text-decoration:none; border-radius:4px;">Download</a>
        `;
    } else {
        app.noteBody.classList.remove('hidden');
        if (binView) binView.classList.add('hidden');
        app.noteBody.value = note.body_text || '';
    }

    app.noteKeywords.value = note.keywords || '';
    const dateStr = note.updated_at || note.created_at;
    app.noteDate.innerText = dateStr ? new Date(dateStr).toLocaleString() : 'New Note';
    isDirty = false;
    isNewNote = false;
    pendingFile = null;
    app.saveStatus.innerText = "Saved";
}

async function createNote() {
    if (!currentFolderID) return alert("Select a folder first");

    if (!await checkUnsavedChanges()) return;

    currentNoteID = 'new';
    isNewNote = true;
    pendingFile = null;
    isDirty = true;

    renderEditorState();

    app.noteTitle.value = 'New Note';
    app.noteKeywords.value = '';
    app.noteBody.value = '';
    app.noteBody.classList.remove('hidden');
    app.noteDate.innerText = 'Now (unsaved)';
    app.saveStatus.innerText = "Unsaved changes";

    const binView = document.getElementById('binary-viewer');
    if (binView) binView.classList.add('hidden');

    // Deselect from list
    Array.from(app.noteList.children).forEach(li => li.classList.remove('active'));

    // Re-render list to include the draft placeholder
    loadNotes(currentFolderID);
}

function renderEditorState(note) {
    if (currentNoteID) {
        app.editorEmpty.classList.add('hidden');
        app.editorContent.classList.remove('hidden');
    } else {
        app.editorEmpty.classList.remove('hidden');
        app.editorContent.classList.add('hidden');
    }
}

// Note Save
async function saveNote() {
    if (!currentNoteID) return;

    app.saveStatus.innerText = "Saving...";

    let res;
    try {
        if (isNewNote) {
            if (pendingFile) {
                // Multi-part create
                const formData = new FormData();
                formData.append('title', app.noteTitle.value);
                formData.append('folder_id', currentFolderID);
                formData.append('keywords', app.noteKeywords.value);
                formData.append('is_binary', 'true');
                formData.append('file', pendingFile);

                res = await fetch(`${API_BASE}/notes`, {
                    method: 'POST',
                    body: formData,
                    headers: { 'Authorization': `Bearer ${token}` }
                });
            } else {
                // JSON create
                res = await fetch(`${API_BASE}/notes`, {
                    method: 'POST',
                    body: JSON.stringify({
                        title: app.noteTitle.value,
                        body_text: app.noteBody.value,
                        keywords: app.noteKeywords.value,
                        folder_id: currentFolderID
                    }),
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${token}`
                    }
                });
            }
        } else {
            // Update existing
            const payload = {
                title: app.noteTitle.value,
                keywords: app.noteKeywords.value
            };
            const binView = document.getElementById('binary-viewer');
            if (!binView || binView.classList.contains('hidden')) {
                payload.body_text = app.noteBody.value;
            }

            res = await fetch(`${API_BASE}/notes/${currentNoteID}`, {
                method: 'PATCH',
                body: JSON.stringify(payload),
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                }
            });
        }

        if (!res.ok) {
            const data = await res.json().catch(() => ({}));
            throw new Error(data.message || 'Failed to save');
        }

        const savedNote = await res.json();
        isDirty = false;
        isNewNote = false;
        pendingFile = null;
        currentNoteID = savedNote.id;
        app.saveStatus.innerText = "Saved";

        // Update local cache instead of full reload
        const idx = allNotes.findIndex(n => n.id === savedNote.id);
        if (idx !== -1) {
            allNotes[idx] = savedNote;
        } else {
            allNotes.unshift(savedNote);
        }
        // Sort by updated_at Desc
        sortNotes(allNotes);

        renderNotes(allNotes);
        selectNote(savedNote);

    } catch (e) {
        app.saveStatus.innerText = "Error Saving";
        alert(e.message);
    }
}

async function checkUnsavedChanges() {
    if (isDirty) {
        if (confirm("You have unsaved changes. Do you want to save them before moving?")) {
            await saveNote();
            return !isDirty; // If save failed, isDirty is still true
        } else {
            if (confirm("Discard unsaved changes?")) {
                isDirty = false;
                isNewNote = false;
                pendingFile = null;
                return true;
            }
            return false;
        }
    }
    return true;
}

function handleInput() {
    if (!currentNoteID) return;
    isDirty = true;
    app.saveStatus.innerText = "Unsaved changes";

    if (isNewNote) {
        // Sync draft title in sidebar
        const draftLi = app.noteList.querySelector('.note-li.draft');
        if (draftLi) {
            const titleSpan = draftLi.querySelector('.title');
            if (titleSpan) {
                const title = app.noteTitle.value || 'New Note';
                const icon = pendingFile ? '📎 ' : '';
                titleSpan.innerText = `${icon}* ${title}`;
                titleSpan.title = title;
            }
        }
    }
}

async function deleteSelectedNotes() {
    if (selectedNoteIDs.size === 0) return;
    if (!confirm(`Delete ${selectedNoteIDs.size} selected notes?`)) return;

    try {
        const res = await fetch(`${API_BASE}/notes/bulk-delete`, {
            method: 'POST',
            body: JSON.stringify({
                note_ids: Array.from(selectedNoteIDs)
            }),
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            }
        });

        if (!res.ok) {
            const data = await res.json().catch(() => ({}));
            throw new Error(data.message || 'Failed to delete notes');
        }

        selectedNoteIDs.clear();
        updateBulkButtonsVisibility();

        // Update local cache
        const idsToDelete = new Set(Array.from(selectedNoteIDs));
        allNotes = allNotes.filter(n => !idsToDelete.has(n.id));

        currentNoteID = null;
        renderNotes(allNotes);
        renderEditorState();
    } catch (e) {
        alert("Error deleting notes: " + e.message);
    }
}

// Event Listeners
document.getElementById('btn-login').onclick = () => login(
    document.getElementById('login-username').value,
    document.getElementById('login-password').value
);
document.getElementById('btn-register').onclick = () => register(
    document.getElementById('reg-username').value,
    document.getElementById('reg-password').value
);

document.getElementById('reg-human').addEventListener('change', (e) => {
    if (e.isTrusted) {
        regHumanVerified = e.target.checked;
    } else {
        e.target.checked = false;
        regHumanVerified = false;
        alert("Programmatic check detected. Real humans only!");
    }
});

document.getElementById('login-human').addEventListener('change', (e) => {
    if (e.isTrusted) {
        loginHumanVerified = e.target.checked;
    } else {
        e.target.checked = false;
        loginHumanVerified = false;
        alert("Programmatic check detected. Real humans only!");
    }
});

document.getElementById('btn-logout').onclick = logout;

app.tabLogin.onclick = () => {
    app.loginForm.style.display = 'block';
    app.registerForm.style.display = 'none';
    app.tabLogin.classList.add('active');
    app.tabRegister.classList.remove('active');
    document.getElementById('auth-error').innerText = '';
    document.getElementById('login-human').checked = false;
    loginHumanVerified = false;
};
app.tabRegister.onclick = () => {
    app.loginForm.style.display = 'none';
    app.registerForm.style.display = 'block';
    app.tabRegister.classList.add('active');
    app.tabLogin.classList.remove('active');
    document.getElementById('auth-error').innerText = '';
    document.getElementById('reg-human').checked = false;
    regHumanVerified = false;
};

document.getElementById('btn-new-folder').onclick = createFolder;
document.getElementById('btn-new-note').onclick = createNote;
if (app.btnUpload) {
    app.btnUpload.onclick = () => app.fileInput.click();
    app.fileInput.onchange = async (e) => {
        const file = e.target.files[0];
        if (!file) return;
        if (!currentFolderID) return alert("Select a folder first");

        if (!await checkUnsavedChanges()) return;

        // UI-only binary note state
        currentNoteID = 'new';
        isNewNote = true;
        pendingFile = file;
        isDirty = true;

        renderEditorState();

        app.noteTitle.value = file.name;
        app.noteKeywords.value = '';
        app.noteBody.classList.add('hidden');
        app.noteDate.innerText = 'Binary Upload Pending';
        app.saveStatus.innerText = "Unsaved changes";

        let binView = document.getElementById('binary-viewer');
        if (!binView) {
            const div = document.createElement('div');
            div.id = 'binary-viewer';
            div.style.padding = '20px';
            div.style.textAlign = 'center';
            app.editorContent.querySelector('.editor-header').after(div);
            binView = div;
        }
        binView.classList.remove('hidden');
        binView.innerHTML = `<p>Upload pending: <strong>${file.name}</strong> (${(file.size / 1024).toFixed(1)} KB)</p><p style="color: #666; font-size: 0.8rem;">Click [Save] to create note and upload file.</p>`;

        app.fileInput.value = ''; // Reset
        Array.from(app.noteList.children).forEach(li => li.classList.remove('active'));

        // Re-render list to show binary draft
        loadNotes(currentFolderID);
    };
}

document.getElementById('btn-delete-note').onclick = async () => {
    if (isNewNote) {
        if (!confirm("Discard this new note?")) return;
        currentNoteID = null;
        isNewNote = false;
        pendingFile = null;
        renderEditorState();
        return;
    }

    if (!confirm("Delete note?")) return;
    await fetch(`${API_BASE}/notes/${currentNoteID}`, {
        method: 'DELETE',
        headers: { 'Authorization': `Bearer ${token}` }
    });

    // Update local cache
    allNotes = allNotes.filter(n => n.id !== currentNoteID);
    currentNoteID = null;
    renderNotes(allNotes);
    renderEditorState();
};

document.getElementById('btn-search').onclick = () => {
    const q = document.getElementById('search-input').value;
    const keyword = document.getElementById('search-keyword').value;
    const start = document.getElementById('search-start').value;
    const end = document.getElementById('search-end').value;

    updateContextTitle('Search Results');
    currentNoteID = null;
    renderEditorState();
    loadNotes(null, { q, keyword, start_date: start, end_date: end });
    // Clear folder selection visual when searching globally
    currentFolderID = null;
    Array.from(app.folderList.children).forEach(li => li.classList.remove('active'));
};

document.getElementById('btn-clear-search').onclick = () => {
    document.getElementById('search-input').value = '';
    document.getElementById('search-keyword').value = '';
    document.getElementById('search-start').value = '';
    document.getElementById('search-end').value = '';
    currentNoteID = null;
    renderEditorState();
    if (localStorage.getItem('token')) loadFolders(); // Reload folders/notes
};


app.noteTitle.oninput = handleInput;
app.noteBody.oninput = handleInput;
app.noteKeywords.oninput = handleInput;

app.btnSaveNote.onclick = saveNote;
app.btnDeleteSelected.onclick = deleteSelectedNotes;
app.btnToggleSearch.onclick = () => {
    app.searchBox.classList.toggle('hidden');
};

app.btnMoveSelected.onclick = openMoveModal;
app.btnCancelMove.onclick = () => app.moveModal.classList.add('hidden');
app.btnConfirmMove.onclick = moveSelectedNotes;

// Profile management
async function openProfileModal() {
    app.profileModal.classList.remove('hidden');
    document.getElementById('profile-msg').innerText = '';
    await loadProfile();
}

async function loadProfile() {
    try {
        const res = await fetch(`${API_BASE}/profile`, {
            headers: { 'Authorization': `Bearer ${token}` }
        });
        if (!res.ok) throw new Error('Failed to load profile');
        const user = await res.json();
        document.getElementById('prof-firstname').value = user.first_name || '';
        document.getElementById('prof-lastname').value = user.last_name || '';
        document.getElementById('prof-email').value = user.email || '';
        document.getElementById('prof-mobile').value = user.mobile || '';
        document.getElementById('prof-dob').value = user.dob || '';

        const emailStat = document.getElementById('email-verified-status');
        emailStat.innerText = user.email_verified ? 'Verified ✓' : 'Unverified ✗';
        emailStat.style.color = user.email_verified ? 'green' : 'red';

        const mobileStat = document.getElementById('mobile-verified-status');
        mobileStat.innerText = user.mobile_verified ? 'Verified ✓' : 'Unverified ✗';
        mobileStat.style.color = user.mobile_verified ? 'green' : 'red';

    } catch (e) {
        alert(e.message);
    }
}

async function saveProfile() {
    const msg = document.getElementById('profile-msg');
    msg.innerText = 'Saving...';
    msg.style.color = 'blue';

    const updates = {
        first_name: document.getElementById('prof-firstname').value,
        last_name: document.getElementById('prof-lastname').value,
        email: document.getElementById('prof-email').value,
        mobile: document.getElementById('prof-mobile').value,
        dob: document.getElementById('prof-dob').value
    };

    const oldPass = document.getElementById('prof-old-pass').value;
    const newPass = document.getElementById('prof-new-pass').value;

    if (newPass && newPass.length < 10) {
        msg.innerText = 'New password must be at least 10 characters long';
        msg.style.color = 'red';
        return;
    }

    if (newPass && !oldPass) {
        msg.innerText = 'Old password is required to set a new password';
        msg.style.color = 'red';
        return;
    }

    try {
        // Update basic info
        const res = await fetch(`${API_BASE}/profile`, {
            method: 'PATCH',
            body: JSON.stringify(updates),
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${token}`
            }
        });
        if (!res.ok) {
            const data = await res.json().catch(() => ({}));
            throw new Error(data.message || 'Failed to update profile');
        }

        // Update password if provided
        if (oldPass && newPass) {
            const passRes = await fetch(`${API_BASE}/password`, {
                method: 'POST',
                body: JSON.stringify({ old_password: oldPass, new_password: newPass }),
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                }
            });
            if (!passRes.ok) {
                const data = await passRes.json().catch(() => ({}));
                throw new Error(data.message || 'Password update failed');
            }
            document.getElementById('prof-old-pass').value = '';
            document.getElementById('prof-new-pass').value = '';
        }

        msg.innerText = 'Profile updated successfully!';
        msg.style.color = 'green';
        setTimeout(() => {
            loadProfile(); // Refresh verified status
        }, 1000);
    } catch (e) {
        msg.innerText = e.message;
        msg.style.color = 'red';
    }
}

function sortNotes(notes) {
    notes.sort((a, b) => {
        const dA = new Date(a.updated_at || a.created_at);
        const dB = new Date(b.updated_at || b.created_at);
        const timeA = isNaN(dA.getTime()) ? 0 : dA.getTime();
        const timeB = isNaN(dB.getTime()) ? 0 : dB.getTime();
        return timeB - timeA;
    });
}

app.btnProfile.onclick = openProfileModal;
app.btnSaveProfile.onclick = saveProfile;
app.btnCloseProfile.onclick = () => app.profileModal.classList.add('hidden');

// Init
checkAuth();
