package tree

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// The tests below cover anomaly A16, the residue of A10 and A15 in
// IsJunction: Windows refuses to open a junction being deleted with
// ERROR_ACCESS_DENIED, the error of a denied permission.

// junctionBeingDeleted makes a junction to a directory outside root, takes
// its metadata, then marks the junction, not its target, as being deleted.
func junctionBeingDeleted(t *testing.T, root string) (link, target string, info os.FileInfo) {
	t.Helper()
	target = t.TempDir()
	mustWriteFile(t, filepath.Join(target, "inside.txt"), "x")
	link = filepath.Join(root, "link")
	makeJunction(t, link, target)
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	markDeletePending(t, link)
	return link, target, info
}

// requireTargetIntact fails if marking or reading the junction touched its
// target.
func requireTargetIntact(t *testing.T, target string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(target, "inside.txt")); err != nil {
		t.Fatalf("the junction's target was touched: %v", err)
	}
}

// TestIsJunctionOfAJunctionBeingDeleted: the metadata of a junction taken
// before its deletion started, IsJunction reports the junction as no longer
// existing, never as a denied permission, and never as a plain entry.
func TestIsJunctionOfAJunctionBeingDeleted(t *testing.T) {
	link, target, info := junctionBeingDeleted(t, t.TempDir())
	junction, err := IsJunction(link, info)
	if junction || !errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
		t.Fatalf("IsJunction of a junction being deleted = %t, %v; want no longer existing", junction, err)
	}
	if n := heldHandles.Load(); n != 0 {
		t.Fatalf("%d handles left open", n)
	}
	requireTargetIntact(t, target)
}

// TestScanReportsAJunctionBeingDeletedAsGone: the scan names a junction
// removed during it as no longer existing, as it names a directory.
func TestScanReportsAJunctionBeingDeletedAsGone(t *testing.T) {
	root := t.TempDir()
	_, target, _ := junctionBeingDeleted(t, root)
	_, err := NewScanner(ScanOptions{RootAbs: root, RootName: "root"}).Scan(context.Background())
	if err == nil || err.Error() != `read metadata for "link": entry no longer exists` {
		t.Fatalf("scan with a junction being deleted: %v", err)
	}
	if n := heldHandles.Load(); n != 0 {
		t.Fatalf("%d handles left open", n)
	}
	requireTargetIntact(t, target)
}

// setNTStatus makes every refused open of the test read status as its NT
// status.
func setNTStatus(t *testing.T, status windows.NTStatus) {
	t.Helper()
	old := ntStatus
	ntStatus = func() windows.NTStatus { return status }
	t.Cleanup(func() { ntStatus = old })
}

// TestRefusalWithoutDeletionStaysDenied: when the NT status of a refused open
// is a denied access, the denial stays, for the junction of A16 and the
// directory listing of A10. The opens are refused by a deletion in progress,
// and their NT status reads as a denied ACL would: this runs on every
// machine, CI runners included, whose token bypasses ACLs
// (TestJunctionDeniedStaysDenied).
func TestRefusalWithoutDeletionStaysDenied(t *testing.T) {
	root := t.TempDir()
	link, target, info := junctionBeingDeleted(t, root)
	dir := filepath.Join(root, "doomed")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	markDeletePending(t, dir)
	setRetryDelays(t, time.Millisecond)
	setNTStatus(t, windows.STATUS_ACCESS_DENIED)

	if junction, err := IsJunction(link, info); junction || !errors.Is(err, os.ErrPermission) || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("IsJunction with a denied access = %t, %v; want the denied permission", junction, err)
	}
	if _, err := readDirContext(context.Background(), dir); !errors.Is(err, os.ErrPermission) || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("readDirContext with a denied access: %v, want the denied permission", err)
	}
	// The scan lists names in order: "doomed" fails before "link" is read.
	_, err := NewScanner(ScanOptions{RootAbs: root, RootName: "root"}).Scan(context.Background())
	if err == nil || err.Error() != `read directory "doomed": permission denied` {
		t.Fatalf("scan with a denied directory: %v, want its denied permission", err)
	}
	// A root that holds only the junction reaches IsJunction.
	alone := t.TempDir()
	junctionBeingDeleted(t, alone)
	_, err = NewScanner(ScanOptions{RootAbs: alone, RootName: "root"}).Scan(context.Background())
	if err == nil || err.Error() != `read metadata for "link": permission denied` {
		t.Fatalf("scan with a denied junction: %v, want its denied permission", err)
	}
	if n := heldHandles.Load(); n != 0 {
		t.Fatalf("%d handles left open", n)
	}
	requireTargetIntact(t, target)
}

// TestJunctionDeniedStaysDenied: a junction whose attributes its ACL denies
// stays a denied permission. It needs a token that honors ACLs: the token of
// GitHub's Windows runners bypasses them, and there
// TestRefusalWithoutDeletionStaysDenied proves the same rule.
func TestJunctionDeniedStaysDenied(t *testing.T) {
	root := t.TempDir()
	target := t.TempDir()
	link := filepath.Join(root, "link")
	makeJunction(t, link, target)
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	sid := currentUserSID(t)
	// The parent's listing grants a child's attributes: deny both, on the
	// junction itself (/L), never on its target.
	for _, args := range [][]string{{root, "/deny", "*" + sid + ":(RD)"}, {link, "/L", "/deny", "*" + sid + ":(RA,REA)"}} {
		if output, err := exec.Command("icacls", args...).CombinedOutput(); err != nil {
			t.Fatalf("icacls %v: %v\n%s", args, err, output)
		}
		cleanup := []string{args[0], "/remove:d", "*" + sid}
		if args[1] == "/L" {
			cleanup = []string{args[0], "/L", "/remove:d", "*" + sid}
		}
		t.Cleanup(func() { _ = exec.Command("icacls", cleanup...).Run() })
	}
	junction, err := IsJunction(link, info)
	if err == nil && junction {
		t.Skip("the denied junction is still readable here: this token bypasses the ACL")
	}
	if junction || !errors.Is(err, os.ErrPermission) || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("IsJunction of a denied junction = %t, %v; want the denied permission", junction, err)
	}
	if n := heldHandles.Load(); n != 0 {
		t.Fatalf("%d handles left open", n)
	}
}
