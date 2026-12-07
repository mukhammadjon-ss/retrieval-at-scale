package ingest

import (
	"errors"
	"testing"
)

func TestPlanBatchesCoversCorpusExactly(t *testing.T) {
	for _, tc := range []struct{ total, size, wantN int }{
		{10, 3, 4}, // 0-3 3-6 6-9 9-10
		{9, 3, 3},
		{1, 1000, 1},
		{8_841_823, 1000, 8_842}, // full MS MARCO passage corpus
	} {
		got := PlanBatches(tc.total, tc.size)
		if len(got) != tc.wantN {
			t.Fatalf("PlanBatches(%d, %d): %d ranges, want %d", tc.total, tc.size, len(got), tc.wantN)
		}
		next := 0
		for i, r := range got {
			if r.Start != next {
				t.Fatalf("PlanBatches(%d, %d)[%d].Start = %d, want %d (gap or overlap)", tc.total, tc.size, i, r.Start, next)
			}
			if r.End <= r.Start || r.End-r.Start > tc.size {
				t.Fatalf("PlanBatches(%d, %d)[%d] = %+v: empty or larger than size", tc.total, tc.size, i, r)
			}
			next = r.End
		}
		if next != tc.total {
			t.Fatalf("PlanBatches(%d, %d) ends at %d, want %d", tc.total, tc.size, next, tc.total)
		}
	}
}

func TestPlanBatchesDegenerateInput(t *testing.T) {
	for _, tc := range [][2]int{{0, 10}, {-5, 10}, {10, 0}, {10, -1}} {
		if got := PlanBatches(tc[0], tc[1]); got != nil {
			t.Errorf("PlanBatches(%d, %d) = %v, want nil", tc[0], tc[1], got)
		}
	}
}

func TestDedupeKey(t *testing.T) {
	r := BatchRange{Start: 1000, End: 2000}
	if got, want := DedupeKey("bge-small-v1", r), "ingest:bge-small-v1:1000-2000"; got != want {
		t.Fatalf("DedupeKey = %q, want %q", got, want)
	}
	if DedupeKey("run-a", r) == DedupeKey("run-b", r) {
		t.Fatal("different runs must not share dedupe keys")
	}
}

func TestPointID(t *testing.T) {
	for in, want := range map[string]uint64{"0": 0, "7187158": 7187158, "8841822": 8841822} {
		got, err := PointID(in)
		if err != nil || got != want {
			t.Errorf("PointID(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "abc", "-1", "1.5", "99999999999999999999999"} {
		if _, err := PointID(bad); !errors.Is(err, ErrBadPassageID) {
			t.Errorf("PointID(%q) err = %v, want ErrBadPassageID", bad, err)
		}
	}
}
