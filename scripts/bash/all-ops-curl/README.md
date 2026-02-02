# API Testing Scripts

This directory contains curl scripts for testing all public and protected routes in the chi-notes application.

## Prerequisites

- Backend server running on `http://localhost:8080`
- `curl` and `bash` installed

## Workflow

### Step 1: Public Routes (Authentication)

1. **Register a new user**

   ```bash
   ./01_register.sh
   ```

   This creates user `testuser` with password `password123`.

2. **Get OTP from logs**

   ```bash
   grep -A 2 "OTP for testuser" logs/app.log | tail -1
   ```

   Or manually check `logs/app.log` for the OTP.

3. **Verify email**

   ```bash
   ./02_verify_email.sh <OTP>
   ```

   Replace `<OTP>` with the actual OTP from logs.

4. **Login and get JWT token**

   ```bash
   ./03_login.sh
   ```

   This will display the JWT token. Export it:

   ```bash
   export JWT_TOKEN="<your-token-here>"
   ```

### Step 2: Protected Routes (Profile)

1. **Get user profile**

   ```bash
   ./04_get_profile.sh
   ```

2. **Get storage quota**

   ```bash
   ./05_get_quota.sh
   ```

3. **Update profile**

   ```bash
   ./06_update_profile.sh
   ```

4. **Update password** (optional)

   ```bash
   ./07_update_password.sh
   ```

   Note: You'll need to login again after changing password.

### Step 3: Folder Operations

1. **Create a folder**

   ```bash
   ./08_create_folder.sh
   ```

   This will display the folder ID. Export it:

   ```bash
   export FOLDER_ID="<your-folder-id>"
   ```

2. **Get all folders**

    ```bash
    ./09_get_folders.sh
    ```

3. **Rename a folder**

    ```bash
    ./10_rename_folder.sh
    ```

4. **Delete a folder** (optional - do this at the end)

    ```bash
    ./11_delete_folder.sh
    ```

### Step 4: Note Operations

1. **Create a text note**

    ```bash
    ./12_create_note.sh
    ```

    This will display the note ID. Export it:

    ```bash
    export NOTE_ID="<your-note-id>"
    ```

2. **Create a binary note (file upload)**

    ```bash
    ./13_create_binary_note.sh
    ```

    Or with a specific file:

    ```bash
    FILE_PATH=/path/to/file.pdf ./13_create_binary_note.sh
    ```

3. **Get notes by folder**

    ```bash
    ./14_get_notes_by_folder.sh
    ```

4. **Get a single note**

    ```bash
    ./15_get_note.sh
    ```

5. **Search notes (full-text)**

    ```bash
    ./16_search_notes.sh
    ```

    Or with custom query:

    ```bash
    SEARCH_QUERY="content" ./16_search_notes.sh
    ```

6. **Search by keyword (title)**

    ```bash
    ./17_search_by_keyword.sh
    ```

    Or with custom keyword:

    ```bash
    KEYWORD="Test" ./17_search_by_keyword.sh
    ```

7. **Update a note**

    ```bash
    ./18_update_note.sh
    ```

8. **Download a binary note**

    ```bash
    ./19_download_note.sh
    ```

    Or save to specific location:

    ```bash
    OUTPUT_FILE=/path/to/save.pdf ./19_download_note.sh
    ```

9. **Move notes to another folder**

    ```bash
    # First create another folder and get its ID
    DEST_FOLDER_ID="<another-folder-id>" ./20_move_notes.sh
    ```

10. **Delete a single note**

    ```bash
    ./21_delete_note.sh
    ```

11. **Bulk delete multiple notes**

    ```bash
    NOTE_IDS='["note-id-1","note-id-2","note-id-3"]' ./22_bulk_delete_notes.sh
    ```

## Quick Start (All Steps)

```bash
# Make all scripts executable
chmod +x *.sh

# 1. Register
./01_register.sh

# 2. Get OTP from logs
OTP=$(grep -o -e '"username":"testuser","otp":"[0-9A-F]*"' logs/app.log | tail -1 | cut -d'"' -f8)

# 3. Verify email
./02_verify_email.sh $OTP

# 4. Login and export token
export JWT_TOKEN=$(./03_login.sh | grep -o '"token":"[^"]*' | tail -1 | cut -d'"' -f4)

# 5. Create folder and export ID
export FOLDER_ID=$(./08_create_folder.sh | grep -o '"id":"[^"]*' | tail -1 | cut -d'"' -f4)

# 6. Create note and export ID
export NOTE_ID=$(./12_create_note.sh | grep -o '"id":"[^"]*' | tail -1 | cut -d'"' -f4)

# 7. Run any other operations
./04_get_profile.sh
./09_get_folders.sh
./14_get_notes_by_folder.sh
./15_get_note.sh
```

## Environment Variables

- `JWT_TOKEN` - JWT authentication token (required for all protected routes)
- `FOLDER_ID` - Folder ID for folder/note operations
- `NOTE_ID` - Note ID for note operations
- `DEST_FOLDER_ID` - Destination folder ID for move operations
- `SEARCH_QUERY` - Search query for full-text search
- `KEYWORD` - Keyword for title search
- `FILE_PATH` - File path for binary note upload
- `OUTPUT_FILE` - Output file path for note download
- `NOTE_IDS` - JSON array of note IDs for bulk delete

## Notes

- All scripts check for required environment variables and will error if not set
- Scripts are numbered in a logical execution order
- The backend must be running on `http://localhost:8080`
- Check `logs/app.log` for OTP and other server-side information
