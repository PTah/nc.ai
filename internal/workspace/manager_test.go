// Edited by nc.ai 1.1.11 on macbook 2026-11-08 21:42:35
package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestManager(t *testing.T) (*Manager, string) {
	t.Helper()
	root := t.TempDir()
	m := NewManager()
	if _, err := m.Open(root); err != nil {
		t.Fatalf("open: %v", err)
	}
	return m, root
}

// TestScopedKeepsRunRoot is the "two projects at once" guard: a run that
// started in project A must keep writing to A after the user opens B.
func TestScopedKeepsRunRoot(t *testing.T) {
	m, rootA := newTestManager(t)
	rootB := t.TempDir()

	run := m.Scoped(rootA)
	// The user switches to another project while the agent is still working.
	if err := m.SetActive(rootB); err != nil {
		t.Fatalf("set active: %v", err)
	}
	if got, err := run.ActiveRoot(); err != nil || got != rootA {
		t.Fatalf("scoped root = %q, %v; want %q", got, err, rootA)
	}
	if err := run.WriteFile("pinned.txt", "run A"); err != nil {
		t.Fatalf("scoped write: %v", err)
	}
	if _, err := os.Stat(filepath.Join(rootA, "pinned.txt")); err != nil {
		t.Fatalf("file not written into project A: %v", err)
	}
	if _, err := os.Stat(filepath.Join(rootB, "pinned.txt")); err == nil {
		t.Fatal("scoped write leaked into project B")
	}
	// Without a pin, operations follow the active project again.
	if got, err := m.ActiveRoot(); err != nil || got != rootB {
		t.Fatalf("active root = %q, %v; want %q", got, err, rootB)
	}
	// The scoped view owns its own lock and project list: switching must not
	// change it, and it must survive concurrent use.
	done := make(chan error, 4)
	for i := 0; i < 4; i++ {
		go func() {
			done <- run.WriteFile("pinned.txt", "again")
		}()
	}
	for i := 0; i < 4; i++ {
		if err := <-done; err != nil {
			t.Fatalf("concurrent scoped write: %v", err)
		}
	}
}

func TestScopedEmptyRootFallsBackToActive(t *testing.T) {
	m, root := newTestManager(t)
	view := m.Scoped("  ")
	if got, err := view.ActiveRoot(); err != nil || got != root {
		t.Fatalf("Scoped('') root = %q, %v; want %q", got, err, root)
	}
}

// Рабочая область из нескольких папок: вторая и третья папки становятся корнями,
// агент видит их как одну область, а «якорь» (папка проекта) убрать нельзя.
func TestAddAndRemoveRoots(t *testing.T) {
	m, anchor := newTestManager(t)
	second := t.TempDir()
	third := t.TempDir()

	if _, err := m.AddRoot(anchor, second); err != nil {
		t.Fatalf("add second root: %v", err)
	}
	p, err := m.AddRoot(anchor, third)
	if err != nil {
		t.Fatalf("add third root: %v", err)
	}
	if len(p.Roots) != 3 {
		t.Fatalf("roots = %v, ожидали 3 (якорь + две папки)", p.Roots)
	}
	// Повторное добавление той же папки не плодит корни.
	if p, err = m.AddRoot(anchor, third); err != nil {
		t.Fatalf("re-add third root: %v", err)
	}
	if len(p.Roots) != 3 {
		t.Fatalf("после повторного добавления roots = %v, ожидали 3", p.Roots)
	}

	// Активная область знает все корни: поиск и чтение идут по ним всем.
	roots := m.RootsOf(anchor)
	if len(roots) != 3 {
		t.Fatalf("RootsOf = %v, ожидали 3", roots)
	}
	if _, err := m.ListDir("."); err != nil {
		t.Fatalf("list dir на мульти-корне: %v", err)
	}

	// Якорь убрать нельзя — в нём живут чаты и идентичность проекта.
	if _, err := m.RemoveRoot(anchor, anchor); err == nil {
		t.Fatal("удаление якоря должно быть запрещено")
	}
	p, err = m.RemoveRoot(anchor, second)
	if err != nil {
		t.Fatalf("remove second root: %v", err)
	}
	if len(p.Roots) != 2 {
		t.Fatalf("после удаления roots = %v, ожидали 2", p.Roots)
	}
}

func TestResolveWithinRoot(t *testing.T) {
	m, root := newTestManager(t)

	if got, err := m.Resolve("."); err != nil || got != root {
		t.Fatalf("Resolve('.') = %q, %v; want %q", got, err, root)
	}
	want := filepath.Join(root, "src")
	if got, err := m.Resolve("src"); err != nil || got != want {
		t.Fatalf("Resolve('src') = %q, %v; want %q", got, err, want)
	}
	want = filepath.Join(root, "b")
	if got, err := m.Resolve("a/../b"); err != nil || got != want {
		t.Fatalf("Resolve('a/../b') = %q, %v; want %q", got, err, want)
	}
}

func TestResolveBlocksEscape(t *testing.T) {
	m, _ := newTestManager(t)

	cases := []string{
		"../escape",
		"../../escape",
		"..\\escape",
		"..\\..\\escape",
		"a/../../escape",
		"a\\..\\..\\escape",
	}
	for _, rel := range cases {
		if got, err := m.Resolve(rel); err == nil {
			t.Fatalf("Resolve(%q) = %q, want escape error", rel, got)
		}
	}
}

func TestResolveAllowsAbsolute(t *testing.T) {
	m, _ := newTestManager(t)
	dir := t.TempDir()
	got, err := m.Resolve(dir)
	if err != nil {
		t.Fatalf("Resolve(abs): %v", err)
	}
	if filepath.Clean(got) != filepath.Clean(dir) {
		t.Fatalf("Resolve(abs) = %q, want %q", got, dir)
	}
}

func TestListDirAbsolute(t *testing.T) {
	m, _ := newTestManager(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := m.ListDir(dir)
	if err != nil {
		t.Fatalf("ListDir(abs): %v", err)
	}
	found := false
	for _, e := range entries {
		if e.Name == "a.txt" {
			found = true
			if !strings.Contains(filepath.ToSlash(e.Path), "a.txt") {
				t.Fatalf("child Path should be absolute-ish: %q", e.Path)
			}
		}
	}
	if !found {
		t.Fatalf("missing a.txt in %+v", entries)
	}
}

func TestWriteReadRoundTrip(t *testing.T) {
	m, root := newTestManager(t)

	if err := m.WriteFile("dir/file.txt", "hello world"); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	got, err := m.ReadFile("dir/file.txt")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if got != "     1|hello world" {
		t.Fatalf("ReadFile = %q, want numbered line", got)
	}
	// The file must actually land inside the workspace root.
	if _, err := os.Stat(filepath.Join(root, "dir", "file.txt")); err != nil {
		t.Fatalf("stat written file: %v", err)
	}
}

func TestReadFileNotFoundHint(t *testing.T) {
	m, _ := newTestManager(t)

	if err := m.WriteFile("config.json", "{}"); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	_, err := m.ReadFile("config.yml")
	if err == nil {
		t.Fatal("ReadFile(missing) = nil error")
	}
	if !strings.Contains(err.Error(), "file not found") {
		t.Fatalf("error = %q, want 'file not found' hint", err.Error())
	}
	if !strings.Contains(err.Error(), "config.json") {
		t.Fatalf("error = %q, want sibling suggestion", err.Error())
	}
}

func TestIgnoredName(t *testing.T) {
	for _, name := range []string{".git", "node_modules", "frontend/dist", "dist", ".wails", "build/bin"} {
		if !ignoredName(name) {
			t.Fatalf("ignoredName(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"src", "main.go", "docs"} {
		if ignoredName(name) {
			t.Fatalf("ignoredName(%q) = true, want false", name)
		}
	}
}

func TestSearchFilesRespectsLimit(t *testing.T) {
	m, _ := newTestManager(t)

	for _, f := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
		if err := m.WriteFile(f, "needle "+f); err != nil {
			t.Fatalf("WriteFile(%s): %v", f, err)
		}
	}
	hits, err := m.SearchFiles("needle", 2)
	if err != nil {
		t.Fatalf("SearchFiles: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("SearchFiles returned %d hits, want 2: %v", len(hits), hits)
	}
}

// NewFolder is "Create project": it must create the folder, make it active and
// never climb out of the parent the user picked.
func TestNewFolderCreatesAndOpens(t *testing.T) {
	m := NewManager()
	parent := t.TempDir()

	p, err := m.NewFolder(parent, "my-project")
	if err != nil {
		t.Fatalf("NewFolder: %v", err)
	}
	want := filepath.Join(parent, "my-project")
	if p.Path != want || p.Name != "my-project" {
		t.Fatalf("project = %q (%q), want %q", p.Path, p.Name, want)
	}
	if st, err := os.Stat(want); err != nil || !st.IsDir() {
		t.Fatalf("folder not created: %v", err)
	}
	if root, err := m.ActiveRoot(); err != nil || root != want {
		t.Fatalf("active root = %q, %v; want %q", root, err, want)
	}
	if err := m.WriteFile("main.go", "package main"); err != nil {
		t.Fatalf("write into new project: %v", err)
	}
	if _, err := os.Stat(filepath.Join(want, "main.go")); err != nil {
		t.Fatalf("file landed outside the new project: %v", err)
	}

	// Creating it twice must not silently reopen an existing folder.
	if _, err := m.NewFolder(parent, "my-project"); err == nil {
		t.Fatal("NewFolder over an existing folder = nil error")
	}
	// The parent must be an existing directory.
	if _, err := m.NewFolder(filepath.Join(parent, "missing"), "x"); err == nil {
		t.Fatal("NewFolder with a missing parent = nil error")
	}
	if _, err := m.NewFolder(parent, ""); err == nil {
		t.Fatal("NewFolder with an empty name = nil error")
	}
}

func TestValidateFolderName(t *testing.T) {
	for _, name := range []string{"my-project", "My Project", "app_v2", "con-art"} {
		if err := ValidateFolderName(name); err != nil {
			t.Fatalf("ValidateFolderName(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", `a\b`, "..\\evil", "bad:name", "trail.", "trail ", "CON", "nul.txt", "lpt9", "bell\x07"} {
		if err := ValidateFolderName(name); err == nil {
			t.Fatalf("ValidateFolderName(%q) = nil, want error", name)
		}
	}
}
