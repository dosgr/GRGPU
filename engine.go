// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type chunkState struct {
	ID       string
	Attempt  int
	Done     bool
	Digest   string
	Units    int64
	Output   []byte
	Failures int
}

type scheduledJob struct {
	ID     string
	Req    JobRequest
	Chunks []chunkState
}

func chunkCount(req JobRequest) int {
	switch req.Type {
	case "montecarlo-v1":
		if req.Samples >= 4000 {
			return 4
		}
		return 2
	case "mandelbrot-i32-v1":
		if req.Width >= 256 {
			return req.Width / 32
		}
		return 1
	default:
		return 1
	}
}

func runScheduled(req JobRequest, failFirst bool) (JobResult, []chunkState, error) {
	n := chunkCount(req)
	job := scheduledJob{ID: newMsgID(), Req: req}
	for i := 0; i < n; i++ {
		job.Chunks = append(job.Chunks, chunkState{ID: fmt.Sprintf("%s:%d", job.ID, i)})
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	errCh := make(chan error, n)
	for i := range job.Chunks {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for attempt := 1; attempt <= 2; attempt++ {
				part := req
				if req.Type == "montecarlo-v1" {
					part.Chunk = i
					part.Chunks = n
				}
				if failFirst && attempt == 1 && i == 0 {
					mu.Lock()
					job.Chunks[i].Attempt = attempt
					job.Chunks[i].Failures++
					mu.Unlock()
					continue
				}
				res, err := executeJob(part)
				if err != nil || verifyJob(part, res) != nil {
					mu.Lock()
					job.Chunks[i].Attempt = attempt
					job.Chunks[i].Failures++
					mu.Unlock()
					continue
				}
				mu.Lock()
				job.Chunks[i] = chunkState{ID: job.Chunks[i].ID, Attempt: attempt, Done: true, Digest: res.Digest, Units: res.Units, Output: res.Output, Failures: job.Chunks[i].Failures}
				mu.Unlock()
				return
			}
			errCh <- fmt.Errorf("chunk %d failed", i)
		}(i)
	}
	wg.Wait()
	close(errCh)
	if err := <-errCh; err != nil {
		return JobResult{}, job.Chunks, err
	}
	if req.Type != "montecarlo-v1" || n == 1 {
		res, err := executeJob(req)
		return res, job.Chunks, err
	}
	var hits, samples uint64
	var units int64
	for _, c := range job.Chunks {
		var part struct {
			Hits    uint64 `json:"hits"`
			Samples uint64 `json:"samples"`
		}
		if err := json.Unmarshal(c.Output, &part); err != nil {
			return JobResult{}, job.Chunks, err
		}
		hits += part.Hits
		samples += part.Samples
		units += c.Units
	}
	raw, _ := json.Marshal(map[string]uint64{"hits": hits, "samples": samples})
	return JobResult{Type: req.Type, Output: raw, Digest: jobDigest(raw), Units: units}, job.Chunks, nil
}

func measureJob(req JobRequest) (JobResult, time.Duration, error) {
	start := time.Now()
	res, _, err := runScheduled(req, false)
	return res, time.Since(start), err
}
