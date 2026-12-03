package docexec_test

import (
	"testing"

	"github.com/nickstrad/mansio/server/internal/actor"
	"github.com/nickstrad/mansio/server/internal/ir"
)

func TestPatchRejectsVersionOverflow(t *testing.T) {
	s := mustDecode(t, modelSchema)
	d := openDB(t, s, actor.Config{})
	d.seed(ir.NewObject("notes", []any{ir.NewObject(
		"_id", "a", "_creationTime", 0.0, "_version", float64(ir.MaxSafeInteger), "title", "t", "n", 1.0, "tag", nil,
	)}))
	out := d.exec(body("mutation", "r1", s.Fingerprint, `[{"op":"patch","table":"notes","id":"a","value":{"n":2}}]`), &listIDs{}, nil)
	if out.err == nil || out.err.Tag != ir.TagStorage {
		t.Fatalf("patch at the version limit: %+v", out)
	}
	if n := d.dump()["notes"].([]any)[0].(*ir.Object).Value("n"); n != 1.0 {
		t.Fatalf("the refused patch changed n to %v", n)
	}
}
