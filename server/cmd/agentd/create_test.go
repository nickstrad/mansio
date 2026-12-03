package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/nickstrad/mansio/server/internal/front"
)

func TestCreatingHostCaps(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{DBDir: dir, MaxDBs: 3, MaxDBsPerTenant: 2}
	host := front.NewStaticHost(nil)
	defer host.Close()
	h := newCreatingHost(host, cfg, []string{"a:found"}) // found at start; not served by this test host
	ok := func(db string) {
		t.Helper()
		if _, err := h.Lookup(context.Background(), db); err != nil {
			t.Fatalf("%s: %v", db, err)
		}
	}
	refused := func(db, scope string) {
		t.Helper()
		_, err := h.Lookup(context.Background(), db)
		var q *front.QuotaError
		if !errors.As(err, &q) || q.Scope != scope {
			t.Fatalf("%s: err = %v, want a %s quota", db, err, scope)
		}
		if _, err := os.Stat(dbPath(cfg, db)); !os.IsNotExist(err) {
			t.Fatalf("%s: a refused database left a file (%v)", db, err)
		}
	}
	ok("a:x")
	ok("a:x") // already served: no new count
	refused("a:y", "tenant")
	ok("b:x")
	refused("c:x", "agent")
}

// A database that cannot be opened is not left behind: the empty file this call made is removed, and the
// counts and ids are not spent.
func TestCreatingHostCleansUpAFailedOpen(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{DBDir: dir, MaxDBs: 3, MaxDBsPerTenant: 3}
	host := front.NewStaticHost(nil)
	defer host.Close()
	h := newCreatingHost(host, cfg, nil)
	// A directory where the file would be: the actor cannot open it.
	if err := os.Mkdir(dbPath(cfg, "a:dir.db"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Lookup(context.Background(), "a:dir.db"); !errors.Is(err, front.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	if fi, err := os.Stat(dbPath(cfg, "a:dir.db")); err != nil || !fi.IsDir() {
		t.Fatalf("a path this call did not create was removed: %v", err)
	}
	if h.next != 0 || h.total != 0 {
		t.Fatalf("a failed create advanced next=%d total=%d", h.next, h.total)
	}
}

func TestConcurrentCreatesRespectTheTenantCap(t *testing.T) {
	host := newCreatingHost(front.NewStaticHost(nil), &Config{DBDir: t.TempDir(), MaxDBs: 100, MaxDBsPerTenant: 2}, nil)
	t.Cleanup(host.Close)
	errc := make(chan error, 4)
	for i := range 4 {
		go func() { _, err := host.Lookup(context.Background(), fmt.Sprintf("acme:db%d", i)); errc <- err }()
	}
	var created, refused int
	for range 4 {
		var q *front.QuotaError
		switch err := <-errc; {
		case err == nil:
			created++
		case errors.As(err, &q) && q.Scope == "tenant" && q.Limit == 2:
			refused++
		default:
			t.Fatalf("a first use: %v", err)
		}
	}
	if created != 2 || refused != 2 {
		t.Fatalf("%d created, %d refused; want 2 and 2", created, refused)
	}
}
