package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/pflag"
)

//go:embed lang.json
var translations []byte

func main() {
	dir, err := dataDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, dir))
}

func dataDir() (string, error) {
	if runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Documents", "dsc-TIMEdelete"), nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

func expand(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~\\") {
		if home, err := os.UserHomeDir(); err == nil {
			if len(path) == 1 {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func prompt(in *bufio.Reader, out io.Writer, text string) (string, error) {
	fmt.Fprint(out, text)
	line, err := in.ReadString('\n')
	if err == io.EOF && len(line) > 0 {
		err = nil
	}
	return strings.TrimSpace(line), err
}

func language(s string) string {
	switch strings.ToLower(s) {
	case "en", "1":
		return "en"
	case "ja", "2":
		return "ja"
	}
	return ""
}

// Older versions wrote a single language key in ConfigParser's DEFAULT section.
func savedLanguage(data []byte) string {
	active := false
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			active = strings.EqualFold(line, "[DEFAULT]")
			continue
		}
		if i := strings.IndexAny(line, "=:"); active && i >= 0 && strings.EqualFold(strings.TrimSpace(line[:i]), "language") {
			return language(strings.TrimSpace(line[i+1:]))
		}
	}
	return ""
}

func selectLanguage(requested, settings string, in *bufio.Reader, out io.Writer) (string, error) {
	if requested != "" {
		return requested, nil
	}
	data, err := os.ReadFile(settings)
	if err == nil {
		lang := savedLanguage(data)
		if lang == "" {
			return "", errors.New("invalid Settings.ini. Use --language ja or --language en to reset it")
		}
		return lang, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	for {
		s, err := prompt(in, out, "1. English (en) / 2. 日本語 (ja) > ")
		if err != nil {
			return "", err
		}
		if lang := language(s); lang != "" {
			return lang, nil
		}
		fmt.Fprintln(out, "Invalid input. / 入力を確認してください。")
	}
}

func run(args []string, stdin io.Reader, out, stderr io.Writer, dir string) int {
	flags := pflag.NewFlagSet("dsc-TIMEdelete", pflag.ContinueOnError)
	flags.SetOutput(stderr)
	dest := flags.StringP("output", "o", "", "Output file (default: Output.txt in the data directory)")
	requested := flags.String("language", "", "Save interface language (en or ja)")
	flags.Usage = func() {
		fmt.Fprintln(out, "Usage: dsc-TIMEdelete [input.txt] [-o Output.txt] [--language ja|en]")
		fmt.Fprintln(out, "Keep the last line of each consecutive block starting with TIME in UTF-8 text.")
		fmt.Fprint(out, flags.FlagUsages())
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(stderr, err)
		return 2
	}
	if flags.NArg() > 1 || (flags.Changed("language") && *requested != "en" && *requested != "ja") || (flags.Changed("output") && *dest == "") {
		flags.Usage()
		return 2
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	settings := filepath.Join(dir, "Settings.ini")
	in := bufio.NewReader(stdin)
	lang, err := selectLanguage(*requested, settings, in, out)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var messages map[string]map[string]string
	if err = json.Unmarshal(translations, &messages); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	msg := messages[lang]
	output := filepath.Join(dir, "Output.txt")
	if *dest != "" {
		output = expand(*dest)
	}
	output, err = filepath.Abs(output)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	input := expand(flags.Arg(0))
	var data []byte
	for {
		if flags.NArg() == 0 {
			line, err := prompt(in, out, msg["filepath"]+" ")
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			input = expand(strings.Trim(line, "\""))
		}
		data, err = readScript(input)
		if err == nil {
			break
		}
		switch {
		case errors.Is(err, errEncoding):
			fmt.Fprintln(stderr, msg["encoding"])
		case os.IsNotExist(err):
			fmt.Fprintln(stderr, msg["file_not_found"])
		default:
			fmt.Fprintln(stderr, msg["read_error"], err)
		}
		if flags.NArg() != 0 {
			return 1
		}
	}
	if sameFile(input, output) || sameFile(input, settings) || sameFile(output, settings) {
		fmt.Fprintln(stderr, msg["conflict"])
		return 1
	}
	if *requested != "" || !exists(settings) {
		if err := replace(settings, []byte("[DEFAULT]\nlanguage = "+lang+"\n\n")); err != nil {
			fmt.Fprintln(stderr, msg["settings_error"], err)
		}
	}
	fmt.Fprintln(out, msg["input"], input)
	if err := replace(output, collapse(data)); err != nil {
		fmt.Fprintln(stderr, msg["write_error"], err)
		return 1
	}
	fmt.Fprintln(out, msg["completed"])
	fmt.Fprintln(out, msg["output"], output)
	return 0
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
