export interface Folder {
    id: string;
    name: string;
    user_id: string;
    created_at?: string;
}

export interface Note {
    id: string;
    title: string;
    body_text_enc?: string; // Backend sends this currently for encrypted notes? No, backend sends body_text mapped.
    // Wait, let's check what the Go backend sends.
    // The backend `Note` struct JSON tags: `title`, `body_text`, `folder_id`, `updated_at`, `created_at`.
    // The 'enc' fields are DB only. JSON is 'body_text'.
    body_text?: string;
    folder_id: string;
    user_id: string;
    is_binary: boolean;
    mime_type?: string;
    keywords?: string;
    created_at?: string;
    updated_at?: string;
}
