// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
)

const jobProtocol = "/grgpu/job/0.6.0"

type JobRequest struct {
	Type         string `json:"type"`
	Input        []byte `json:"input,omitempty"`
	Width        int    `json:"width,omitempty"`
	Height       int    `json:"height,omitempty"`
	Quality      int    `json:"quality,omitempty"`
	Samples      int    `json:"samples,omitempty"`
	Seed         uint64 `json:"seed,omitempty"`
	Chunk        int    `json:"chunk,omitempty"`
	Chunks       int    `json:"chunks,omitempty"`
	Experimental bool   `json:"experimental,omitempty"`
}

type JobResult struct {
	Type   string `json:"type"`
	Output []byte `json:"output"`
	Digest string `json:"digest"`
	Units  int64  `json:"units"`
}

func jobDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum[:])
}

func supportedJobs() []string {
	return []string{
		"mandelbrot-i32-v1",
		"image-resize-v1",
		"image-convert-v1",
		"image-compress-v1",
		"batch-image-v1",
		"audio-convert-v1",
		"audio-analyze-v1",
		"matrix-i32-v1",
		"montecarlo-v1",
	}
}

func jobReady(kind string) bool {
	switch kind {
	case "mandelbrot-i32-v1", "image-resize-v1", "image-convert-v1", "batch-image-v1", "matrix-i32-v1", "montecarlo-v1", "audio-convert-v1":
		return true
	case "image-compress-v1", "audio-analyze-v1":
		return true
	default:
		return false
	}
}

func executeJob(req JobRequest) (JobResult, error) {
	if !jobReady(req.Type) {
		return JobResult{}, fmt.Errorf("unsupported job type")
	}
	var out []byte
	var units int64
	var err error
	switch req.Type {
	case "image-resize-v1":
		out, units, err = resizeImage(req)
	case "image-convert-v1", "image-compress-v1":
		out, units, err = convertImage(req)
	case "batch-image-v1":
		out, units, err = batchImages(req)
	case "audio-convert-v1":
		out, units, err = convertAudio(req)
	case "audio-analyze-v1":
		out, units, err = analyzeAudio(req)
	case "matrix-i32-v1":
		out, units, err = multiplyMatrix(req)
	case "montecarlo-v1":
		out, units, err = monteCarlo(req)
	case "mandelbrot-i32-v1":
		out, units, err = mandelbrotJob(req)
	default:
		err = fmt.Errorf("unsupported job type")
	}
	if err != nil {
		return JobResult{}, err
	}
	return JobResult{Type: req.Type, Output: out, Digest: jobDigest(out), Units: units}, nil
}

func verifyJob(req JobRequest, got JobResult) error {
	want, err := executeJob(req)
	if err != nil {
		return err
	}
	if want.Digest != got.Digest || !bytes.Equal(want.Output, got.Output) {
		return fmt.Errorf("verification failed")
	}
	return nil
}

func mandelbrotJob(req JobRequest) ([]byte, int64, error) {
	size := req.Width
	iter := req.Height
	if size < 128 || size > 1024 || size%32 != 0 || iter < 32 || iter > 1024 {
		return nil, 0, fmt.Errorf("invalid mandelbrot size")
	}
	w := Shard{Manifest: Manifest{Type: "mandelbrot-i32-v1", Size: size, Iterations: iter}, Job: "00000000000000000000000000000000", Y: 0, Attempt: 1}
	var all []byte
	for y := 0; y < size; y += 32 {
		w.Y = y
		all = append(all, render(context.Background(), w, 100)...)
	}
	return all, int64(size / 32), nil
}

func decodeImage(b []byte) (image.Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 16777216 {
		return nil, fmt.Errorf("invalid image dimensions")
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err == nil {
		return img, nil
	}
	return jpeg.Decode(bytes.NewReader(b))
}

func rgbaBytes(img image.Image) []byte {
	b := img.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			out = append(out, byte(r>>8), byte(g>>8), byte(bl>>8), byte(a>>8))
		}
	}
	return out
}

func resizeImage(req JobRequest) ([]byte, int64, error) {
	if req.Width < 1 || req.Height < 1 || req.Width > 2048 || req.Height > 2048 {
		return nil, 0, fmt.Errorf("invalid resize bounds")
	}
	src, err := decodeImage(req.Input)
	if err != nil {
		return nil, 0, err
	}
	sb := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, req.Width, req.Height))
	for y := 0; y < req.Height; y++ {
		sy := sb.Min.Y + y*sb.Dy()/req.Height
		for x := 0; x < req.Width; x++ {
			sx := sb.Min.X + x*sb.Dx()/req.Width
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), int64(req.Width * req.Height), nil
}

func convertImage(req JobRequest) ([]byte, int64, error) {
	src, err := decodeImage(req.Input)
	if err != nil {
		return nil, 0, err
	}
	var buf bytes.Buffer
	if req.Type == "image-compress-v1" {
		q := req.Quality
		if q == 0 {
			q = 80
		}
		if q < 40 || q > 95 {
			return nil, 0, fmt.Errorf("quality out of range")
		}
		// Verify against decoded pixels, not encoder bytes. Output stays PNG of those pixels
		// after a JPEG round trip so the result is stable for this implementation.
		var jpg bytes.Buffer
		if err := jpeg.Encode(&jpg, src, &jpeg.Options{Quality: q}); err != nil {
			return nil, 0, err
		}
		decoded, err := jpeg.Decode(bytes.NewReader(jpg.Bytes()))
		if err != nil {
			return nil, 0, err
		}
		if err := png.Encode(&buf, decoded); err != nil {
			return nil, 0, err
		}
	} else if err := png.Encode(&buf, src); err != nil {
		return nil, 0, err
	}
	b := src.Bounds()
	return buf.Bytes(), int64(b.Dx() * b.Dy()), nil
}

func batchImages(req JobRequest) ([]byte, int64, error) {
	var items [][]byte
	if err := json.Unmarshal(req.Input, &items); err != nil {
		return nil, 0, err
	}
	if len(items) == 0 || len(items) > 32 {
		return nil, 0, fmt.Errorf("batch size out of range")
	}
	var outs [][]byte
	var units int64
	for _, item := range items {
		one := req
		one.Type = "image-convert-v1"
		one.Input = item
		out, u, err := convertImage(one)
		if err != nil {
			return nil, 0, err
		}
		outs = append(outs, out)
		units += u
	}
	raw, err := json.Marshal(outs)
	return raw, units, err
}

func convertAudio(req JobRequest) ([]byte, int64, error) {
	samples, channels, rate, err := readWAV(req.Input)
	if err != nil {
		return nil, 0, err
	}
	if channels < 1 || channels > 2 {
		return nil, 0, fmt.Errorf("unsupported channel count")
	}
	mono := make([]int16, len(samples)/channels)
	for i := range mono {
		if channels == 1 {
			mono[i] = samples[i]
			continue
		}
		mono[i] = int16((int32(samples[i*2]) + int32(samples[i*2+1])) / 2)
	}
	out := writeWAV(mono, 1, rate)
	return out, int64(len(mono)), nil
}

func analyzeAudio(req JobRequest) ([]byte, int64, error) {
	samples, channels, rate, err := readWAV(req.Input)
	if err != nil {
		return nil, 0, err
	}
	var peak int32
	var sum int64
	for _, s := range samples {
		v := int32(s)
		if v < 0 {
			v = -v
		}
		if v > peak {
			peak = v
		}
		sum += int64(v)
	}
	mean := int64(0)
	if len(samples) > 0 {
		mean = sum / int64(len(samples))
	}
	report := fmt.Sprintf("channels=%d rate=%d frames=%d peak=%d meanabs=%d", channels, rate, len(samples)/max(channels, 1), peak, mean)
	return []byte(report), int64(len(samples)), nil
}

func readWAV(b []byte) ([]int16, int, int, error) {
	if len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, 0, 0, fmt.Errorf("expected PCM WAV")
	}
	channels := int(binary.LittleEndian.Uint16(b[22:24]))
	rate := int(binary.LittleEndian.Uint32(b[24:28]))
	bits := int(binary.LittleEndian.Uint16(b[34:36]))
	if bits != 16 || channels < 1 {
		return nil, 0, 0, fmt.Errorf("only 16-bit PCM is supported")
	}
	data := b[44:]
	if len(data)%2 != 0 {
		return nil, 0, 0, fmt.Errorf("truncated wav")
	}
	samples := make([]int16, len(data)/2)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2:]))
	}
	return samples, channels, rate, nil
}

func writeWAV(samples []int16, channels, rate int) []byte {
	dataLen := len(samples) * 2
	out := make([]byte, 44+dataLen)
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], uint32(36+dataLen))
	copy(out[8:12], "WAVE")
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16)
	binary.LittleEndian.PutUint16(out[20:22], 1)
	binary.LittleEndian.PutUint16(out[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(out[24:28], uint32(rate))
	binary.LittleEndian.PutUint32(out[28:32], uint32(rate*channels*2))
	binary.LittleEndian.PutUint16(out[32:34], uint16(channels*2))
	binary.LittleEndian.PutUint16(out[34:36], 16)
	copy(out[36:40], "data")
	binary.LittleEndian.PutUint32(out[40:44], uint32(dataLen))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(out[44+i*2:], uint16(s))
	}
	return out
}

func multiplyMatrix(req JobRequest) ([]byte, int64, error) {
	var in struct {
		N int     `json:"n"`
		A []int32 `json:"a"`
		B []int32 `json:"b"`
	}
	if err := json.Unmarshal(req.Input, &in); err != nil {
		return nil, 0, err
	}
	if in.N < 1 || in.N > 64 || len(in.A) != in.N*in.N || len(in.B) != in.N*in.N {
		return nil, 0, fmt.Errorf("invalid matrix")
	}
	out := make([]int32, in.N*in.N)
	for i := 0; i < in.N; i++ {
		for j := 0; j < in.N; j++ {
			var sum int64
			for k := 0; k < in.N; k++ {
				sum += int64(in.A[i*in.N+k]) * int64(in.B[k*in.N+j])
			}
			if sum > math.MaxInt32 || sum < math.MinInt32 {
				return nil, 0, fmt.Errorf("matrix overflow")
			}
			out[i*in.N+j] = int32(sum)
		}
	}
	raw, err := json.Marshal(out)
	return raw, int64(in.N * in.N * in.N), err
}

func monteCarlo(req JobRequest) ([]byte, int64, error) {
	n := req.Samples
	if n < 100 || n > 2000000 {
		return nil, 0, fmt.Errorf("sample count out of range")
	}
	chunks := req.Chunks
	if chunks <= 0 {
		chunks = 1
	}
	if req.Chunk < 0 || req.Chunk >= chunks {
		return nil, 0, fmt.Errorf("invalid chunk")
	}
	start := n * req.Chunk / chunks
	end := n * (req.Chunk + 1) / chunks
	var hits uint64
	state := req.Seed + uint64(req.Chunk+1)*0x9e3779b97f4a7c15
	if state == 0 {
		state = 1
	}
	for i := start; i < end; i++ {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		x := float64(state>>11) / float64(1<<53)
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		y := float64(state>>11) / float64(1<<53)
		if x*x+y*y <= 1 {
			hits++
		}
	}
	raw, _ := json.Marshal(map[string]uint64{"hits": hits, "samples": uint64(end - start)})
	return raw, int64(end - start), nil
}

func solidPNG(w, h int, c color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
