// SPDX-License-Identifier: AGPL-3.0-only
// Standalone field verification. Run with Go 1.27.5 in the evidence directory.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
)

type Job struct {
	ID      string
	Size    int
	Digests []string
	PNG     string
}

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func main() {
	b, e := os.ReadFile("jobs.json")
	if e != nil {
		panic(e)
	}
	var jobs []Job
	if json.Unmarshal(b, &jobs) != nil || len(jobs) != 2 {
		panic("bad records")
	}
	for _, job := range jobs {
		n := job.Size
		if n != 32*len(job.Digests) || n < 128 || n > 1024 {
			panic("bad size")
		}
		img := image.NewGray(image.Rect(0, 0, n, n))
		escape := make([]int, n*n)
		for i := range escape {
			x0, y0 := (i%n)*12288/n-8192, (i/n)*12288/n-6144
			x, y, k := 0, 0, 0
			for k < 1024 && x*x+y*y <= 67108864 {
				x, y = (x*x-y*y)/4096+x0, 2*x*y/4096+y0
				k++
			}
			escape[i] = k
		}
		hits := 0
		for it := 32; it <= 1024; it++ {
			for i, t := range escape {
				img.Pix[i] = byte(min(t, it)%251 + 1)
			}
			ok := true
			for i, d := range job.Digests {
				if hash(img.Pix[i*n*32:(i+1)*n*32]) != d {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			var buf bytes.Buffer
			if png.Encode(&buf, img) != nil || hash(buf.Bytes()) != job.PNG {
				panic("PNG mismatch")
			}
			hits++
			fmt.Printf("%s %dx%d iterations=%d verified=%d SHA256=%s\n", job.ID, n, n, it, len(job.Digests), hash(buf.Bytes()))
		}
		if hits != 1 {
			panic("missing or ambiguous match")
		}
	}
}
