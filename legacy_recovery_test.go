// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type durableChunk struct {
	ID     string    `json:"id"`
	Index  int       `json:"index"`
	Done   bool      `json:"done"`
	Digest string    `json:"digest,omitempty"`
	Result JobResult `json:"result,omitempty"`
}

type durableJob struct {
	ID      string         `json:"id"`
	To      string         `json:"to"`
	Request JobRequest     `json:"request"`
	Status  string         `json:"status"`
	Chunks  []durableChunk `json:"chunks"`
	Updated int64          `json:"updated"`
}

func loadDurableJobs() map[string]durableJob {
	jobs := map[string]durableJob{}
	if raw := read("durable-jobs.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &jobs)
	}
	return jobs
}

func saveDurableJobs(jobs map[string]durableJob) {
	b, _ := json.Marshal(jobs)
	_ = write("durable-jobs.json", b)
}

func runRecoverableRemote(to string, req JobRequest) (JobResult, error) {
	jobs := loadDurableJobs()
	id := req.Type + ":" + fmt.Sprint(req.Seed) + ":" + fmt.Sprint(req.Samples)
	job, ok := jobs[id]
	if !ok {
		job = durableJob{ID: id, To: to, Request: req, Status: "running"}
		n := req.Chunks
		if n < 1 {
			n = 1
		}
		for i := 0; i < n; i++ {
			job.Chunks = append(job.Chunks, durableChunk{ID: id + ":" + fmt.Sprint(i), Index: i})
		}
	}
	var last JobResult
	for i := range job.Chunks {
		ch := &job.Chunks[i]
		if ch.Done {
			last = ch.Result
			continue
		}
		part := req
		part.Chunk = ch.Index
		part.Chunks = len(job.Chunks)
		var res JobResult
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			res, err = remoteJob(to, part)
			if err == nil {
				break
			}
			time.Sleep(time.Duration(attempt+1) * time.Second)
		}
		if err != nil {
			job.Status = "interrupted"
			job.Updated = time.Now().Unix()
			jobs[id] = job
			saveDurableJobs(jobs)
			return JobResult{}, fmt.Errorf("job interrupted; verified chunks kept; retry resumes pending chunks")
		}
		ch.Done = true
		ch.Digest = res.Digest
		ch.Result = res
		last = res
		job.Updated = time.Now().Unix()
		jobs[id] = job
		saveDurableJobs(jobs)
		recordMeterEvent(meterEvent{Class: "Verified", Type: req.Type, Units: res.Units, Backend: "cpu", Chunk: ch.ID})
	}
	job.Status = "verified"
	jobs[id] = job
	saveDurableJobs(jobs)
	return last, nil
}
func remoteJob(to string, req JobRequest) (JobResult, error) {
	a6.mu.Lock()
	c := a6.mesh
	from := a6.meshPeer
	if a6.pending == nil {
		a6.pending = map[string]chan meshMsg{}
	}
	ch := make(chan meshMsg, 1)
	id := newMsgID()
	a6.pending[id] = ch
	a6.mu.Unlock()
	defer func() {
		a6.mu.Lock()
		delete(a6.pending, id)
		a6.mu.Unlock()
	}()
	if c == nil {
		return JobResult{}, fmt.Errorf("no genesis relay connected")
	}
	payload, _ := json.Marshal(req)
	if err := meshWrite(meshMsg{ID: id, Op: "forward", TTL: 6, From: from, To: to, Payload: payload}); err != nil {
		return JobResult{}, err
	}
	select {
	case got := <-ch:
		if got.Error != "" || got.Op == "error" {
			return JobResult{}, fmt.Errorf("%s", got.Error)
		}
		var res JobResult
		if err := json.Unmarshal(got.Payload, &res); err != nil {
			return JobResult{}, err
		}
		if err := verifyJob(req, res); err != nil {
			recordMeterEvent(meterEvent{Class: "Failed", Type: req.Type})
			return JobResult{}, err
		}
		recordMeterEvent(meterEvent{Class: "Verified", Type: req.Type, Units: res.Units, Backend: "cpu", Chunk: id})
		return res, nil
	case <-time.After(20 * time.Second):
		return JobResult{}, fmt.Errorf("remote job timeout")
	}
}
