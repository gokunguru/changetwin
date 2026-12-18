package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"

	"github.com/gokunguru/changetwin/internal/corpus"
	"github.com/gokunguru/changetwin/internal/netdryrun"
	"github.com/gokunguru/changetwin/internal/planner"
)

// PrefetchPlanner overlaps Nexus planning with lab execution: the benchmark asks it to
// start planning upcoming cases while the (single, serialized) lab runs the current
// one. A prefetched plan is computed from exactly the same PlanInput Run would send,
// and is used at most once; a missing prefetch falls through to a normal call.
type PrefetchPlanner struct {
	inner PlannerClient
	mu    sync.Mutex
	jobs  map[string]*prefetchJob
}

type prefetchJob struct {
	done chan struct{}
	plan planner.Plan
	err  error
}

// NewPrefetchPlanner wraps inner.
func NewPrefetchPlanner(inner PlannerClient) *PrefetchPlanner {
	return &PrefetchPlanner{inner: inner, jobs: map[string]*prefetchJob{}}
}

func planKey(in planner.PlanInput) string {
	b, _ := json.Marshal(in)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Prefetch starts planning in the background unless already started.
func (p *PrefetchPlanner) Prefetch(ctx context.Context, in planner.PlanInput) {
	key := planKey(in)
	p.mu.Lock()
	if _, ok := p.jobs[key]; ok {
		p.mu.Unlock()
		return
	}
	job := &prefetchJob{done: make(chan struct{})}
	p.jobs[key] = job
	p.mu.Unlock()
	go func() {
		defer close(job.done)
		job.plan, job.err = p.inner.Plan(ctx, in)
	}()
}

// Plan returns the prefetched plan for in (waiting if it is still running), or plans now.
func (p *PrefetchPlanner) Plan(ctx context.Context, in planner.PlanInput) (planner.Plan, error) {
	key := planKey(in)
	p.mu.Lock()
	job, ok := p.jobs[key]
	if ok {
		delete(p.jobs, key)
	}
	p.mu.Unlock()
	if !ok {
		return p.inner.Plan(ctx, in)
	}
	select {
	case <-job.done:
		return job.plan, job.err
	case <-ctx.Done():
		return planner.Plan{}, ctx.Err()
	}
}

// ProposeConfigFix delegates to the wrapped planner.
func (p *PrefetchPlanner) ProposeConfigFix(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) ([]corpus.Edit, string, error) {
	return p.inner.ProposeConfigFix(ctx, ticket, topologySummary, currentDiff, failures, nodeConfigs)
}

// ProposeConfigFixWithUsage delegates when the wrapped planner reports usage.
func (p *PrefetchPlanner) ProposeConfigFixWithUsage(ctx context.Context, ticket, topologySummary, currentDiff string, failures []netdryrun.CheckOutcome, nodeConfigs map[string]string) (planner.ConfigFix, error) {
	if u, ok := p.inner.(usagePlannerClient); ok {
		return u.ProposeConfigFixWithUsage(ctx, ticket, topologySummary, currentDiff, failures, nodeConfigs)
	}
	edits, summary, err := p.inner.ProposeConfigFix(ctx, ticket, topologySummary, currentDiff, failures, nodeConfigs)
	return planner.ConfigFix{Edits: edits, Summary: summary}, err
}
