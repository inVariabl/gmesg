package tui

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/inVariabl/gmesg/internal/ipc"
)

func TestComposeQuitOnEnter(t *testing.T) {
	for _, text := range []string{"q", "/q", " q ", "\n/q\n"} {
		t.Run(text, func(t *testing.T) {
			socketPath := filepath.Join(t.TempDir(), "daemon.sock")
			listener, err := net.Listen("unix", socketPath)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { listener.Close() })
			client, err := ipc.Dial(socketPath)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(client.Close)
			connection, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { connection.Close() })

			m := New(client, "", nil)
			m.focus = focusThread
			m.threadMode = modeInsert
			m.compose.SetValue(text)
			m.pendingAttachments = []string{"attachment.txt"}
			updated, command := m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
			if command == nil {
				t.Fatal("Enter did not return a quit command")
			}
			if message := command(); message != tea.Quit() {
				t.Fatalf("command returned %T, want tea.QuitMsg", message)
			}
			model := updated.(Model)
			if model.compose.Value() != text || len(model.pendingAttachments) != 1 || model.status == "Sending..." {
				t.Fatal("quit changed the draft or started sending")
			}
			if err := connection.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(connection)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) != 0 {
				t.Fatalf("quit sent data to the daemon: %s", data)
			}
		})
	}
}

func TestComposeQuitTextDoesNotQuitWhileTyping(t *testing.T) {
	for _, text := range []string{"q", "/q"} {
		m := New(nil, "", nil)
		m.focus = focusThread
		m.threadMode = modeInsert
		m.compose.Focus()
		updated, _ := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
		if got := updated.(Model).compose.Value(); got != text {
			t.Fatalf("draft = %q, want %q", got, text)
		}
	}
}

func TestComposeOtherTextDoesNotQuit(t *testing.T) {
	for _, text := range []string{"question", "/query", "send q", "q\nmessage", "Q", "/Q"} {
		m := New(nil, "", nil)
		m.compose.SetValue(text)
		// No active conversation: ordinary sends return no command.
		_, command := m.handleThreadInsertKey(tea.KeyMsg{Type: tea.KeyEnter})
		if command != nil {
			t.Fatalf("Enter on %q returned a command without an active conversation", text)
		}
	}
}

// Regression test: tab-completing a path in the attach prompt must leave the
// cursor at the end of the completed value. bubbles/textinput's SetValue
// only moves the cursor when the field was previously empty or the old
// position is out of bounds, so completing "~/Dow" -> "~/Downloads" left the
// cursor sitting right after "Dow" instead of at the end.
func TestHandleAttachKeyTabCompletionMovesCursorToEnd(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "Downloads"), 0o755); err != nil {
		t.Fatal(err)
	}

	m := New(nil, "", nil)
	m.attaching = true
	m.attachInput.Focus()
	partial := filepath.Join(dir, "Dow")
	m.attachInput.SetValue(partial)
	m.attachInput.SetCursor(len(partial))

	updated, _ := m.handleAttachKey(tea.KeyMsg{Type: tea.KeyTab})
	model := updated.(Model)

	want := filepath.Join(dir, "Downloads") + "/"
	if got := model.attachInput.Value(); got != want {
		t.Fatalf("attachInput value = %q, want %q", got, want)
	}
	if got := model.attachInput.Position(); got != len(want) {
		t.Fatalf("attachInput cursor position = %d, want %d (end of value)", got, len(want))
	}
}
