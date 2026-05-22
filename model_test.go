package dlprogress

import (
	"strings"
	"testing"
)

// dispatch sends a message through Update and returns the new Model.
func dispatch(m Model, msg interface{}) Model {
	nm, _ := m.Update(msg)
	return nm.(Model)
}

func TestAddFileAndProgress(t *testing.T) {
	m := New(WithWidth(100), WithWorkerBarWidth(6))

	m = dispatch(m, AddFileMsg{ID: "a", Name: "big.iso", Size: 1000, Workers: 4})
	if m.FileCount() != 1 {
		t.Fatalf("expected 1 file, got %d", m.FileCount())
	}

	// Each worker reports 100 bytes -> 400/1000 total = 40%.
	for w := 0; w < 4; w++ {
		m = dispatch(m, ChunkProgressMsg{FileID: "a", WorkerID: w, Downloaded: 100, ChunkTotal: 250})
	}

	f := m.files["a"]
	if got := f.total(); got != 400 {
		t.Fatalf("expected total 400, got %d", got)
	}

	out := m.View()
	if !strings.Contains(out, "big.iso") {
		t.Errorf("view missing file name; got:\n%s", out)
	}
	if !strings.Contains(out, "40.0%") {
		t.Errorf("view missing 40.0%% marker; got:\n%s", out)
	}
}

func TestProgressDecreaseIgnored(t *testing.T) {
	m := New()
	m = dispatch(m, AddFileMsg{ID: "x", Name: "x", Size: 100, Workers: 1})
	m = dispatch(m, ChunkProgressMsg{FileID: "x", WorkerID: 0, Downloaded: 50})
	m = dispatch(m, ChunkProgressMsg{FileID: "x", WorkerID: 0, Downloaded: 10}) // ignored
	if got := m.files["x"].downloaded[0]; got != 50 {
		t.Fatalf("expected 50, got %d", got)
	}
}

func TestUnknownFileIDIsNoop(t *testing.T) {
	m := New()
	m = dispatch(m, ChunkProgressMsg{FileID: "nope", WorkerID: 0, Downloaded: 1})
	m = dispatch(m, FileDoneMsg{FileID: "nope"})
	m = dispatch(m, FileErrorMsg{FileID: "nope"})
	if m.FileCount() != 0 {
		t.Fatalf("expected 0 files, got %d", m.FileCount())
	}
}

func TestDoneAndAllDone(t *testing.T) {
	m := New()
	m = dispatch(m, AddFileMsg{ID: "a", Name: "a", Size: 100, Workers: 2})
	m = dispatch(m, AddFileMsg{ID: "b", Name: "b", Size: 100, Workers: 2})
	if m.AllDone() {
		t.Fatal("not all done yet")
	}
	m = dispatch(m, FileDoneMsg{FileID: "a"})
	m = dispatch(m, FileErrorMsg{FileID: "b"})
	if !m.AllDone() {
		t.Fatal("expected AllDone after both terminal states")
	}
	if m.files["a"].status != StatusDone {
		t.Fatal("a should be Done")
	}
	if m.files["b"].status != StatusError {
		t.Fatal("b should be Error")
	}
}

func TestRemoveFile(t *testing.T) {
	m := New()
	m = dispatch(m, AddFileMsg{ID: "a", Name: "a", Size: 10, Workers: 1})
	m = dispatch(m, AddFileMsg{ID: "b", Name: "b", Size: 10, Workers: 1})
	m = dispatch(m, RemoveFileMsg{FileID: "a"})
	if m.FileCount() != 1 {
		t.Fatalf("expected 1 file, got %d", m.FileCount())
	}
	if _, ok := m.files["a"]; ok {
		t.Fatal("file a should be removed")
	}
}

func TestIndeterminateRenders(t *testing.T) {
	m := New(WithWidth(80))
	m = dispatch(m, AddFileMsg{ID: "u", Name: "unknown.bin", Size: 0, Workers: 1})
	m = dispatch(m, ChunkProgressMsg{FileID: "u", WorkerID: 0, Downloaded: 12345})
	out := m.View()
	if !strings.Contains(out, "unknown.bin") {
		t.Errorf("view missing name; got:\n%s", out)
	}
	if !strings.Contains(out, "--.-%") {
		t.Errorf("indeterminate should show --.-%% placeholder; got:\n%s", out)
	}
}
