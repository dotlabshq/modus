package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The tests run install.sh and install.ps1 as a user does, piped into the
// shell, against a local server that holds a real build for this system.

type installer struct {
	name   string
	script string
	cmd    []string
}

func installers(t *testing.T) []installer {
	var out []installer
	if _, err := exec.LookPath("sh"); err == nil {
		out = append(out, installer{"sh", "install.sh", []string{"sh"}})
	}
	if runtime.GOOS == "windows" {
		// Windows PowerShell 5.1 and PowerShell 7 differ in how they download.
		for _, name := range []string{"powershell", "pwsh"} {
			if _, err := exec.LookPath(name); err == nil {
				out = append(out, installer{name, "install.ps1", []string{name, "-NoProfile", "-NonInteractive", "-Command",
					"$ErrorActionPreference = 'Stop'; Invoke-RestMethod $env:MODUS_BASE_URL/install.ps1 | Invoke-Expression"}})
			}
		}
	}
	if len(out) == 0 {
		t.Skip("no shell to run the installers with")
	}
	return out
}

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// release returns a directory laid out like a release for this system.
func release(t *testing.T) (dir, asset string) {
	t.Helper()
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skip("no release for " + runtime.GOARCH)
	}
	dir = t.TempDir()
	asset = exe("modus_" + runtime.GOOS + "_" + runtime.GOARCH)
	if out, err := exec.Command("go", "build", "-o", filepath.Join(dir, asset), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, asset))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	put(t, filepath.Join(dir, "SHA256SUMS"), strings.Repeat("0", 64)+"  modus_other_system\n"+hex.EncodeToString(sum[:])+"  "+asset+"\n")
	ps, err := os.ReadFile("../../install.ps1")
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "install.ps1"), string(ps))
	return dir, asset
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (in installer) run(t *testing.T, env ...string) (string, error) {
	t.Helper()
	script, err := os.Open("../../" + in.script)
	if err != nil {
		t.Fatal(err)
	}
	defer script.Close()
	cmd := exec.Command(in.cmd[0], in.cmd[1:]...)
	if in.name == "sh" {
		cmd.Stdin = script
	}
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func entries(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range list {
		names = append(names, e.Name())
	}
	return names
}

func TestInstall(t *testing.T) {
	ins := installers(t)
	rel, _ := release(t)
	srv := httptest.NewServer(http.FileServer(http.Dir(rel)))
	defer srv.Close()
	for _, in := range ins {
		t.Run(in.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "with space", "bin")
			// The second run replaces the first.
			for i := 0; i < 2; i++ {
				out, err := in.run(t, "MODUS_BASE_URL="+srv.URL, "MODUS_INSTALL_DIR="+dir)
				if err != nil {
					t.Fatalf("install: %v\n%s", err, out)
				}
				if !strings.Contains(out, "Installed modus ") || !strings.Contains(out, "not on your PATH") {
					t.Errorf("output: %s", out)
				}
			}
			if got := entries(t, dir); len(got) != 1 || got[0] != exe("modus") {
				t.Errorf("installed files: %v", got)
			}
			out, err := exec.Command(filepath.Join(dir, exe("modus")), "version").CombinedOutput()
			if err != nil || !strings.HasPrefix(string(out), "modus ") {
				t.Errorf("version: %v %s", err, out)
			}
		})
	}
}

// A download that cannot be checked must leave an installed modus untouched.
func TestInstallRefusesBadDownload(t *testing.T) {
	ins := installers(t)
	for _, tc := range []struct {
		name   string
		damage func(t *testing.T, rel, asset string)
		want   string
	}{
		{"wrong checksum", func(t *testing.T, rel, asset string) {
			put(t, filepath.Join(rel, "SHA256SUMS"), strings.Repeat("0", 64)+"  "+asset+"\n")
		}, "does not match"},
		{"not listed", func(t *testing.T, rel, asset string) {
			put(t, filepath.Join(rel, "SHA256SUMS"), strings.Repeat("0", 64)+"  "+asset+".sig\n")
		}, "not listed"},
		{"no checksums", func(t *testing.T, rel, asset string) {
			os.Remove(filepath.Join(rel, "SHA256SUMS"))
		}, ""},
		{"no binary", func(t *testing.T, rel, asset string) {
			os.Remove(filepath.Join(rel, asset))
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rel, asset := release(t)
			tc.damage(t, rel, asset)
			srv := httptest.NewServer(http.FileServer(http.Dir(rel)))
			defer srv.Close()
			for _, in := range ins {
				dir := t.TempDir()
				old := filepath.Join(dir, exe("modus"))
				put(t, old, "old")
				out, err := in.run(t, "MODUS_BASE_URL="+srv.URL, "MODUS_INSTALL_DIR="+dir)
				if err == nil {
					t.Errorf("%s: exit 0\n%s", in.name, out)
				}
				if !strings.Contains(out, tc.want) {
					t.Errorf("%s: want %q in: %s", in.name, tc.want, out)
				}
				if data, _ := os.ReadFile(old); string(data) != "old" || len(entries(t, dir)) != 1 {
					t.Errorf("%s: target directory changed: %v", in.name, entries(t, dir))
				}
			}
		})
	}
}

// install.sh picks the file from uname, and from sysctl under Rosetta.
func TestInstallPicksAsset(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs stand-in commands on PATH")
	}
	for _, tc := range []struct{ system, machine, translated, want string }{
		{"Darwin", "arm64", "0", "modus_darwin_arm64"},
		{"Darwin", "x86_64", "1", "modus_darwin_arm64"},
		{"Darwin", "x86_64", "", "modus_darwin_amd64"},
		{"Linux", "x86_64", "", "modus_linux_amd64"},
		{"Linux", "aarch64", "", "modus_linux_arm64"},
		{"MINGW64_NT-10.0", "x86_64", "", "modus_windows_amd64.exe"},
		{"FreeBSD", "amd64", "", ""},
		{"Linux", "riscv64", "", ""},
	} {
		t.Run(tc.system+" "+tc.machine+" "+tc.translated, func(t *testing.T) {
			bin := t.TempDir()
			tool := func(name, body string) {
				put(t, filepath.Join(bin, name), "#!/bin/sh\n"+body+"\n")
				if err := os.Chmod(filepath.Join(bin, name), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			tool("uname", `if [ "$1" = -s ]; then echo "`+tc.system+`"; else echo "`+tc.machine+`"; fi`)
			tool("sysctl", `[ -n "`+tc.translated+`" ] && echo "`+tc.translated+`"`)
			srv := httptest.NewServer(http.NotFoundHandler())
			defer srv.Close()
			in := installer{"sh", "install.sh", []string{"sh"}}
			out, err := in.run(t, "PATH="+bin+":"+os.Getenv("PATH"), "MODUS_BASE_URL="+srv.URL, "MODUS_INSTALL_DIR="+t.TempDir())
			if err == nil {
				t.Errorf("exit 0: %s", out)
			}
			if tc.want == "" {
				if !strings.Contains(out, "no release for") {
					t.Errorf("output: %s", out)
				}
			} else if !strings.Contains(out, "Downloading "+tc.want+"\n") {
				t.Errorf("want %s in: %s", tc.want, out)
			}
		})
	}
}
