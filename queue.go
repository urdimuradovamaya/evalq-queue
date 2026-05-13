package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// Case is one parsed line from a cases file.
type Case struct {
	Name string
	Note string
}

// Job is a single evaluation case tracked by the queue.
type Job struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	Note    string    `json:"note,omitempty"`
	Prio    int       `json:"prio"`
	Added   time.Time `json:"added"`
	Done    bool      `json:"done"`
	RanUnix int64     `json:"ran_unix,omitempty"`
}

// Queue is the on-disk state: the next free id plus every job.
type Queue struct {
	NextID int   `json:"next_id"`
	Jobs   []Job `json:"jobs"`
}

// parseCases reads `name = note` lines, skipping blanks and `#` comments.
func parseCases(r io.Reader) ([]Case, error) {
	var cases []Case
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, note, ok := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, fmt.Errorf("line %d: expected name = note", lineNo)
		}
		cases = append(cases, Case{Name: name, Note: strings.TrimSpace(note)})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cases, nil
}

// loadQueue reads the queue file, returning an empty queue when it is missing.
func loadQueue(path string) (*Queue, error) {
	q := &Queue{NextID: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return q, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, q); err != nil {
		return nil, fmt.Errorf("read queue %s: %w", path, err)
	}
	if q.NextID < 1 {
		q.NextID = 1
	}
	return q, nil
}

// saveQueue writes the whole queue back to disk for a single writer.
func saveQueue(path string, q *Queue) error {
	data, err := json.MarshalIndent(q, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// Add appends a job and returns it with its assigned id.
func (q *Queue) Add(name, note string, prio int, now time.Time) Job {
	job := Job{ID: q.NextID, Name: name, Note: note, Prio: prio, Added: now}
	q.NextID++
	q.Jobs = append(q.Jobs, job)
	return job
}

// Pending returns unfinished jobs, highest priority first, oldest first on ties.
func (q *Queue) Pending() []Job {
	pending := make([]Job, 0, len(q.Jobs))
	for _, job := range q.Jobs {
		if !job.Done {
			pending = append(pending, job)
		}
	}
	sort.SliceStable(pending, func(i, j int) bool {
		if pending[i].Prio != pending[j].Prio {
			return pending[i].Prio > pending[j].Prio
		}
		return pending[i].ID < pending[j].ID
	})
	return pending
}

// MarkDone records the completion time for one job id.
func (q *Queue) MarkDone(id int, now time.Time) bool {
	for i := range q.Jobs {
		if q.Jobs[i].ID != id || q.Jobs[i].Done {
			continue
		}
		q.Jobs[i].Done = true
		q.Jobs[i].RanUnix = now.Unix()
		return true
	}
	return false
}

// Stats counts finished and waiting jobs plus the window between the first add
// and the last completion.
func (q *Queue) Stats() (done, pending int, span time.Duration) {
	var first, last time.Time
	for _, job := range q.Jobs {
		if job.Done {
			done++
			ran := time.Unix(job.RanUnix, 0).UTC()
			if last.IsZero() || ran.After(last) {
				last = ran
			}
		} else {
			pending++
		}
		if first.IsZero() || job.Added.Before(first) {
			first = job.Added
		}
	}
	if done == 0 || first.IsZero() || !last.After(first) {
		return done, pending, 0
	}
	return done, pending, last.Sub(first)
}
