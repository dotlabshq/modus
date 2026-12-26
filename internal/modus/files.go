package modus

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// FindRoot returns the nearest ancestor of dir (dir included) that contains
// a .git entry, or "" when there is none.
func FindRoot(dir string) string {
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ListFiles returns the files that watch patterns are matched against:
// root-relative, slash separated, sorted. SPEC.md section 7.2.
//
// In a git work tree the set is the tracked files plus the untracked files
// that are not ignored, so build output does not disturb pins. Elsewhere it
// is every regular file under root. Only regular files that exist in the
// working directory are listed; symbolic links are left out.
func ListFiles(root string) (files []string, mode string, err error) {
	if _, statErr := os.Lstat(filepath.Join(root, ".git")); statErr == nil {
		if out, gitErr := gitListFiles(root); gitErr == nil {
			return keepRegular(root, out), "git", nil
		}
	}
	var out []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(out)
	return out, "walk", err
}

// gitListFiles asks git for the file set. The repository's own configuration
// is untrusted input: core.fsmonitor names a program that git would start, so
// it is switched off for this call, and GIT_OPTIONAL_LOCKS=0 keeps git from
// rewriting the index. SPEC.md sections 7.2 and 10.
func gitListFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "-c", "core.fsmonitor=false", "-C", root,
		"ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	var out []string
	for _, f := range strings.Split(stdout.String(), "\x00") {
		if f != "" {
			out = append(out, f)
		}
	}
	return out, nil
}

func keepRegular(root string, files []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range files {
		if seen[f] {
			continue
		}
		seen[f] = true
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// DocRef names one Markdown file to read.
type DocRef struct {
	Abs string // path on disk
	Rel string // root-relative, slash separated
}

var skipDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true, "testdata": true}

// DiscoverDocs expands files and directories into Markdown documents.
// Directories are searched recursively for .md and .markdown files.
//
// A path given through a symbolic link is resolved first, and the resolved
// path must lie inside the root: a document is read and rewritten only where
// it really is. Symbolic links met during a directory search are skipped.
// SPEC.md section 9.
func DiscoverDocs(args []string, cwd, root string) ([]DocRef, error) {
	if len(args) == 0 {
		args = []string{"."}
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []DocRef
	add := func(abs string) error {
		rel, err := filepath.Rel(realRoot, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return errors.New(abs + " is outside the root " + root)
		}
		rel = filepath.ToSlash(rel)
		if !seen[rel] {
			seen[rel] = true
			out = append(out, DocRef{Abs: abs, Rel: rel})
		}
		return nil
	}
	for _, a := range args {
		abs := a
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(cwd, a)
		}
		abs, err := filepath.EvalSymlinks(filepath.Clean(abs))
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if err := add(abs); err != nil {
				return nil, err
			}
			continue
		}
		err = filepath.WalkDir(abs, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if path != abs && skipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(d.Name()))
			if ext == ".md" || ext == ".markdown" {
				return add(path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, nil
}
