package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"tnchi.com/goweb/internal/core/domain"
)

type TUIApp struct {
	App    *tview.Application
	Pages  *tview.Pages
	Client *APIClient
}

func NewTUIApp(client *APIClient) *TUIApp {
	return &TUIApp{
		App:    tview.NewApplication(),
		Pages:  tview.NewPages(),
		Client: client,
	}
}

func (t *TUIApp) Run() error {
	t.showLogin()
	return t.App.SetRoot(t.Pages, true).Run()
}

func (t *TUIApp) showLogin() {
	var username, password string
	form := tview.NewForm()
	form.AddInputField("Username", "", 20, nil, func(text string) { username = text })
	form.AddPasswordField("Password", "", 20, '*', func(text string) { password = text })
	form.AddButton("Login", func() {
		err := t.Client.Login(username, password)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.showFolders()
	})
	form.AddButton("Register", func() {
		t.showRegister()
	})
	form.AddButton("Quit", func() {
		t.App.Stop()
	})
	form.SetBorder(true).SetTitle(" Login ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("login", t.center(form, 40, 11), true, true)
}

func (t *TUIApp) showRegister() {
	var username, password string
	form := tview.NewForm()
	form.AddInputField("Username", "", 20, nil, func(text string) { username = text })
	form.AddPasswordField("Password", "", 20, '*', func(text string) { password = text })
	form.AddButton("Create Account", func() {
		err := t.Client.Register(username, password)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.showSuccess("Registration successful! You can now login.", func() {
			t.Pages.RemovePage("register")
		})
	})
	form.AddButton("Back", func() {
		t.Pages.RemovePage("register")
	})
	form.SetBorder(true).SetTitle(" Register ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("register", t.center(form, 40, 11), true, true)
}

func (t *TUIApp) showFolders() {
	list := tview.NewList().SetMainTextColor(tview.Styles.PrimaryTextColor)
	list.SetBorder(true).SetTitle(" Folders (Press 'n' New, 'r' Rename, 'd' Delete) ").SetTitleAlign(tview.AlignLeft)

	refresh := func() {
		list.Clear()
		folders, err := t.Client.GetFolders()
		if err != nil {
			t.showError("Failed to fetch folders: " + err.Error())
			return
		}
		for _, folder := range folders {
			f := folder
			list.AddItem(folder.Name, folder.ID, 0, func() {
				t.showNotes(f.ID, f.Name)
			})
		}
		list.AddItem("Quit", "Press to exit", 'q', func() {
			t.App.Stop()
		})
	}

	refresh()

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'n' {
			t.showNewFolder(refresh)
			return nil
		}
		if event.Rune() == 'r' {
			index := list.GetCurrentItem()
			mainText, folderID := list.GetItemText(index)
			if folderID == "Press to exit" {
				return event
			}
			t.showRenameFolder(folderID, mainText, refresh)
			return nil
		}
		if event.Rune() == 'd' {
			index := list.GetCurrentItem()
			mainText, folderID := list.GetItemText(index)
			if folderID == "Press to exit" {
				return event
			}
			t.showConfirm("Are you sure you want to delete folder '"+mainText+"'? All notes in it will be deleted!", func() {
				err := t.Client.DeleteFolder(folderID)
				if err != nil {
					t.showError(err.Error())
				} else {
					refresh()
				}
			})
			return nil
		}
		return event
	})

	t.Pages.AddPage("folders", list, true, true)
}

func (t *TUIApp) showNewFolder(onDone func()) {
	var name string
	form := tview.NewForm()
	form.AddInputField("Folder Name", "", 20, nil, func(text string) { name = text })
	form.AddButton("Create", func() {
		if name == "" {
			t.showError("Name cannot be empty")
			return
		}
		err := t.Client.CreateFolder(name)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.Pages.RemovePage("new_folder")
		onDone()
	})
	form.AddButton("Cancel", func() {
		t.Pages.RemovePage("new_folder")
	})
	form.SetBorder(true).SetTitle(" New Folder ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("new_folder", t.center(form, 40, 7), true, true)
}

func (t *TUIApp) showRenameFolder(id, oldName string, onDone func()) {
	var name = oldName
	form := tview.NewForm()
	form.AddInputField("New Name", oldName, 20, nil, func(text string) { name = text })
	form.AddButton("Rename", func() {
		if name == "" {
			t.showError("Name cannot be empty")
			return
		}
		err := t.Client.RenameFolder(id, name)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.Pages.RemovePage("rename_folder")
		onDone()
	})
	form.AddButton("Cancel", func() {
		t.Pages.RemovePage("rename_folder")
	})
	form.SetBorder(true).SetTitle(" Rename Folder ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("rename_folder", t.center(form, 40, 7), true, true)
}

func (t *TUIApp) showNotes(folderID string, folderName string) {
	list := tview.NewList()
	list.SetBorder(true).SetTitle(" Notes in " + folderName + " (Actions: 't' Text, 'u' Upload, 's' Search, 'd' Delete) ").SetTitleAlign(tview.AlignLeft)

	refresh := func(notes []domain.Note) {
		list.Clear()
		for _, note := range notes {
			n := note
			suffix := ""
			if n.IsBinary {
				suffix = " [Binary]"
			}
			list.AddItem(n.Title+suffix, n.ID, 0, func() {
				t.showNoteDetail(n.ID)
			})
		}
		list.AddItem("Back", "Return to folders", 'b', func() {
			t.Pages.RemovePage("notes")
		})
	}

	notes, err := t.Client.GetNotes(folderID)
	if err != nil {
		t.showError("Failed to fetch notes: " + err.Error())
		return
	}
	refresh(notes)

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Rune() {
		case 't':
			t.showNewTextNote(folderID, func() {
				notes, _ := t.Client.GetNotes(folderID)
				refresh(notes)
			})
			return nil
		case 'u':
			t.showUploadFile(folderID, func() {
				notes, _ := t.Client.GetNotes(folderID)
				refresh(notes)
			})
			return nil
		case 's':
			t.showSearch(func(results []domain.Note) {
				refresh(results)
				list.SetTitle(" Search Results (Press 'b' to go back, 'c' to clear) ")
			})
			return nil
		case 'c':
			notes, _ := t.Client.GetNotes(folderID)
			refresh(notes)
			list.SetTitle(" Notes in " + folderName + " (Actions: 't' Text, 'u' Upload, 's' Search, 'd' Delete) ")
			return nil
		case 'd':
			index := list.GetCurrentItem()
			mainText, noteID := list.GetItemText(index)
			if noteID == "Return to folders" {
				return event
			}
			t.showConfirm("Are you sure you want to delete note '"+mainText+"'?", func() {
				err := t.Client.DeleteNote(noteID)
				if err != nil {
					t.showError(err.Error())
				} else {
					notes, _ := t.Client.GetNotes(folderID)
					refresh(notes)
				}
			})
			return nil
		}
		return event
	})

	t.Pages.AddPage("notes", list, true, true)
}

func (t *TUIApp) showNewTextNote(folderID string, onDone func()) {
	var title, body, keywords string
	form := tview.NewForm()
	form.AddInputField("Title", "", 30, nil, func(text string) { title = text })
	form.AddInputField("Keywords", "", 30, nil, func(text string) { keywords = text })
	form.AddTextArea("Body", "", 40, 10, 0, func(text string) { body = text })
	form.AddButton("Create", func() {
		if title == "" {
			t.showError("Title cannot be empty")
			return
		}
		note := &domain.Note{
			FolderID: folderID,
			Title:    title,
			BodyText: body,
			Keywords: keywords,
			IsBinary: false,
		}
		err := t.Client.CreateNote(note)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.Pages.RemovePage("new_text_note")
		onDone()
	})
	form.AddButton("Cancel", func() {
		t.Pages.RemovePage("new_text_note")
	})
	form.SetBorder(true).SetTitle(" New Text Note ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("new_text_note", t.center(form, 50, 20), true, true)
}

func (t *TUIApp) showUploadFile(folderID string, onDone func()) {
	var title, path, keywords string
	form := tview.NewForm()
	form.AddInputField("Title", "", 30, nil, func(text string) { title = text })
	form.AddInputField("Keywords", "", 30, nil, func(text string) { keywords = text })
	form.AddInputField("File Path", "", 40, nil, func(text string) { path = text })
	form.AddButton("Upload", func() {
		if title == "" || path == "" {
			t.showError("Title and Path are required")
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.showError("Failed to read file: " + err.Error())
			return
		}
		note := &domain.Note{
			FolderID:   folderID,
			Title:      title,
			Keywords:   keywords,
			IsBinary:   true,
			BodyBinary: data,
			MimeType:   getMimeType(path),
		}
		err = t.Client.CreateNote(note)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.Pages.RemovePage("upload_file")
		onDone()
	})
	form.AddButton("Cancel", func() {
		t.Pages.RemovePage("upload_file")
	})
	form.SetBorder(true).SetTitle(" Upload Binary Note ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("upload_file", t.center(form, 50, 12), true, true)
}

func (t *TUIApp) showSearch(onResults func([]domain.Note)) {
	var q, keyword, startStr, endStr string
	form := tview.NewForm()
	form.AddInputField("Query (Full Text)", "", 30, nil, func(text string) { q = text })
	form.AddInputField("Keyword (Exact)", "", 30, nil, func(text string) { keyword = text })
	form.AddInputField("Start Date (RFC3339)", "", 30, nil, func(text string) { startStr = text })
	form.AddInputField("End Date (RFC3339)", "", 30, nil, func(text string) { endStr = text })
	form.AddButton("Search", func() {
		params := domain.SearchParams{
			Query:   q,
			Keyword: keyword,
		}
		if startStr != "" {
			if st, err := time.Parse(time.RFC3339, startStr); err == nil {
				params.StartDate = &st
			} else {
				t.showError("Invalid Start Date format. Use RFC3339 (e.g. 2023-01-01T00:00:00Z)")
				return
			}
		}
		if endStr != "" {
			if et, err := time.Parse(time.RFC3339, endStr); err == nil {
				params.EndDate = &et
			} else {
				t.showError("Invalid End Date format")
				return
			}
		}

		results, err := t.Client.SearchNotes(params)
		if err != nil {
			t.showError(err.Error())
			return
		}
		t.Pages.RemovePage("search_notes")
		onResults(results)
	})
	form.AddButton("Cancel", func() {
		t.Pages.RemovePage("search_notes")
	})
	form.SetBorder(true).SetTitle(" Search Notes ").SetTitleAlign(tview.AlignCenter)

	t.Pages.AddPage("search_notes", t.center(form, 50, 15), true, true)
}

func getMimeType(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".txt":
		return "text/plain"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

func (t *TUIApp) showNoteDetail(noteID string) {
	note, err := t.Client.GetNote(noteID)
	if err != nil {
		t.showError("Failed to fetch note: " + err.Error())
		return
	}

	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true).
		SetWordWrap(true)
	textView.SetBorder(true).SetTitle(" " + note.Title + " ").SetTitleAlign(tview.AlignLeft)

	content := fmt.Sprintf("[yellow]Title:[white] %s\n", note.Title)
	content += fmt.Sprintf("[yellow]ID:[white] %s\n\n", note.ID)
	content += note.BodyText

	textView.SetText(content)

	textView.SetDoneFunc(func(key tcell.Key) {
		t.Pages.RemovePage("note_detail")
	})

	// Wrap in a flex to add instructions at bottom
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(textView, 0, 1, true)

	if note.IsBinary {
		flex.AddItem(tview.NewButton("Download File (Press 'd')").SetSelectedFunc(func() {
			t.downloadNote(note)
		}), 1, 0, false)
	}

	instruction := "Press ESC or Enter to go back"
	if note.IsBinary {
		instruction += " | Press 'd' to Download"
	}
	flex.AddItem(tview.NewTextView().SetText(instruction), 1, 0, false)

	if note.IsBinary {
		flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Rune() == 'd' {
				t.downloadNote(note)
				return nil
			}
			return event
		})
	}

	t.Pages.AddPage("note_detail", flex, true, true)
}

func (t *TUIApp) downloadNote(note *domain.Note) {
	path := note.Title
	// Naive prompt for path? For TUI, let's just save to current dir or ask.
	// Let's use a simple input form.
	var savePath = path
	form := tview.NewForm()
	form.AddInputField("Save As", path, 40, nil, func(text string) { savePath = text })
	form.AddButton("Download", func() {
		err := os.WriteFile(savePath, note.BodyBinary, 0644)
		if err != nil {
			t.showError("Failed to save file: " + err.Error())
			return
		}
		t.Pages.RemovePage("download_prompt")
		t.showSuccess("File saved to "+savePath, nil)
	})
	form.AddButton("Cancel", func() {
		t.Pages.RemovePage("download_prompt")
	})
	form.SetBorder(true).SetTitle(" Download File ").SetTitleAlign(tview.AlignCenter)
	t.Pages.AddPage("download_prompt", t.center(form, 50, 7), true, true)
}

func (t *TUIApp) showError(msg string) {
	modal := tview.NewModal().
		SetText(msg).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			t.Pages.RemovePage("error")
		})
	t.Pages.AddPage("error", modal, true, true)
}

func (t *TUIApp) showSuccess(msg string, onDone func()) {
	modal := tview.NewModal().
		SetText(msg).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			t.Pages.RemovePage("success")
			if onDone != nil {
				onDone()
			}
		})
	t.Pages.AddPage("success", modal, true, true)
}

func (t *TUIApp) showConfirm(msg string, onConfirm func()) {
	modal := tview.NewModal().
		SetText(msg).
		AddButtons([]string{"Yes", "No"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			t.Pages.RemovePage("confirm")
			if buttonLabel == "Yes" {
				onConfirm()
			}
		})
	t.Pages.AddPage("confirm", modal, true, true)
}

func (t *TUIApp) center(p tview.Primitive, width, height int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
}
