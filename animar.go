package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"time"
)

const (
	ladoSticker = "200"
	fpsSticker  = "40"
	durSticker  = "25"
	calSticker  = "50"
	maxLottie   = 8 << 20
)

func herramienta(n string) (string, error) {
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	if yo, err := os.Executable(); err == nil {
		r := filepath.Join(filepath.Dir(yo), n)
		if i, err := os.Stat(r); err == nil && !i.IsDir() {
			return r, nil
		}
	}
	r, err := exec.LookPath(n)
	if err != nil {
		return "", errors.New(n + " not found")
	}
	return r, nil
}

func correr(ctx context.Context, n string, args ...string) error {
	r, err := herramienta(n)
	if err != nil {
		return err
	}
	if s, err := exec.CommandContext(ctx, r, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w %s", n, err, cortar(unaLinea(string(s)), 120))
	}
	return nil
}

func animar(tgs []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(tgs))
	if err != nil {
		return nil, err
	}
	j, err := io.ReadAll(io.LimitReader(z, maxLottie+1))
	if err != nil {
		return nil, err
	}
	if len(j) > maxLottie {
		return nil, errors.New("file too big")
	}
	d, err := os.MkdirTemp("", "tgs")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(d)
	ent, sal := filepath.Join(d, "a.json"), filepath.Join(d, "a.webp")
	if err = os.WriteFile(ent, j, 0o600); err != nil {
		return nil, err
	}
	ctx, fin := context.WithTimeout(context.Background(), 90*time.Second)
	defer fin()
	if err = correr(ctx, "lottie_to_png", "--width", ladoSticker, "--height", ladoSticker, "--fps", fpsSticker, "--threads", "1", "--output", d, ent); err != nil {
		return nil, err
	}
	l, err := filepath.Glob(filepath.Join(d, "*.png"))
	if err != nil || len(l) == 0 {
		return nil, errors.New("lottie_to_png: no frames")
	}
	slices.Sort(l)
	if err = correr(ctx, "img2webp", slices.Concat([]string{"-lossy", "-d", durSticker, "-q", calSticker}, l, []string{"-o", sal})...); err != nil {
		return nil, err
	}
	return os.ReadFile(sal)
}
