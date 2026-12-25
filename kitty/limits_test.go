package kitty

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// replyOf is what the filter answers to the command control with payload.
func replyOf(t *testing.T, control string, payload []byte) string {
	t.Helper()
	f := New(10, 20, 24, 80)
	done := make(chan string, 1)
	go func() {
		f.Write([]byte(seq(control, base64.StdEncoding.EncodeToString(payload))))
		done <- strings.Join(f.TakeResponses(), "")
	}()
	select {
	case r := <-done:
		return r
	case <-time.After(10 * time.Second):
		t.Fatalf("%s: no end", control)
		return ""
	}
}

// What a command says of an image that is too large is an error for the
// command: it does not end the plugin, nor takes its memory.
func TestTooLarge(t *testing.T) {
	header := pngBytes(t, 1, 1)
	binary.BigEndian.PutUint32(header[16:], 1<<30)
	binary.BigEndian.PutUint32(header[20:], 1<<30)
	binary.BigEndian.PutUint32(header[29:], crc32.ChecksumIEEE(header[12:29]))
	for _, tt := range []struct {
		control string
		payload []byte
	}{
		{"a=T,i=1,f=32,s=4294967296,v=4294967296", nil},
		{"a=T,i=1,f=32,s=99999999999999999999,v=99999999999999999999", nil},
		{"a=T,i=1,f=24,s=3074457345618258603,v=2", []byte("abc")},
		{"a=T,i=1,f=100", header},
	} {
		if got := replyOf(t, tt.control, tt.payload); !strings.Contains(got, "i=1;E") {
			t.Errorf("%s: %q", tt.control, got)
		}
	}
}

// The cells of an image have a limit too.
func TestTooManyCells(t *testing.T) {
	for _, control := range []string{"c=99999999999,r=99999999999", "c=2000000000", "r=2000000000"} {
		f := New(10, 20, 24, 80)
		f.BlankLines = true
		f.Write([]byte(seq("a=T,f=100,"+control, base64.StdEncoding.EncodeToString(pngBytes(t, 2, 1)))))
		p, ok := f.Placed(0)
		if !ok || p.Width <= 0 || p.Height <= 0 || p.Width > maxDimension || p.Height > maxDimension ||
			p.Cols <= 0 || p.Rows <= 0 || p.Cols > maxDimension/10 || p.Rows > maxDimension/20 {
			t.Errorf("%s: %dx%d pixels, %dx%d cells", control, p.Width, p.Height, p.Cols, p.Rows)
		}
	}
}

// Only a regular file is read: a device or a named pipe has no end.
func TestReadNotRegular(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no /dev/zero")
	}
	for _, path := range []string{"/dev/zero", t.TempDir()} {
		if got := replyOf(t, "a=q,i=1,t=f,f=100", []byte(path)); !strings.Contains(got, "i=1;E") {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func TestReadLimit(t *testing.T) {
	defer func(n int64) { maxData = n }(maxData)
	maxData = 1000
	data := make([]byte, 2000)
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	w.Write(data)
	w.Close()
	file := filepath.Join(t.TempDir(), "large")
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	for control, payload := range map[string][]byte{
		"a=q,i=1,f=32,s=10,v=10,o=z": z.Bytes(),
		"a=q,i=1,f=32,s=10,v=10,t=f": []byte(file),
	} {
		if got := replyOf(t, control, payload); !strings.Contains(got, "i=1;E") {
			t.Errorf("%s: %q", control, got)
		}
	}
	f := New(10, 20, 24, 80)
	f.Write([]byte(chunks("a=q,i=1,f=32,s=10,v=10", data, 100)))
	if len(f.loadData) != 0 {
		t.Errorf("%d bytes kept", len(f.loadData))
	}
	if got := strings.Join(f.TakeResponses(), ""); strings.Count(got, ";") != 1 || !strings.Contains(got, "i=1;E") {
		t.Errorf("chunks: %q", got)
	}
	// The next transmission works.
	f.Write([]byte(seq("a=q,i=2,f=32,s=1,v=1", "AAAAAA==")))
	if got := strings.Join(f.TakeResponses(), ""); !strings.Contains(got, "i=2;OK") {
		t.Errorf("the next: %q", got)
	}
}

// The images kept for later placements have a limit, and a=d,d=A forgets
// them.
func TestImagesKept(t *testing.T) {
	defer func(n int) { maxKept = n }(maxKept)
	maxKept = 3 * 4
	f := New(10, 20, 24, 80)
	send := func(id string) { f.Write([]byte(seq("a=t,f=32,s=1,v=1,i="+id, "AAAAAA=="))) }
	kept := func(id string) bool {
		f.TakeResponses()
		f.Write([]byte(seq("a=p,i="+id, "")))
		return !strings.Contains(strings.Join(f.TakeResponses(), ""), "ENOENT")
	}
	for _, id := range []string{"1", "2", "3", "2", "4"} {
		send(id)
	}
	if kept("1") || !kept("2") || !kept("3") || !kept("4") {
		t.Errorf("kept %v %v %v %v", kept("1"), kept("2"), kept("3"), kept("4"))
	}
	f.Write([]byte(seq("a=d,d=a", "")))
	if !kept("4") {
		t.Error("d=a deletes the images")
	}
	f.Write([]byte(seq("a=d,d=A", "")))
	if kept("4") {
		t.Error("d=A keeps the images")
	}
}
