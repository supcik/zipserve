// SPDX-FileCopyrightText: 2026 Enryu-A
//
// SPDX-License-Identifier: MIT

package cmd

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestArchivePath(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args     []string
		embedded bool
		want     string
	}{
		{[]string{"site.zip"}, false, "site.zip"},
		{nil, true, exe},
		{nil, false, ""},
		{[]string{"one.zip", "two.zip"}, false, ""},
		{[]string{"site.zip"}, true, ""},
	} {
		got, err := archivePath(tt.args, tt.embedded)
		if got != tt.want || (err != nil) != (tt.want == "") {
			t.Errorf("archivePath(%v, %v) = %q, %v, want %q", tt.args, tt.embedded, got, err, tt.want)
		}
	}
}

func siteArchive(t *testing.T) []byte {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, value := range map[string]string{"docs/.prefix": "course", "docs/index.html": "hello"} {
		f, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(value)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestPrefixedArchive(t *testing.T) {
	archive := siteArchive(t)
	for _, prefix := range [][]byte{nil, bytes.Repeat([]byte("test"), 32000)} {
		name := filepath.Join(t.TempDir(), "fixture.bin")
		if err := os.WriteFile(name, append(prefix, archive...), 0o600); err != nil {
			t.Fatal(err)
		}
		z, err := zip.OpenReader(name)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := z.Close(); err != nil {
				t.Error(err)
			}
		})
		dir := findRootDirectory(z)
		if dir != "docs" || readPrefixFromFile(z, dir) != "course" {
			t.Fatalf("directory=%q prefix=%q", dir, readPrefixFromFile(z, dir))
		}
		if content, err := fs.ReadFile(z, "docs/index.html"); err != nil || string(content) != "hello" {
			t.Fatal("missing index")
		}
	}
}
