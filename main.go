package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const defaultQueuePath = "evalq.json"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "evalq:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command: add, list, run, report")
	}
	switch args[0] {
	case "add":
		return runAdd(args[1:], out)
	case "list":
		return runList(args[1:], out)
	case "run":
		return runRun(args[1:], out)
	case "report":
		return runReport(args[1:], out)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runAdd(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	prio := fs.Int("prio", 0, "priority, higher runs first")
	queuePath := fs.String("queue", defaultQueuePath, "path to the queue file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("add takes exactly one cases file")
	}
	file, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer file.Close()
	cases, err := parseCases(file)
	if err != nil {
		return fmt.Errorf("%s: %w", fs.Arg(0), err)
	}
	q, err := loadQueue(*queuePath)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, c := range cases {
		q.Add(c.Name, c.Note, *prio, now)
	}
	if err := saveQueue(*queuePath, q); err != nil {
		return err
	}
	fmt.Fprintf(out, "queued %d cases at priority %d\n", len(cases), *prio)
	return nil
}

func runList(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	queuePath := fs.String("queue", defaultQueuePath, "path to the queue file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	q, err := loadQueue(*queuePath)
	if err != nil {
		return err
	}
	pending := q.Pending()
	if len(pending) == 0 {
		fmt.Fprintln(out, "queue is empty")
		return nil
	}
	for _, job := range pending {
		fmt.Fprintf(out, "%3d  prio=%-3d %-16s %s\n", job.ID, job.Prio, job.Name, job.Note)
	}
	return nil
}

func runRun(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.Int("limit", 5, "how many jobs to mark done")
	queuePath := fs.String("queue", defaultQueuePath, "path to the queue file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *limit < 1 {
		return fmt.Errorf("limit must be at least 1")
	}
	q, err := loadQueue(*queuePath)
	if err != nil {
		return err
	}
	pending := q.Pending()
	if *limit > len(pending) {
		*limit = len(pending)
	}
	now := time.Now().UTC()
	for _, job := range pending[:*limit] {
		q.MarkDone(job.ID, now)
		fmt.Fprintf(out, "ran %-16s prio=%d\n", job.Name, job.Prio)
	}
	if *limit == 0 {
		fmt.Fprintln(out, "nothing to run")
	}
	if err := saveQueue(*queuePath, q); err != nil {
		return err
	}
	return nil
}

func runReport(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	queuePath := fs.String("queue", defaultQueuePath, "path to the queue file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	q, err := loadQueue(*queuePath)
	if err != nil {
		return err
	}
	done, pending, span := q.Stats()
	rate := 0.0
	if span > 0 {
		rate = float64(done) / span.Seconds()
	}
	fmt.Fprintf(out, "done=%d pending=%d window=%s throughput=%.4f jobs/s\n",
		done, pending, span.Round(time.Second), rate)
	return nil
}
