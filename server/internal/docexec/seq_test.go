package docexec_test

import (
	"context"
	"testing"

	"github.com/nickstrad/mansio/server/internal/actor"
	"github.com/nickstrad/mansio/server/internal/ir"
)

func TestMutationRollsBackOnSequenceOverflow(t *testing.T) {
	s := mustDecode(t, modelSchema)
	d := openDB(t, s, actor.Config{})
	d.seed(ir.NewObject("notes", []any{ir.NewObject(
		"_id", "a", "_creationTime", 0.0, "_version", 1.0, "title", "t", "n", 1.0, "tag", nil,
	)}))
	if res := d.a.Do(context.Background(),
		`INSERT INTO "_mansio_changes" (table_name, seq) VALUES ('', ?)`, true, int64(ir.MaxSafeInteger)); res.Err != nil {
		t.Fatal(res.Err)
	}
	out := d.exec(body("mutation", "r2", s.Fingerprint, `[{"op":"delete","table":"notes","id":"a"}]`), &listIDs{}, nil)
	if out.err == nil || out.err.Tag != ir.TagStorage {
		t.Fatalf("delete at the sequence limit: %+v", out)
	}
	if docs := d.dump()["notes"].([]any); len(docs) != 1 {
		t.Fatalf("the refused delete left %v", docs)
	}
}
