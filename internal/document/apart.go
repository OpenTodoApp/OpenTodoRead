package document

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const (
	// Command is the word that makes the server's own program read a PDF or a Word document from its input, and nothing else.
	Command = "read-pdf"
	// longest is how long a PDF may take: two minutes are thousands of pages.
	longest = 2 * time.Minute
	// mostMemory bounds what the program that reads a PDF may use.
	mostMemory = 1 << 30
)

// ErrNoReader is a server that cannot start its own program again: it reads neither, rather than one inside itself.
var ErrNoReader = errors.New("the program that reads PDFs did not start")

// answer is what that program writes.
type answer struct {
	Document *Document
	Locked   bool
}

// Apart reads a file as Read does, a PDF or a Word document in a program of its own: one made to break its reader may keep it busy for ever
// or fill the memory, and then only that program stops. program is the server's own.
func Apart(ctx context.Context, program, kind string, file []byte) (*Document, error) {
	if kind != PDF && kind != DOCX || program == "" {
		return Read(kind, bytes.NewReader(file), int64(len(file)))
	}
	ctx, cancel := context.WithTimeout(ctx, longest)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, Command) // #nosec G204 -- the server's own program, as os.Executable says
	cmd.Env = []string{}                              // nothing of the server's settings
	cmd.Stdin = bytes.NewReader(file)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if cmd.Process == nil && ctx.Err() == nil {
		return nil, fmt.Errorf("%w: %w", ErrNoReader, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBroken, err)
	}
	var a answer
	if err := json.Unmarshal(out, &a); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBroken, err)
	}
	switch {
	case a.Locked:
		return nil, ErrLocked
	case a.Document == nil:
		return nil, ErrBroken
	}
	return a.Document, nil
}

// ServeApart is the other side of Apart.
func ServeApart(in io.Reader, out io.Writer) error {
	go func() {
		var m runtime.MemStats
		for range time.Tick(200 * time.Millisecond) {
			if runtime.ReadMemStats(&m); m.HeapAlloc > mostMemory {
				fmt.Fprintln(os.Stderr, "too much memory")
				os.Exit(3)
			}
		}
	}()
	file, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	var a answer
	kind := PDF
	if bytes.HasPrefix(file, []byte("PK")) {
		kind = DOCX
	}
	a.Document, err = Read(kind, bytes.NewReader(file), int64(len(file)))
	a.Locked = errors.Is(err, ErrLocked)
	return json.NewEncoder(out).Encode(a)
}
