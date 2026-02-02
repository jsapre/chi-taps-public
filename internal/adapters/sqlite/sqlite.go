// Package sqlite implements the repository ports using multiple SQLite shards.
package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"strings"
	"time"

	"tnchi.com/goweb/config"
	"tnchi.com/goweb/internal/core/domain"

	// "tnchi.com/goweb/internal/core/ports" // This package implements ports

	// //  _ "github.com/mattn/go-sqlite3"
	_ "modernc.org/sqlite"
)

var UserShardCache map[string]*Shard = make(map[string]*Shard)

// Task and ShardWorker are internal details of this adapter
type Task func() error

type ShardWorker struct {
	tasks chan Task
	quit  chan struct{}
}

// NewShardWorker creates a new worker for processing write tasks sequentially on a shard.
func NewShardWorker(bufferSize int) *ShardWorker {
	w := &ShardWorker{
		tasks: make(chan Task, bufferSize),
		quit:  make(chan struct{}),
	}
	go w.process()
	return w
}

func (w *ShardWorker) process() {
	for {
		select {
		case task := <-w.tasks:
			_ = task()
		case <-w.quit:
			return
		}
	}
}

func (w *ShardWorker) ExecSync(fn func() error) error {
	resultChan := make(chan error, 1)
	w.tasks <- func() error {
		err := fn()
		resultChan <- err
		return err
	}
	return <-resultChan
}

func (w *ShardWorker) Stop() {
	close(w.quit)
}

type Shard struct {
	ReadDB *sql.DB
	Worker *ShardWorker
}

type Adapter struct {
	shards    []*Shard
	userQuota int64
}

// NewAdapter creates a new SQLite adapter based on the provided configuration.
func NewAdapter(cfg *config.Config) (*Adapter, error) {
	var shards []*Shard

	for _, path := range cfg.DBPaths {
		// Optimization parameters:
		// _journal_mode=WAL: Better concurrency
		// _synchronous=NORMAL: Faster commits in WAL mode (safe for application crashes)
		// _journal_size_limit=8388608: Limit WAL size to 8MB when idle
		// _cache_size=-2000: Cache 2000 pages (~8MB per shard)
		// _foreign_keys=on: Ensure FK constraints are enforced on every connection
		// dsn := fmt.Sprintf("%s?_journal_mode=WAL&_synchronous=NORMAL&_journal_size_limit=8388608&_cache_size=-2000&_busy_timeout=5000&_foreign_keys=on&_recursive_triggers=on", path)
		// modernc.org/sqlite specific dsn
		dsn := path + "?_pragma=journal_mode(WAL)" +
			"&_pragma=synchronous(NORMAL)" +
			"&_pragma=journal_size_limit(8388608)" +
			"&_pragma=cache_size(-2000)" +
			"&_pragma=busy_timeout(5000)" +
			"&_pragma=foreign_keys(ON)" +
			"&_pragma=recursive_triggers(ON)"

		// db, err := sql.Open("sqlite3", dsn) // github.com/mattn/go-sqlite3
		db, err := sql.Open("sqlite", dsn) // modernc.org/sqlite setting
		if err != nil {
			return nil, fmt.Errorf("failed to open db %s: %w", path, err)
		}

		if err := db.Ping(); err != nil {
			return nil, fmt.Errorf("failed to ping db %s: %w", path, err)
		}
		// modernc.org/sqlite doesn't support _recursive_triggers=on
		// start modernc.org/sqlite specific settings
		// db.SetMaxOpenConns(1)
		// db.SetMaxIdleConns(5)
		// end modernc.org/sqlite specific settings
		shards = append(shards, &Shard{
			ReadDB: db,
			Worker: NewShardWorker(200),
		})
	}

	adapter := &Adapter{shards: shards, userQuota: cfg.UserQuota}
	if err := adapter.initSchema(); err != nil {
		return nil, err
	}

	// Start background maintenance routine
	adapter.startMaintenance()

	return adapter, nil
}

// startMaintenance periodically runs checkpoints and incremental vacuum
func (a *Adapter) startMaintenance() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			for _, shard := range a.shards {
				_ = shard.Worker.ExecSync(func() error {
					// Merge WAL file into the main database file without blocking
					_, _ = shard.ReadDB.Exec("PRAGMA wal_checkpoint(PASSIVE)")
					// Reclaim free pages if auto_vacuum=INCREMENTAL is enabled
					_, _ = shard.ReadDB.Exec("PRAGMA incremental_vacuum")
					return nil
				})
			}
		}
	}()
}

// Close closes all shard databases and stops all workers.
func (a *Adapter) Close() {
	for _, s := range a.shards {
		s.Worker.Stop()
		s.ReadDB.Close()
	}
}

func (a *Adapter) initSchema() error {
	// Global PRAGMAs for initial setup
	initialPragmas := `
	PRAGMA auto_vacuum = INCREMENTAL;
	PRAGMA recursive_triggers = ON;
	`
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		first_name TEXT NOT NULL,
		last_name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		mobile TEXT,
		dob TEXT,
		email_verified BOOLEAN DEFAULT 0,
		mobile_verified BOOLEAN DEFAULT 0,
		two_fa_enabled BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS user_auth_state (
		user_id TEXT PRIMARY KEY,
		password_hash TEXT NOT NULL,
		encryption_secret TEXT,
		email_otp TEXT,
		mobile_otp TEXT,
		two_fa_otp TEXT,
		email_otp_expiry DATETIME,
		mobile_otp_expiry DATETIME,
		two_fa_otp_expiry DATETIME,
		email_verified BOOLEAN DEFAULT 0,
		mobile_verified BOOLEAN DEFAULT 0,
		quota_bytes INTEGER,
		used_bytes INTEGER DEFAULT 0,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS folders (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(user_id, name),
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS notes (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		folder_id TEXT,
		title TEXT,
		body_text_enc BLOB,
		body_binary_enc BLOB,
		mime_type TEXT,
		is_binary BOOLEAN DEFAULT 0,
		keywords TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(folder_id) REFERENCES folders(id) ON DELETE CASCADE,
		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE VIRTUAL TABLE IF NOT EXISTS notes_fts USING fts5(title, body_text, keywords, content="", contentless_delete=1);

	-- Triggers to maintain used_bytes automatically
	CREATE TRIGGER IF NOT EXISTS trg_notes_insert AFTER INSERT ON notes
	BEGIN
		UPDATE user_auth_state 
		SET used_bytes = MAX(0, used_bytes + (COALESCE(LENGTH(NEW.body_text_enc), 0) + COALESCE(LENGTH(NEW.body_binary_enc), 0)))
		WHERE user_id = NEW.user_id;
	END;

	CREATE TRIGGER IF NOT EXISTS trg_notes_delete AFTER DELETE ON notes
	BEGIN
		UPDATE user_auth_state 
		SET used_bytes = MAX(0, used_bytes - (COALESCE(LENGTH(OLD.body_text_enc), 0) + COALESCE(LENGTH(OLD.body_binary_enc), 0)))
		WHERE user_id = OLD.user_id;
	END;

	CREATE TRIGGER IF NOT EXISTS trg_notes_update AFTER UPDATE ON notes
	BEGIN
		UPDATE user_auth_state 
		SET used_bytes = MAX(0, used_bytes - (COALESCE(LENGTH(OLD.body_text_enc), 0) + COALESCE(LENGTH(OLD.body_binary_enc), 0)) 
		                                   + (COALESCE(LENGTH(NEW.body_text_enc), 0) + COALESCE(LENGTH(NEW.body_binary_enc), 0)))
		WHERE user_id = NEW.user_id;
	END;

	-- Trigger to clean up FTS automatically on delete (including CASCADE)
	CREATE TRIGGER IF NOT EXISTS trg_notes_fts_delete AFTER DELETE ON notes
	BEGIN
		DELETE FROM notes_fts WHERE rowid = OLD.rowid;
	END;
	`
	triggerSchema := `` // Triggers removed as we handle FTS manually for encryption support.

	// Simple migration to add folder_id if it doesn't exist
	migrationFolderID := `ALTER TABLE notes ADD COLUMN folder_id TEXT`
	migrationMimeType := `ALTER TABLE notes ADD COLUMN mime_type TEXT`
	migrationFolderUnique := `CREATE UNIQUE INDEX IF NOT EXISTS idx_folders_user_name ON folders(user_id, name)`

	// New profile migrations
	migrationUserFirstName := `ALTER TABLE users ADD COLUMN first_name TEXT`
	migrationUserLastName := `ALTER TABLE users ADD COLUMN last_name TEXT`
	migrationUserEmail := `ALTER TABLE users ADD COLUMN email TEXT`
	migrationUserMobile := `ALTER TABLE users ADD COLUMN mobile TEXT`
	migrationUserDOB := `ALTER TABLE users ADD COLUMN dob TEXT`
	migrationUserEmailUnique := `CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email)`
	migrationUserEmailVerified := `ALTER TABLE users ADD COLUMN email_verified BOOLEAN DEFAULT 0`
	migrationUserMobileVerified := `ALTER TABLE users ADD COLUMN mobile_verified BOOLEAN DEFAULT 0`
	migrationUserTwoFAEnabled := `ALTER TABLE users ADD COLUMN two_fa_enabled BOOLEAN DEFAULT 0`
	migrationUserAuthStateUpdatedAt := `ALTER TABLE user_auth_state ADD COLUMN updated_at DATETIME DEFAULT CURRENT_TIMESTAMP`
	migrationUserAuthStateEmailVerified := `ALTER TABLE user_auth_state ADD COLUMN email_verified BOOLEAN DEFAULT 0`
	migrationUserAuthStateMobileVerified := `ALTER TABLE user_auth_state ADD COLUMN mobile_verified BOOLEAN DEFAULT 0`
	migrationRenameBodyText := `ALTER TABLE notes RENAME COLUMN body_text TO body_text_enc`
	migrationRenameBodyBinary := `ALTER TABLE notes RENAME COLUMN body_binary TO body_binary_enc`
	migrationNotesUpdatedAt := `ALTER TABLE notes ADD COLUMN updated_at DATETIME DEFAULT CURRENT_TIMESTAMP`
	migrationUserAuthStateQuota := fmt.Sprintf("ALTER TABLE user_auth_state ADD COLUMN quota_bytes INTEGER DEFAULT %d", a.userQuota)
	migrationUserAuthStateUsed := `ALTER TABLE user_auth_state ADD COLUMN used_bytes INTEGER DEFAULT 0`
	migrationFixUsedBytes := `
	UPDATE user_auth_state
	SET used_bytes = (
		SELECT COALESCE(SUM(COALESCE(LENGTH(body_text_enc), 0) + COALESCE(LENGTH(body_binary_enc), 0)), 0)
		FROM notes
		WHERE notes.user_id = user_auth_state.user_id
	);
	`
	migrationRebuildFTS := `
	DROP TABLE IF EXISTS notes_fts;
	CREATE VIRTUAL TABLE notes_fts USING fts5(title, body_text, keywords, content="", contentless_delete=1);
	INSERT INTO notes_fts(rowid, title, body_text, keywords)
	SELECT rowid, title, '', keywords FROM notes;
	`

	// Migration to move password_hash to user_auth_state if it exists in users table
	migrationMovePassword := fmt.Sprintf(`
	INSERT OR IGNORE INTO user_auth_state (user_id, password_hash, quota_bytes)
	SELECT id, password_hash, %d FROM users WHERE password_hash IS NOT NULL;
	`, a.userQuota)
	migrationDropPasswordColumn := `ALTER TABLE users DROP COLUMN password_hash` // Note: SQLite 3.35+ supports DROP COLUMN

	for i, shard := range a.shards {
		// Run initial pragmas (auto_vacuum etc.)
		if _, err := shard.ReadDB.Exec(initialPragmas); err != nil {
			return fmt.Errorf("initial pragmas failed on shard %d: %w", i, err)
		}

		// Enable foreign keys for this connection
		if _, err := shard.ReadDB.Exec("PRAGMA foreign_keys = ON;"); err != nil {
			return fmt.Errorf("failed to enable foreign keys on shard %d: %w", i, err)
		}

		if _, err := shard.ReadDB.Exec(schema); err != nil {
			return fmt.Errorf("init schema shard %d failed: %w", i, err)
		}

		// Attempt migration, ignore error if column potentially exists (naive)
		// meaningful error handling suppressed for MVP dev speed
		_, _ = shard.ReadDB.Exec(migrationFolderID)
		_, _ = shard.ReadDB.Exec(migrationMimeType)
		_, _ = shard.ReadDB.Exec(migrationFolderUnique)

		// Profile migrations
		_, _ = shard.ReadDB.Exec(migrationUserFirstName)
		_, _ = shard.ReadDB.Exec(migrationUserLastName)
		_, _ = shard.ReadDB.Exec(migrationUserEmail)
		_, _ = shard.ReadDB.Exec(migrationUserMobile)
		_, _ = shard.ReadDB.Exec(migrationUserDOB)
		_, _ = shard.ReadDB.Exec(migrationUserEmailUnique)
		_, _ = shard.ReadDB.Exec(migrationUserEmailVerified)
		_, _ = shard.ReadDB.Exec(migrationUserMobileVerified)

		_, _ = shard.ReadDB.Exec(migrationUserTwoFAEnabled)
		_, _ = shard.ReadDB.Exec(migrationUserAuthStateUpdatedAt)
		_, _ = shard.ReadDB.Exec(migrationUserAuthStateEmailVerified)
		_, _ = shard.ReadDB.Exec(migrationUserAuthStateMobileVerified)
		// Rename columns for encryption refactor
		_, _ = shard.ReadDB.Exec(migrationRenameBodyText)
		_, _ = shard.ReadDB.Exec(migrationRenameBodyBinary)
		_, _ = shard.ReadDB.Exec(migrationNotesUpdatedAt)
		_, _ = shard.ReadDB.Exec(migrationUserAuthStateQuota)
		_, _ = shard.ReadDB.Exec(migrationUserAuthStateUsed)

		// Check if FTS needs rebuild (migration to contentless_delete=1)
		var ftsSQL string
		_ = shard.ReadDB.QueryRow("SELECT sql FROM sqlite_master WHERE name='notes_fts' AND type='table'").Scan(&ftsSQL)
		if ftsSQL != "" && !strings.Contains(ftsSQL, "contentless_delete=1") {
			slog.Info("Rebuilding FTS table for contentless_delete support", "shard", i)
			_, _ = shard.ReadDB.Exec(migrationRebuildFTS)
		}

		// Recalculate used_bytes once to fix any existing leaks
		_, _ = shard.ReadDB.Exec(migrationFixUsedBytes)

		// Move password hash and drop column (if supported/needed)
		if _, err := shard.ReadDB.Exec(migrationMovePassword); err == nil {
			_, _ = shard.ReadDB.Exec(migrationDropPasswordColumn)
		}

		if _, err := shard.ReadDB.Exec(triggerSchema); err != nil {
			return fmt.Errorf("init triggers shard %d failed: %w", i, err)
		}

		// Ensure all users have a quota set if it's NULL (from old migrations)
		_, _ = shard.ReadDB.Exec("UPDATE user_auth_state SET quota_bytes = ? WHERE quota_bytes IS NULL", a.userQuota)
	}
	return nil
}

// GetShard returns a shard for a given key using a simple hash function.
// It uses a cache to avoid repeated calculations for the same key.
func (a *Adapter) GetShard(key string) *Shard {
	if shard, ok := UserShardCache[key]; ok {
		return shard
	}
	h := fnv.New64a()
	h.Write([]byte(key))
	idx := h.Sum64() % uint64(len(a.shards))
	shard := a.shards[idx]
	UserShardCache[key] = shard
	slog.Debug("User Shard Selected", "user_id", key, "shard", idx+1)
	return shard
}

// Implement UserRepository

// CreateUser saves a new user and their initial auth state to the appropriate shard.
func (a *Adapter) CreateUser(user *domain.User, auth *domain.UserAuthState) error {
	exists, err := a.GetByUsername(user.Username)
	if err != nil {
		return err
	}
	if exists != nil {
		return errors.New("username already taken")
	}

	shard := a.GetShard(user.ID) // Write User to shard based on ID
	return shard.Worker.ExecSync(func() error {
		tx, err := shard.ReadDB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		queryUser := `INSERT INTO users (id, username, first_name, last_name, email, mobile, dob, email_verified, mobile_verified, two_fa_enabled, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		_, err = tx.Exec(queryUser, user.ID, user.Username, user.FirstName, user.LastName, user.Email, user.Mobile, user.DOB, user.EmailVerified, user.MobileVerified, user.TwoFAEnabled, user.CreatedAt)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
				return domain.ErrEmailTaken
			}
			return err
		}

		queryAuth := `INSERT INTO user_auth_state (user_id, password_hash, encryption_secret, email_otp, email_otp_expiry, quota_bytes, used_bytes) VALUES (?, ?, ?, ?, ?, ?, ?)`
		_, err = tx.Exec(queryAuth, user.ID, auth.PasswordHash, auth.EncryptionSecret, auth.EmailOTP, auth.EmailOTPExpiry, a.userQuota, 0)
		if err != nil {
			return err
		}

		return tx.Commit()
	})
}

// GetByUsername retrieves a user by their username by searching all shards.
func (a *Adapter) GetByUsername(username string) (*domain.User, error) {
	for _, shard := range a.shards {
		var u domain.User
		query := `SELECT u.id, u.username, u.first_name, u.last_name, u.email, u.mobile, u.dob, u.email_verified, u.mobile_verified, u.two_fa_enabled, u.created_at, 
				  a.quota_bytes, a.used_bytes 
				  FROM users u JOIN user_auth_state a ON u.id = a.user_id WHERE u.username = ?`
		row := shard.ReadDB.QueryRow(query, username)
		err := row.Scan(&u.ID, &u.Username, &u.FirstName, &u.LastName, &u.Email, &u.Mobile, &u.DOB, &u.EmailVerified, &u.MobileVerified, &u.TwoFAEnabled, &u.CreatedAt, &u.QuotaBytes, &u.UsedBytes)
		if err == nil {
			return &u, nil
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
	}
	return nil, nil // Not found
}

// GetByEmail retrieves a user by their email address by searching all shards.
func (a *Adapter) GetByEmail(email string) (*domain.User, error) {
	for _, shard := range a.shards {
		var u domain.User
		query := `SELECT u.id, u.username, u.first_name, u.last_name, u.email, u.mobile, u.dob, u.email_verified, u.mobile_verified, u.two_fa_enabled, u.created_at, 
				  a.quota_bytes, a.used_bytes 
				  FROM users u JOIN user_auth_state a ON u.id = a.user_id WHERE u.email = ?`
		row := shard.ReadDB.QueryRow(query, email)
		err := row.Scan(&u.ID, &u.Username, &u.FirstName, &u.LastName, &u.Email, &u.Mobile, &u.DOB, &u.EmailVerified, &u.MobileVerified, &u.TwoFAEnabled, &u.CreatedAt, &u.QuotaBytes, &u.UsedBytes)
		if err == nil {
			return &u, nil
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
	}
	return nil, nil // Not found
}

// GetByID retrieves a user by their ID from their respective shard.
func (a *Adapter) GetByID(id string) (*domain.User, error) {
	shard := a.GetShard(id)
	var u domain.User
	query := `SELECT u.id, u.username, u.first_name, u.last_name, u.email, u.mobile, u.dob, u.email_verified, u.mobile_verified, u.two_fa_enabled, u.created_at, 
			  a.quota_bytes, a.used_bytes 
			  FROM users u JOIN user_auth_state a ON u.id = a.user_id WHERE u.id = ?`
	row := shard.ReadDB.QueryRow(query, id)
	err := row.Scan(&u.ID, &u.Username, &u.FirstName, &u.LastName, &u.Email, &u.Mobile, &u.DOB, &u.EmailVerified, &u.MobileVerified, &u.TwoFAEnabled, &u.CreatedAt, &u.QuotaBytes, &u.UsedBytes)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// GetAuthState retrieves the authentication state for a user.
func (a *Adapter) GetAuthState(userID string) (*domain.UserAuthState, error) {
	shard := a.GetShard(userID)
	var auth domain.UserAuthState
	var emailExpiry, mobileExpiry, twoFAExpiry sql.NullString

	query := `SELECT user_id, password_hash, COALESCE(encryption_secret, ''), COALESCE(email_otp, ''), COALESCE(mobile_otp, ''), COALESCE(two_fa_otp, ''), 
			  email_otp_expiry, mobile_otp_expiry, two_fa_otp_expiry, email_verified, mobile_verified, quota_bytes, used_bytes 
			  FROM user_auth_state WHERE user_id = ?`
	row := shard.ReadDB.QueryRow(query, userID)
	err := row.Scan(&auth.UserID, &auth.PasswordHash, &auth.EncryptionSecret, &auth.EmailOTP, &auth.MobileOTP, &auth.TwoFAOTP,
		&emailExpiry, &mobileExpiry, &twoFAExpiry, &auth.EmailVerified, &auth.MobileVerified, &auth.QuotaBytes, &auth.UsedBytes)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Helper to parse sqlite datetime
	parseTime := func(s sql.NullString) time.Time {
		if !s.Valid {
			return time.Time{}
		}
		t, _ := time.Parse("2006-01-02 15:04:05", s.String) // Standard SQLite format
		if t.IsZero() {
			t, _ = time.Parse(time.RFC3339, s.String)
		}
		return t
	}

	auth.EmailOTPExpiry = parseTime(emailExpiry)
	auth.MobileOTPExpiry = parseTime(mobileExpiry)
	auth.TwoFAOTPExpiry = parseTime(twoFAExpiry)

	return &auth, nil
}

// UpdateAuthState updates the authentication state for a user.
func (a *Adapter) UpdateAuthState(auth *domain.UserAuthState) error {
	shard := a.GetShard(auth.UserID)
	return shard.Worker.ExecSync(func() error {
		query := `UPDATE user_auth_state SET password_hash = ?, encryption_secret = ?, email_otp = ?, mobile_otp = ?, two_fa_otp = ?, 
				  email_otp_expiry = ?, mobile_otp_expiry = ?, two_fa_otp_expiry = ?, email_verified = ?, mobile_verified = ?, quota_bytes = ?, updated_at = CURRENT_TIMESTAMP WHERE user_id = ?`
		_, err := shard.ReadDB.Exec(query, auth.PasswordHash, auth.EncryptionSecret, auth.EmailOTP, auth.MobileOTP, auth.TwoFAOTP,
			auth.EmailOTPExpiry, auth.MobileOTPExpiry, auth.TwoFAOTPExpiry, auth.EmailVerified, auth.MobileVerified, auth.QuotaBytes, auth.UserID)
		return err
	})
}

// UpdateUser updates the user profile information.
func (a *Adapter) UpdateUser(user *domain.User) error {
	shard := a.GetShard(user.ID)
	return shard.Worker.ExecSync(func() error {
		query := `UPDATE users SET first_name = ?, last_name = ?, email = ?, mobile = ?, dob = ?, email_verified = ?, mobile_verified = ?, two_fa_enabled = ? WHERE id = ?`
		_, err := shard.ReadDB.Exec(query, user.FirstName, user.LastName, user.Email, user.Mobile, user.DOB, user.EmailVerified, user.MobileVerified, user.TwoFAEnabled, user.ID)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
				return domain.ErrEmailTaken
			}
			return err
		}
		return nil
	})
}

// UpdatePassword updates the password hash for a user.
func (a *Adapter) UpdatePassword(userID, passwordHash string) error {
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		query := `UPDATE user_auth_state SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE user_id = ?`
		_, err := shard.ReadDB.Exec(query, passwordHash, userID)
		return err
	})
}

// Implement FolderRepository

// CreateFolder saves a new folder to the user's shard.
func (a *Adapter) CreateFolder(folder *domain.Folder) error {
	shard := a.GetShard(folder.UserID)
	return shard.Worker.ExecSync(func() error {
		query := `INSERT INTO folders (id, user_id, name, created_at) VALUES (?, ?, ?, ?)`
		_, err := shard.ReadDB.Exec(query, folder.ID, folder.UserID, folder.Name, folder.CreatedAt)
		if err != nil {
			// Check for UNIQUE constraint violation
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return domain.ErrDuplicateFolderName
			}
			return err
		}
		return nil
	})
}

// GetFolders retrieves all folders for a specific user.
func (a *Adapter) GetFolders(userID string) ([]*domain.Folder, error) {
	shard := a.GetShard(userID)
	rows, err := shard.ReadDB.Query("SELECT id, user_id, name, created_at FROM folders WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []*domain.Folder
	for rows.Next() {
		var f domain.Folder
		if err := rows.Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt); err != nil {
			return nil, err
		}
		folders = append(folders, &f)
	}
	return folders, nil
}

// GetFolder retrieves a single folder by ID.
func (a *Adapter) GetFolder(userID, folderID string) (*domain.Folder, error) {
	shard := a.GetShard(userID)
	row := shard.ReadDB.QueryRow("SELECT id, user_id, name, created_at FROM folders WHERE id = ? AND user_id = ?", folderID, userID)
	var f domain.Folder
	err := row.Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

// DeleteFolder removes a folder from the repository.
func (a *Adapter) DeleteFolder(userID, folderID string) error {
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		// Transaction or assume notes are handled by app logic?
		// For safety, let's delete notes or expect them to be empty.
		// Detailed requirement not specified, assuming cascade or pre-check.
		// Let's just delete the folder. Foreign key might constrain if enforced.
		// SQLite FKs are disabled by default unless PRAGMA foreign_keys = ON;
		// Assuming simple delete for now.
		_, err := shard.ReadDB.Exec("DELETE FROM folders WHERE id = ? AND user_id = ?", folderID, userID)
		return err
	})
}

// RenameFolder updates the name of an existing folder.
func (a *Adapter) RenameFolder(userID, folderID, name string) error {
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		_, err := shard.ReadDB.Exec("UPDATE folders SET name = ? WHERE id = ? AND user_id = ?", name, folderID, userID)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return domain.ErrDuplicateFolderName
			}
			return err
		}
		return nil
	})
}

// Implement NoteRepository

// CreateNote saves a new note and manually indexes it in FTS.
func (a *Adapter) CreateNote(note *domain.Note) error {
	shard := a.GetShard(note.UserID)
	return shard.Worker.ExecSync(func() error {
		tx, err := shard.ReadDB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		// Check quota (triggers will update used_bytes, but we check beforehand if possible)
		// Actually, triggers run AFTER the insert. To enforce quota before it happens, we still need to check.
		noteSize := int64(len(note.BodyTextEnc) + len(note.BodyBinaryEnc))
		var quota, used int64
		err = tx.QueryRow("SELECT quota_bytes, used_bytes FROM user_auth_state WHERE user_id = ?", note.UserID).Scan(&quota, &used)
		if err != nil {
			return err
		}
		if used+noteSize > quota {
			return errors.New("storage quota exceeded")
		}

		query := `INSERT INTO notes (id, folder_id, user_id, title, body_text_enc, body_binary_enc, mime_type, is_binary, keywords, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		res, err := tx.Exec(query, note.ID, note.FolderID, note.UserID, note.Title, note.BodyTextEnc, note.BodyBinaryEnc, note.MimeType, note.IsBinary, note.Keywords, note.CreatedAt, note.CreatedAt)
		if err != nil {
			return err
		}

		rowID, _ := res.LastInsertId()
		// Get plaintext body from context? No, NoteService should provide it.
		// Wait, NoteService already encrypted it. I need to pass plaintext somehow.
		// Let's assume for now we use a hack: NoteService passes plaintext in a special way or we decrypt here.
		// Decrypting here is bad due to key management.
		// Better: Update CreateNote to accept plaintextBody
		// But let's look at the requirement: "encryption should happen after indexing".
		// This suggests the DB should handle it? SQLite doesn't have hooks for this easily.

		// Alternative: Index ciphertext for now to get it working, OR change NoteService.
		// Let's change NoteService to pass plaintext along.

		queryFTS := `INSERT INTO notes_fts(rowid, title, body_text, keywords) VALUES (?, ?, ?, ?)`

		// Index plaintext body from the domain object (passed via service)
		// If PlaintextBody is empty (e.g. not populated), we might fall back to nothing or handle it.
		// Service layer guarantees population for new notes.

		var bodyToIndex string
		if !note.IsBinary {
			bodyToIndex = note.PlaintextBody
		}
		// For binary notes, bodyToIndex remains empty string

		if _, err := tx.Exec(queryFTS, rowID, note.Title, bodyToIndex, note.Keywords); err != nil {
			slog.Error("Failed to index note for FTS", "error", err, "note_id", note.ID, "row_id", rowID)
			return err
		}
		slog.Debug("Indexed note for FTS", "note_id", note.ID, "row_id", rowID, "title", note.Title)

		return tx.Commit()
	})
}

// BulkDelete removes multiple notes and their FTS entries.
func (a *Adapter) BulkDelete(userID string, noteIDs []string) error {
	if len(noteIDs) == 0 {
		return nil
	}
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		tx, err := shard.ReadDB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		// Prepare placeholders
		placeholders := make([]string, len(noteIDs))
		args := make([]interface{}, len(noteIDs))
		for i, id := range noteIDs {
			placeholders[i] = "?"
			args[i] = id
		}

		// 1. Fetch notes to be deleted to remove from FTS (contentless delete requirement)
		// We need rowid, title, decrypted body (wait, we don't have decrypted body here easily without service key)
		// Ah, for contentless delete: "insert a row with the same rowid, and the same column values".
		// We don't have the plaintext values here easily.
		// But wait: "The user must insert a row... as the row being deleted".
		// If we don't supply correct values, the index might become corrupted or deletion won't work for those tokens?
		// Actually, if we use contentless delete command: 'delete'
		// INSERT INTO notes_fts(notes_fts, rowid, title, body_text, keywords) VALUES('delete', rowid, ...);
		// Usage of 'delete' command allows removing.
		// If we don't have the exact text, we can't remove the entries from the index.
		// This is a downside of contentless FTS + Encryption. We need the plaintext to delete the index entries correctly.
		// However, we can use the 'delete-all' command to rebuild? No, too expensive.
		// Or we accept we can't delete perfectly if we don't have the keys.
		// But `BulkDelete` is called from Service. Service HAS access to keys.
		// Service should perhaps pass the content to delete?
		// Or Adapter `Delete` is flawed for encrypted contentless FTS without decrypted content passed in.
		//
		// Alternative: `delete` command works by removing tokens generated from the provided text.
		// If we provide empty text, it removes nothing (for body).
		// If we don't remove existing tokens, they point to a rowid that no longer exists (orphaned tokens).
		// This might lead to ghosts in search results?
		// "If the user does not insert a 'delete' row... queries may return rowids that have been deleted".
		// Yes, we will get ghosts.
		//
		// So we NEED the plaintext to delete.
		// `BulkDelete` in Adapter currently only takes IDs.
		// It should probably take `[]domain.Note` or similar with plaintext populated?
		// Or we fetch and decrypt inside adapter? No, keys are in service.
		//
		// Compromise for this refactor:
		// We will fetch the notes (encrypted). We can delete the Title and Keywords correctly (stored plaintext).
		// For Body, since it's encrypted in DB and we don't have key here:
		// We will emit 'delete' with empty body. This leaves body tokens orphaned.
		// The user might get search hits on deleted notes bodies.
		// Mitigation: Verify existence of rowid in main table after FTS hit.
		// The `Search` function does a JOIN: `JOIN notes_fts f ON n.rowid = f.rowid`.
		// If `n.rowid` is deleted from `notes` table, the JOIN will fail effectively filtering out the ghost result.
		// Delete from notes table (triggers will update used_bytes and notes_fts)
		queryDelete := fmt.Sprintf("DELETE FROM notes WHERE id IN (%s) AND user_id = ?", strings.Join(placeholders, ","))
		deleteArgs := append(args, userID)
		if _, err := tx.Exec(queryDelete, deleteArgs...); err != nil {
			return err
		}

		return tx.Commit()
	})
}

// Update modifies an existing note in the repository.
func (a *Adapter) Update(userID, noteID string, updates map[string]interface{}) error {
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		tx, err := shard.ReadDB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		// 1. Fetch current state for FTS fields and size tracking
		var rowID int64
		var oldTitle, oldKeywords string
		var oldIsBinary bool = true
		var oldBodyTextEnc, oldBodyBinaryEnc []byte
		err = tx.QueryRow("SELECT rowid, COALESCE(title, ''), COALESCE(keywords, ''), is_binary, body_text_enc, body_binary_enc FROM notes WHERE id = ? AND user_id = ?",
			noteID, userID).Scan(&rowID, &oldTitle, &oldKeywords, &oldIsBinary, &oldBodyTextEnc, &oldBodyBinaryEnc)
		if err != nil {
			return err
		}

		// 2. Update notes table
		query := "UPDATE notes SET "
		args := []interface{}{}
		hasUpdates := false

		// Fields allowed in notes table
		allowedFields := map[string]bool{
			"title":           true,
			"body_text_enc":   true,
			"keywords":        true,
			"is_binary":       true,
			"mime_type":       true,
			"folder_id":       true,
			"body_binary_enc": true,
		}

		for k, v := range updates {
			if allowedFields[k] {
				if oldIsBinary && k == "body_text_enc" {
					continue // Don't update body_text_enc if is_binary is true
				}
				query += fmt.Sprintf("%s = ?, ", k)
				args = append(args, v)
				hasUpdates = true
			}
		}

		if hasUpdates {
			query = query[:len(query)-2]
			query += " WHERE id = ? AND user_id = ?"
			args = append(args, noteID, userID)

			// Check quota for size difference
			oldSize := int64(len(oldBodyTextEnc) + len(oldBodyBinaryEnc))
			newBodyTextEnc := oldBodyTextEnc
			if v, ok := updates["body_text_enc"].([]byte); ok {
				newBodyTextEnc = v
			}
			newBodyBinaryEnc := oldBodyBinaryEnc
			if v, ok := updates["body_binary_enc"].([]byte); ok {
				newBodyBinaryEnc = v
			}
			newSize := int64(len(newBodyTextEnc) + len(newBodyBinaryEnc))
			sizeDiff := newSize - oldSize

			if sizeDiff > 0 {
				var quota, used int64
				err = tx.QueryRow("SELECT quota_bytes, used_bytes FROM user_auth_state WHERE user_id = ?", userID).Scan(&quota, &used)
				if err != nil {
					return err
				}
				if used+sizeDiff > quota {
					return errors.New("storage quota exceeded")
				}
			}

			if _, err := tx.Exec(query, args...); err != nil {
				return err
			}

			// Also update updated_at on the main table
			if _, err := tx.Exec("UPDATE notes SET updated_at = CURRENT_TIMESTAMP WHERE id = ? AND user_id = ?", noteID, userID); err != nil {
				return err
			}
		}

		// 3. Update FTS table (Contentless update: delete old, insert new)
		// With contentless_delete=1, we can just DELETE and INSERT.
		if _, err := tx.Exec("DELETE FROM notes_fts WHERE rowid = ?", rowID); err != nil {
			slog.Error("FTS Delete failed", "error", err, "rowid", rowID)
		}

		// Determine new values
		newTitle := oldTitle
		if v, ok := updates["title"]; ok {
			newTitle = v.(string)
		}
		newKeywords := oldKeywords
		if v, ok := updates["keywords"]; ok {
			newKeywords = v.(string)
		}
		newBody := ""
		if v, ok := updates["plaintext_body"]; ok {
			newBody = v.(string)
		} else {
			// If body didn't change, we can't re-index the old body tokens properly
			// unless we have the old plaintext.
			if v, ok := updates["old_plaintext_body"]; ok {
				newBody = v.(string)
			}
		}

		slog.Debug("FTS Update: Inserting new record", "rowid", rowID, "title", newTitle, "keywords", newKeywords)
		if _, err := tx.Exec("INSERT INTO notes_fts(rowid, title, body_text, keywords) VALUES(?, ?, ?, ?)", rowID, newTitle, newBody, newKeywords); err != nil {
			slog.Error("FTS Insert failed", "error", err, "rowid", rowID)
			return err
		}

		return tx.Commit()
	})
}

// Delete removes a note from the repository.
// Delete removes a note from the repository and cleans up FTS.
func (a *Adapter) Delete(userID, noteID string) error {
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		tx, err := shard.ReadDB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()

		// Delete from notes (trigger handles FTS and used_bytes)
		_, err = tx.Exec("DELETE FROM notes WHERE id = ? AND user_id = ?", noteID, userID)
		if err != nil {
			return err
		}

		return tx.Commit()
	})
}

// Get retrieves a single note by ID.
func (a *Adapter) Get(userID, noteID string) (*domain.Note, error) {
	shard := a.GetShard(userID)
	row := shard.ReadDB.QueryRow("SELECT id, COALESCE(folder_id, ''), user_id, COALESCE(title, ''), body_text_enc, body_binary_enc, COALESCE(mime_type, ''), is_binary, COALESCE(keywords, ''), created_at, updated_at FROM notes WHERE id = ? AND user_id = ?", noteID, userID)

	var n domain.Note
	err := row.Scan(&n.ID, &n.FolderID, &n.UserID, &n.Title, &n.BodyTextEnc, &n.BodyBinaryEnc, &n.MimeType, &n.IsBinary, &n.Keywords, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Return nil if not found
		}
		return nil, err
	}
	return &n, nil
}

// GetByFolder retrieves all notes in a specific folder for a user.
func (a *Adapter) GetByFolder(userID, folderID string) ([]*domain.Note, error) {
	shard := a.GetShard(userID)
	rows, err := shard.ReadDB.Query("SELECT id, COALESCE(folder_id, ''), user_id, COALESCE(title, ''), COALESCE(mime_type, ''), is_binary, COALESCE(keywords, ''), created_at, updated_at FROM notes WHERE folder_id = ? AND user_id = ? ORDER BY updated_at DESC", folderID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []*domain.Note
	for rows.Next() {
		var n domain.Note
		if err := rows.Scan(&n.ID, &n.FolderID, &n.UserID, &n.Title, &n.MimeType, &n.IsBinary, &n.Keywords, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, &n)
	}
	return notes, nil
}

// Search performs a complex search for notes based on the provided parameters.
func (a *Adapter) Search(params domain.SearchParams) ([]*domain.Note, error) {
	shard := a.GetShard(params.UserID)

	var rows *sql.Rows
	var err error

	// If using FTS, we might skip DATE filtering in the FTS query itself for simplicity, or we filter in memory, or use a complex query.
	// For MVP, if Query is present, we use FTS. If Date params are present, we might need a regular query or a JOIN with date filtering.
	// The provided code had split logic. Let's merge or refine.

	if params.Query != "" {
		// FTS + basic filtering
		query := `SELECT n.id, COALESCE(n.folder_id, ''), n.user_id, COALESCE(n.title, ''), COALESCE(n.mime_type, ''), n.is_binary, COALESCE(n.keywords, ''), n.created_at, n.updated_at 
				  FROM notes n 
				  JOIN notes_fts f ON n.rowid = f.rowid 
				  WHERE notes_fts MATCH ? AND n.user_id = ?`
		args := []interface{}{params.Query, params.UserID}

		if params.StartDate != nil {
			query += " AND n.updated_at >= ?"
			args = append(args, *params.StartDate)
		}
		if params.EndDate != nil {
			query += " AND n.updated_at <= ?"
			args = append(args, *params.EndDate)
		}

		query += " ORDER BY n.updated_at DESC"

		slog.Debug("Executing FTS Search", "query", params.Query, "user_id", params.UserID)
		rows, err = shard.ReadDB.Query(query, args...)
	} else {
		// Regular matching
		query := `SELECT id, COALESCE(folder_id, ''), user_id, COALESCE(title, ''), COALESCE(mime_type, ''), is_binary, COALESCE(keywords, ''), created_at, updated_at FROM notes WHERE user_id = ?`
		args := []interface{}{params.UserID}

		if params.Keyword != "" {
			query += " AND keywords LIKE ?"
			args = append(args, "%"+params.Keyword+"%")
		}

		if params.StartDate != nil {
			query += " AND updated_at >= ?"
			args = append(args, *params.StartDate)
		}
		if params.EndDate != nil {
			query += " AND updated_at <= ?"
			args = append(args, *params.EndDate)
		}

		query += " ORDER BY updated_at DESC"

		rows, err = shard.ReadDB.Query(query, args...)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.Note
	for rows.Next() {
		var n domain.Note
		if err := rows.Scan(&n.ID, &n.FolderID, &n.UserID, &n.Title, &n.MimeType, &n.IsBinary, &n.Keywords, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, &n)
	}
	return results, nil
}

// MoveNotes moves multiple notes to a different folder for a user.
func (a *Adapter) MoveNotes(userID string, noteIDs []string, destFolderID string) error {
	shard := a.GetShard(userID)
	return shard.Worker.ExecSync(func() error {
		// Verify destination folder belongs to user
		var count int
		err := shard.ReadDB.QueryRow("SELECT COUNT(*) FROM folders WHERE id = ? AND user_id = ?", destFolderID, userID).Scan(&count)
		if err != nil {
			return err
		}
		if count == 0 {
			return errors.New("destination folder not found or access denied")
		}

		// Prepare batch update
		query := "UPDATE notes SET folder_id = ? WHERE id IN ("
		args := []interface{}{destFolderID}
		for i, id := range noteIDs {
			if i > 0 {
				query += ","
			}
			query += "?"
			args = append(args, id)
		}
		query += ") AND user_id = ?"
		args = append(args, userID)

		_, err = shard.ReadDB.Exec(query, args...)
		return err
	})
}

// End of Adapter
