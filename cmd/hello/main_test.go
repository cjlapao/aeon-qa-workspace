package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// The tests below drive parseArgs and run directly with injected writers, so
// the compiled binary is never started. A subprocess would make the exit code
// and the two output streams awkward to observe and slow to assert on; here
// they are plain return values and buffer contents.

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name     string   // subtest name
		args     []string // arguments as the shell would have passed them
		wantName string
		wantLang string
		wantErr  bool // whether an error is expected
	}{
		{name: "no arguments", args: nil, wantName: "", wantLang: "", wantErr: false},
		{name: "one argument is a name", args: []string{"Alice"}, wantName: "Alice", wantLang: "", wantErr: false},
		{name: "two arguments are name and language", args: []string{"Alice", "pt"}, wantName: "Alice", wantLang: "pt", wantErr: false},
		{name: "empty strings are accepted as-is", args: []string{"", "pt"}, wantName: "", wantLang: "pt", wantErr: false},
		{name: "a name that looks like a flag", args: []string{"-lang"}, wantName: "-lang", wantLang: "", wantErr: false},
		{name: "three arguments is an error", args: []string{"Alice", "pt", "extra"}, wantErr: true},
		{name: "four arguments is an error", args: []string{"a", "b", "c", "d"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotLang, err := parseArgs(tt.args)

			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs(%q) err = %v, wantErr = %v", tt.args, err, tt.wantErr)
			}
			if gotName != tt.wantName {
				t.Errorf("parseArgs(%q) name = %q, want %q", tt.args, gotName, tt.wantName)
			}
			if gotLang != tt.wantLang {
				t.Errorf("parseArgs(%q) lang = %q, want %q", tt.args, gotLang, tt.wantLang)
			}
			if tt.wantErr && !strings.Contains(err.Error(), usageLine) {
				t.Errorf("parseArgs(%q) err = %q, want it to contain the usage line %q", tt.args, err, usageLine)
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name       string   // subtest name
		args       []string // arguments handed to run
		wantOut    string   // exact stdout
		wantErrOut string   // exact stderr
		wantCode   int      // exact exit code
	}{
		{
			name:     "no arguments greets the world in English",
			args:     nil,
			wantOut:  "Hello, world!\n",
			wantCode: 0,
		},
		{
			name:     "a name greets that name",
			args:     []string{"Alice"},
			wantOut:  "Hello, Alice!\n",
			wantCode: 0,
		},
		{
			name:     "a name and pt greets in Portuguese",
			args:     []string{"Alice", "pt"},
			wantOut:  "Olá, Alice!\n",
			wantCode: 0,
		},
		{
			name:     "an empty name argument still greets the world",
			args:     []string{""},
			wantOut:  "Hello, world!\n",
			wantCode: 0,
		},
		{
			name:     "an empty name in pt uses the Portuguese no-name greeting",
			args:     []string{"", "pt"},
			wantOut:  "Olá, mundo!\n",
			wantCode: 0,
		},
		{
			name:     "an unsupported language falls back to English",
			args:     []string{"Alice", "fr"},
			wantOut:  "Hello, Alice!\n",
			wantCode: 0,
		},
		{
			name:     "an empty language argument is English",
			args:     []string{"Alice", ""},
			wantOut:  "Hello, Alice!\n",
			wantCode: 0,
		},
		{
			name:       "too many arguments fails with usage on stderr",
			args:       []string{"Alice", "pt", "extra"},
			wantOut:    "",
			wantErrOut: "hello: got 3 arguments, want at most 2\nusage: hello [name] [language]\n",
			wantCode:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			gotCode := run(tt.args, &stdout, &stderr)

			if gotCode != tt.wantCode {
				t.Errorf("run(%q) exit code = %d, want %d", tt.args, gotCode, tt.wantCode)
			}
			if gotOut := stdout.String(); gotOut != tt.wantOut {
				t.Errorf("stdout = %q, want %q", gotOut, tt.wantOut)
			}
			if gotErr := stderr.String(); gotErr != tt.wantErrOut {
				t.Errorf("stderr = %q, want %q", gotErr, tt.wantErrOut)
			}
		})
	}
}

// failWriter is an io.Writer whose every write fails, used to drive the
// output-error path of run without touching the filesystem.
type failWriter struct {
	err   error
	calls int
}

func (f *failWriter) Write(p []byte) (int, error) {
	f.calls++
	return 0, f.err
}

// TestRunFailsWhenStdoutFails covers the branch that a green "exit 0" would
// otherwise hide: if the greeting cannot be written, run must report the
// failure on stderr and exit non-zero, rather than claim success for a line
// the reader never received.
func TestRunFailsWhenStdoutFails(t *testing.T) {
	stdout := &failWriter{err: errors.New("disk on fire")}
	var stderr bytes.Buffer

	if code := run([]string{"Alice"}, stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1 when stdout fails", code)
	}
	if stdout.calls == 0 {
		t.Error("stdout was never written to, so the failure path was not reached")
	}
	gotErr := stderr.String()
	if !strings.Contains(gotErr, "writing greeting") || !strings.Contains(gotErr, "disk on fire") {
		t.Errorf("stderr = %q, want it to name the write failure", gotErr)
	}
}

// TestRunFailsQuietlyWhenStderrAlsoFails drives the usage-error branch with a
// stderr that also fails: the dropped write is deliberate (there is no second
// channel to complain through), and the exit code is the only report left.
func TestRunFailsQuietlyWhenStderrAlsoFails(t *testing.T) {
	stdout := &failWriter{err: errors.New("no stdout")}
	stderr := &failWriter{err: errors.New("no stderr")}

	if code := run([]string{"a", "b", "c"}, stdout, stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if stderr.calls == 0 {
		t.Error("stderr was never attempted, so the diagnostic was skipped entirely")
	}
}

// TestRunWritesNothingOnUsageError pins the pair the usage contract needs: a
// rejected invocation must produce exactly one line of diagnostic and no
// greeting, so a script wrapping the command never sees both streams carry
// text. The exit code alone would not catch a partial greeting on stdout.
func TestRunWritesNothingOnUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := run([]string{"a", "b", "c"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty on a usage error", stdout.String())
	}
	if lines := strings.Count(stderr.String(), "\n"); lines != 2 {
		t.Errorf("stderr = %q, want the error line and the usage line", stderr.String())
	}
}
