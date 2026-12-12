package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCollapse(t *testing.T) {
	long := strings.Repeat("音", 100000)
	for _, tc := range []struct{ name, input, want string }{
		{"empty", "", ""},
		{"single", "TIME(1);\nBAR(1);\n", "TIME(1);\nBAR(1);\n"},
		{"other", "BAR(1);\nTARGET(2);\n", "BAR(1);\nTARGET(2);\n"},
		{"blocks", "TIME(1);\nTIME(2);\nBAR(1);\nTIME(3);\nTIME(4);\nTIME(5);", "TIME(2);\nBAR(1);\nTIME(5);"},
		{"separators", "TIME1\n\nTIME2\n TIME3\ntime4\nTIME5\n", "TIME1\n\nTIME2\n TIME3\ntime4\nTIME5\n"},
		{"mixed", "\ufeffTIME1\r\nTIME2\r\n曲\rTIME3\rTIME4\n", "\ufeffTIME2\r\n曲\rTIME4\n"},
		{"long", "TIME" + long + "\nTIME2\n" + long, "TIME2\n" + long},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := collapse([]byte(tc.input))
			if string(got) != tc.want {
				t.Fatalf("unexpected output (%d bytes)", len(got))
			}
			if string(collapse(got)) != tc.want {
				t.Fatal("changed on second pass")
			}
		})
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func expect(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("%s: %q %v", path, data, err)
	}
}

func invoke(t *testing.T, dir, stdin string, code int, args ...string) string {
	t.Helper()
	var log bytes.Buffer
	got := run(args, strings.NewReader(stdin), &log, &log, dir)
	if got != code {
		t.Fatalf("status %d (want %d): %s", got, code, log.String())
	}
	return log.String()
}

func TestInteractiveAndLegacyConfig(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "譜面 1.txt")
	write(t, src, "TIME1\nTIME2\n")
	log := invoke(t, dir, "invalid\r\n2\r\nno-such-file\n\""+src+"\"\n", 0)
	for _, want := range []string{"Invalid input", "見つかりません", "処理が完了しました"} {
		if !strings.Contains(log, want) {
			t.Fatal(log)
		}
	}
	expect(t, src, "TIME1\nTIME2\n")
	expect(t, filepath.Join(dir, "Output.txt"), "TIME2\n")
	settings := filepath.Join(dir, "Settings.ini")
	expect(t, settings, "[DEFAULT]\nlanguage = ja\n\n")
	write(t, settings, "[DEFAULT]\r\nlanguage = en\r\n\r\n")
	if !strings.Contains(invoke(t, dir, "", 0, src), "Processing completed.") {
		t.Fatal("not English")
	}
	write(t, settings, "broken")
	invoke(t, dir, "", 1, src)
	dst := filepath.Join(dir, "result.txt")
	invoke(t, dir, "", 0, src, "--output", dst, "--language", "ja")
	expect(t, dst, "TIME2\n")
	expect(t, settings, "[DEFAULT]\nlanguage = ja\n\n")
}

func TestNoDataLoss(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "in.txt"), filepath.Join(dir, "out.txt")
	write(t, dst, "prior")
	write(t, src, "\xff")
	invoke(t, dir, "", 1, "--language=en", src, "-o", dst)
	expect(t, dst, "prior")
	write(t, src, "TIME1\nTIME2")
	for _, target := range []string{src, dir, filepath.Join(dir, "Settings.ini"), filepath.Join(dir, "none", "out.txt")} {
		invoke(t, dir, "", 1, "--language=en", src, "-o", target)
		expect(t, src, "TIME1\nTIME2")
	}
	if err := os.Chmod(dst, 0444); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dst, 0600)
	invoke(t, dir, "", 1, src, "-o", dst, "--language=en")
	expect(t, dst, "prior")
}

func TestFlagsAndEOF(t *testing.T) {
	dir := t.TempDir()
	invoke(t, dir, "", 0, "--help")
	invoke(t, dir, "", 2, "--unknown")
	invoke(t, dir, "", 2, "a", "b")
	invoke(t, dir, "", 2, "--language=de")
	invoke(t, dir, "", 1)
	invoke(t, dir, "", 1, "--language", "ja")
	invoke(t, dir, "", 1, "--language", "en", "absent")
}
