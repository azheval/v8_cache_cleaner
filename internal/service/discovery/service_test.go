package discovery

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseInfobases(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "ibases.v8i")
	content := `
[Sales]
Connect=Srvr="srv01";Ref="sales"
ID=abc123
Folder=Main
Descr=Primary database

[Archive]
Connect=File="C:\Bases\Archive"
ID=def456
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	items, err := parseInfobases(path)
	if err != nil {
		t.Fatalf("parse infobases: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].Name != "Sales" || items[0].ID != "abc123" || items[0].Folder != "Main" {
		t.Fatalf("unexpected first item: %+v", items[0])
	}

	if items[1].Name != "Archive" || items[1].Connect == "" {
		t.Fatalf("unexpected second item: %+v", items[1])
	}
}

func TestIsDirectChildOfKnownRoot(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "1C", "1Cv8")
	target := filepath.Join(root, "abc123")
	nested := filepath.Join(target, "subdir")

	if !IsDirectChildOfKnownRoot(target, []string{root}) {
		t.Fatal("expected direct child to be accepted")
	}

	if IsDirectChildOfKnownRoot(nested, []string{root}) {
		t.Fatal("expected nested path to be rejected")
	}
}

func TestUniquePaths(t *testing.T) {
	t.Parallel()

	input := []string{`C:\Temp\Test`, `C:\Temp\Test`}
	if runtime.GOOS == "windows" {
		input = []string{`C:\Temp\Test`, `c:\temp\test`}
	}

	unique := uniquePaths(input)
	if len(unique) != 1 {
		t.Fatalf("expected 1 unique path, got %d", len(unique))
	}
}

func TestHumanSize(t *testing.T) {
	t.Parallel()

	tests := map[int64]string{
		0:           "0 B",
		512:         "512 B",
		1024:        "1.0 KB",
		1536:        "1.5 KB",
		1024 * 1024: "1.0 MB",
	}

	for input, expected := range tests {
		if got := HumanSize(input); got != expected {
			t.Fatalf("HumanSize(%d) = %q, want %q", input, got, expected)
		}
	}
}
