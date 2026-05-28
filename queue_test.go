package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, text string) []Case {
	t.Helper()
	cases, err := parseCases(strings.NewReader(text))
	if err != nil {
		t.Fatalf("parseCases: %v", err)
	}
	return cases
}

func TestParseCasesSkipsComments(t *testing.T) {
	cases := mustParse(t, "# zone checks\n\na-record = resolve apex\nmx-priority = order MX hosts\n")
	if len(cases) != 2 {
		t.Fatalf("want 2 cases, got %d", len(cases))
	}
	if cases[1].Name != "mx-priority" || cases[1].Note != "order MX hosts" {
		t.Fatalf("unexpected case: %+v", cases[1])
	}
}

func TestParseCasesRejectsBareName(t *testing.T) {
	if _, err := parseCases(strings.NewReader("a-record\n")); err == nil {
		t.Fatal("expected an error for a line without =")
	}
}

func TestPendingOrdersByPriorityThenID(t *testing.T) {
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	q := &Queue{NextID: 1}
	q.Add("low", "", 1, now)
	q.Add("high-a", "", 9, now.Add(time.Minute))
	q.Add("high-b", "", 9, now.Add(2*time.Minute))
	order := q.Pending()
	want := []string{"high-a", "high-b", "low"}
	for i, name := range want {
		if order[i].Name != name {
			t.Fatalf("position %d: want %s, got %s", i, name, order[i].Name)
		}
	}
}

func TestMarkDoneHidesJobFromPending(t *testing.T) {
	now := time.Now().UTC()
	q := &Queue{NextID: 1}
	job := q.Add("ttl-floor", "", 3, now)
	if !q.MarkDone(job.ID, now.Add(time.Second)) {
		t.Fatal("MarkDone returned false for a queued job")
	}
	if q.MarkDone(job.ID, now) {
		t.Fatal("MarkDone should ignore an already finished job")
	}
	if len(q.Pending()) != 0 {
		t.Fatal("finished job still pending")
	}
}

func TestStatsWindow(t *testing.T) {
	start := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	q := &Queue{NextID: 1}
	first := q.Add("a-record", "", 2, start)
	q.Add("cname-flat", "", 2, start)
	q.MarkDone(first.ID, start.Add(4*time.Second))
	done, pending, span := q.Stats()
	if done != 1 || pending != 1 {
		t.Fatalf("want done=1 pending=1, got done=%d pending=%d", done, pending)
	}
	if span != 4*time.Second {
		t.Fatalf("want 4s window, got %s", span)
	}
}

func TestQueueRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "evalq.json")
	q := &Queue{NextID: 1}
	q.Add("mx-priority", "order hosts", 5, time.Now().UTC())
	if err := saveQueue(path, q); err != nil {
		t.Fatalf("saveQueue: %v", err)
	}
	loaded, err := loadQueue(path)
	if err != nil {
		t.Fatalf("loadQueue: %v", err)
	}
	if loaded.NextID != 2 || len(loaded.Jobs) != 1 {
		t.Fatalf("unexpected reload: %+v", loaded)
	}
}
