package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"unicode/utf8"
)

// collapse compacts the input in place, preserving BOM and each retained
// line's original terminator. TIME is a case-sensitive prefix at column one.
func collapse(data []byte) []byte {
	out := data[:0]
	if bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
		out = data[:3]
		data = data[3:]
	}
	var pending []byte
	for len(data) > 0 {
		end := bytes.IndexAny(data, "\r\n")
		if end < 0 {
			end = len(data)
		} else {
			end++
			if data[end-1] == '\r' && end < len(data) && data[end] == '\n' {
				end++
			}
		}
		line := data[:end]
		data = data[end:]
		if bytes.HasPrefix(line, []byte("TIME")) {
			pending = line
			continue
		}
		out = append(out, pending...)
		pending = nil
		out = append(out, line...)
	}
	return append(out, pending...)
}

func sameFile(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}

var errEncoding = errors.New("invalid UTF-8")

func readScript(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(data) {
		return nil, errEncoding
	}
	return data, nil
}

// Write next to the destination so a failed write won't truncate a prior result.
func replace(path string, data []byte) error {
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if info != nil && (!info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0) {
		return os.ErrPermission
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dsc-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if info != nil {
		if err = os.Chmod(name, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.Rename(name, path)
}
