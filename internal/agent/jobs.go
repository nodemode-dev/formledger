package agent

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/nodemode-ai/formledger/internal/ids"
)

const (
	jobKeep     = 10 * time.Minute
	consentWait = 2 * time.Minute
	windowWait  = 2 * time.Minute
)

type job struct {
	ID       string          `json:"job"`
	Kind     string          `json:"kind"`
	What     string          `json:"what"`
	State    string          `json:"state"`
	Result   json.RawMessage `json:"result,omitempty"`
	Error    string          `json:"error,omitempty"`
	Started  int64           `json:"started"`
	Finished int64           `json:"finished,omitempty"`
	user     string
	done     chan struct{}
}

type jobs struct {
	mu   sync.Mutex
	byID map[string]*job
}

func newJobs() *jobs { return &jobs{byID: map[string]*job{}} }

func (j *jobs) start(user, kind, what string) *job {
	x := &job{ID: "job_" + ids.New(), Kind: kind, What: what, State: "running", Started: time.Now().UnixMilli(), user: user, done: make(chan struct{})}
	j.mu.Lock()
	defer j.mu.Unlock()
	for id, old := range j.byID {
		if old.Finished > 0 && time.Since(time.UnixMilli(old.Finished)) > jobKeep {
			delete(j.byID, id)
		}
	}
	j.byID[x.ID] = x
	return x
}

func (j *jobs) get(id, user string) *job {
	j.mu.Lock()
	defer j.mu.Unlock()
	x := j.byID[id]
	if x == nil || x.user != user {
		return nil
	}
	return x
}

func (j *jobs) set(x *job, state string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if x.Finished == 0 {
		x.State = state
	}
}

func (j *jobs) finish(x *job, state string, result json.RawMessage, err string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if x.Finished > 0 {
		return
	}
	x.State, x.Result, x.Error, x.Finished = state, result, err, time.Now().UnixMilli()
	close(x.done)
}

func (j *jobs) snapshot(x *job) job {
	j.mu.Lock()
	defer j.mu.Unlock()
	return job{ID: x.ID, Kind: x.Kind, What: x.What, State: x.State, Result: x.Result, Error: x.Error, Started: x.Started, Finished: x.Finished}
}

func (j *jobs) wait(x *job, d time.Duration) job {
	select {
	case <-x.done:
	case <-time.After(d):
	}
	return j.snapshot(x)
}

type consentAsk struct {
	ID      string   `json:"id"`
	Agent   string   `json:"agent"`
	What    string   `json:"what"`
	Offers  []string `json:"offers"`
	Always  string   `json:"always"`
	Expires int64    `json:"expires"`
	Escape  string   `json:"escape"`
	Notes   []string `json:"notes,omitempty"`
	user    string
	key     string
	answer  chan string
}

type consents struct {
	mu      sync.Mutex
	pending map[string]*consentAsk
	allowed map[string]bool
}

func newConsents() *consents {
	return &consents{pending: map[string]*consentAsk{}, allowed: map[string]bool{}}
}

func (c *consents) remembered(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.allowed[key]
}

func (c *consents) open(user, key, agent, what string, notes []string) *consentAsk {
	a := &consentAsk{ID: "consent_" + ids.New(), Agent: agent, What: what, Offers: []string{"deny", "once", "always"}, Always: "agent",
		Expires: time.Now().Add(consentWait).UnixMilli(), Escape: "deny", Notes: notes, user: user, key: key, answer: make(chan string, 1)}
	c.mu.Lock()
	c.pending[a.ID] = a
	c.mu.Unlock()
	return a
}

func (c *consents) close(id string) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

func (c *consents) answer(id, user, choice string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	a := c.pending[id]
	if a == nil || a.user != user {
		return false
	}
	if choice == "always" {
		c.allowed[a.key] = true
	}
	delete(c.pending, id)
	a.answer <- choice
	return true
}

func (c *consents) mine(user string) []*consentAsk {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*consentAsk
	for _, a := range c.pending {
		if a.user == user {
			out = append(out, a)
		}
	}
	return out
}
