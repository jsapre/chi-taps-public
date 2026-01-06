# ChiNotes - Secure Sharded Note Taking App

ChiNotes is a high-performance, secure, and privacy-focused note-taking application built with Go and SQLite. It demonstrates advanced concepts like database sharding, encryption at rest, and full-text search.

## Features

- **Secure Storage**: Notes are encrypted at rest.
- **User Privacy**: Individual User Shards – data is distributed across multiple SQLite databases.
- **Full-Text Search (FTS)**: Powerful search capabilities (FTS5) for note titles, content, and keywords.
- **Folders & Organization**: Organize notes into folders.
- **Binary Support**: Upload and store binary files (images, PDFs) alongside text notes.
- **Security**: Warning on unsaved changes, JWT Authentication, and 2FA (TOTP) support.
- **Modern UI**: Clean, responsive single-page application (SPA).

## Tech Stack

- **Backend**: Go (Golang) 1.22+
- **Database**: SQLite (with sharding and WAL mode)
- **Web Server**: Standard library `net/http` + `chi` (implied by repo name, but actually using standard mux in latest refactor).
- **Frontend**: Vanilla HTML5, CSS3, JavaScript (ES6+). No heavy frameworks.

## Getting Started

### Prerequisites

- Go 1.22 or higher
- Make (optional, for build commands)
- GCC (for CGO, required by go-sqlite3)

### Installation

1. Clone the repository:

    ```bash
    git clone https://github.com/tnchi/chi-taps.git
    cd chi-taps
    ```

2. Install dependencies:

    ```bash
    go mod download
    ```

3. Build the project:

    ```bash
    go build -tags fts5-o server main.go
    # or
    gmake build
    ```

4. Bundle release:

    ```bash
    gmake bundle
    ```

5. Run the server:

    ```bash
    ./server
    ```

    The server will start on `http://localhost:8080`.

### Configuration

Configuration is managed via `config/config.json` or environment variables in .env file.
Default database paths are `./data/shard_*.db`.

## Usage

1. Open `http://localhost:8080` in your browser.
2. Register a new account.
3. Create folders and add notes.
4. Use the "Upload" button to add binary files.
5. Search using the search bar (supports keywords and date ranges).

## Project Structure

- `cmd/`: Entry points.
- `internal/core/domain`: Domain models.
- `internal/core/ports`: Interfaces for ports.
- `internal/core/services`: Business logic.
- `internal/adapters/sqlite`: Database implementation.
- `internal/ports/http`: REST API handlers.
- `web/`: Static frontend assets.

## License

MIT
