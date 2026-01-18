# Chi-Taps Conversation Task Summary

This document provides a summary of tasks and objectives extracted from the most recent 20 conversations for the **chi-taps** project, in reverse chronological order.

---

## [2026-01-17] Fix UI Validation and State

**ID:** `04f329e0-8fd6-462b-af77-f0b5fbb0e078`

### Objectives

- [ ] Enforce minimum 10-character length for new passwords during profile updates.
- [ ] Prevent blank first and last names in profile updates with appropriate error messages.
- [ ] Ensure the notes list and other UI elements are cleared upon logout (data persistence fix).
- [ ] Clear lingering error messages on login/registration or profile modals after successful actions or navigation.

---

## [2026-01-16] Standardize JSON Error Handling

**ID:** `e99e1264-a2bb-44db-bbee-d38a2e667de5`

### Objectives

- [ ] Implement a `JSONError` backend helper for consistent error responses.
- [ ] Update `auth.go`, `notes.go`, and `folders.go` to use the helper.
- [ ] Refactor frontend (`web/js/app.js`) to parse and display standardized JSON errors.
- [ ] Verify error handling for registration, CRUD, and login flows.

---

## [2026-01-15] Implementing User Profile Constraints

**ID:** `00c2e858-65ad-4078-9607-402fd5584c51`

### Objectives

- [ ] Implement constraints and validation for user profile fields.

---

## [2026-01-15] Fix Undefined Lumberjack Logger

**ID:** `6de0f300-8bef-43d2-b42b-9d26e372757d`

### Objectives

- [ ] Resolve `undefined: lumberjack.Logger` error in `main.go`.
- [ ] Migrate to correct `lumberjack` v3 usage (e.g., `lumberjack.NewRoller`).
- [ ] Verify compilation and execution.

---

## [2026-01-15] Fixing FTS Data Loss

**ID:** `d88e04a9-7aab-4b8d-9984-b7f4177c45f3`

### Objectives

- [ ] Fix bug causing `notes_fts_data` table to empty on server restart.
- [ ] Ensure Full-Text Search (FTS) persistence for existing notes after restarts.

---

## [2026-01-14] Debugging Operation Error

**ID:** `fecfceff-c195-419d-a867-f15e68b3a880`

### Objectives

- [ ] Resolve `undefined: Operation` error in `middleware.go`.

---

## [2026-01-13] Enhance Test Client Note Handling

**ID:** `c31d61ab-2f4d-43d0-af08-06d895a9c89b`

### Objectives

- [ ] Modify `cmd/test-client/main.go` to capture `noteID` from `POST /notes` responses.
- [ ] Store captured `noteID`s in the `user.NoteIDs` slice.
- [ ] Enable dynamic note selection for `update` and `get` operations in load tests.

---

## [2026-01-12] Refine Logging and Rate Limiting

**ID:** `071b50e8-5968-4b46-a12b-6cf07f826ca7`

### Objectives

- [ ] Enhance logs with specific fields: `method`, `status`, `usrid`, `folderid`, `noteid`, `op`, and `time_ms`.
- [ ] Fix rate limiting middleware to return `429 Too Many Requests`.
- [ ] Implement UI feedback for rate-limited requests.

---

## [2026-01-09] Refine UI and Add Load Testing

**ID:** `5331ae37-9e65-4d55-9a21-f9ffff7ce393`

### Objectives

- [ ] Implement Bulk Delete in Web UI using the backend `BulkDelete` endpoint.
- [ ] Refactor note list display: checkbox, truncated title (40 chars), and date on a single line.
- [ ] Clear note detail editor on search or folder selection.
- [ ] Develop a Go-based load testing client in `cmd/test-client` (e.g., using Vegeta).

---

## [2026-01-07] MockNoteRepository Type Error

**ID:** `930fbd90-f529-4f27-a9bf-87c13dd44366`

### Objectives

- [ ] Fix type mismatch error: `cannot use repo (variable of type *MockNoteRepository...)`.

---

## [2026-01-06] Refine Frontend and Backend Logic

**ID:** `dc986779-b998-42cf-bbbd-a98a60f80367`

### Objectives

- [ ] Implement contentless FTS (`notes_fts`) for enhanced security (encryption at rest).
- [ ] Ensure FTS handles binary notes correctly and deletes entries on note removal.
- [ ] Implement `BulkDelete` in `NoteService` and `SQLiteAdapter`.
- [ ] Fix folder name capitalization in the Web UI.

---

## [2026-01-05] Debugging FTS Search Failure

**ID:** `f2f0579f-3733-44e4-881c-4c2d0412b17b`

### Objectives

- [ ] Add verbose logging for FTS indexing and search in `sqlite.go`.
- [ ] Implement encryption/FTS sync logic in `NoteService.Update`.
- [ ] Fix `Adapter.Update` to synchronize `notes_fts` with the `notes` table.
- [ ] Perform E2E verification of FTS with encrypted notes.

---

## [2026-01-05] Verify Login and Frontend

**ID:** `86d20810-c21e-472c-8573-360e588a71f3`

### Objectives

- [ ] Verify fix for SQL scan error in `GetAuthState`.
- [ ] Ensure FTS5 searchability for encrypted notes.
- [ ] Inspect UI for branding ("ChiNotes"), profile fields, and 2FA readiness.

---

## [2026-01-05] Fixing Login and Frontend

**ID:** `13aabd7f-1d1a-4990-8857-a74c874d9fac`

### Objectives

- [ ] Fix critical SQL scan error in `GetAuthState` to enable login.
- [ ] Implement `PlaintextBody` in the `Note` model for FTS indexing of encrypted notes.
- [ ] Update frontend branding and registration form fields.
- [ ] Prepare UI for 2FA flow.

---

## [2026-01-01] Web UI Enhancement and Refinement

**ID:** `18c8d93b-d0ee-47d0-842f-39104c50fd4b`

### Objectives

- [ ] Implement/verify: hidden search box, contextual titles, manual save with warning, and bulk deletion.
- [ ] Resolve browser caching and JavaScript errors affecting UI visibility.
- [ ] Refine folder sidebar layout spacing.
- [ ] Fix folder list visibility/functionality.

---

## [2026-01-01] Fix Unused Constant Warning

**ID:** `df9c3ad8-0460-4b75-bbec-092e1d506b92`

### Objectives

- [ ] Resolve "const 'expirationTime' is unused" warning in `tokens.go`.

---

## [2025-12-31] Improving Code Observability

**ID:** `4f49dfb9-058d-48db-9aac-e4df58e96cd0`

### Objectives

- [ ] Implement robust logging with file rotation and compression.
- [ ] Add structured key-value logging with user IDs.
- [ ] Add comprehensive package and function-level documentation.
- [ ] Implement unit and performance tests.

---

## [2026-01-01] Refactor Routing With Tagged Switch

**ID:** `311db324-29c2-4b5f-bedb-02bd7ce9481a`

### Objectives

- [ ] Refactor `main.go` routing from `if-else if` to tagged `switch` statements for better readability and maintainability.

---

## [2025-12-29] Enhance Folder Management and UI

**ID:** `d0890547-97f1-4c11-a806-117cf6551b55`

### Objectives

- [ ] Implement folder rename in backend, Web UI, and TUI.
- [ ] Add delete folder feature to Web UI.
- [ ] Update Web UI aesthetics (borders, distinct note fields, keywords input).
- [ ] Extend TUI client with binary note upload/download.

---

## [2025-12-28] Fixing Folder Move UI

**ID:** `75562a14-3c61-45ae-96cc-4150bb1b97b1`

### Objectives

- [ ] Fix broken folder move icon in Web UI.
- [ ] Resolve issue where move destination modal appears only on logout.
- [ ] Ensure folder move functionality is correctly triggered and handled.
