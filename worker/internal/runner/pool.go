package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrPoolClosed     = errors.New("processor pool is closed")
	ErrProcessTimeout = errors.New("processor timed out")
	ErrProcessCrashed = errors.New("processor crashed")
)

type PoolConfig struct {
	BinaryPath     string
	Args           []string
	Env            []string
	Workers        int
	DefaultTimeout time.Duration
	MaxLineBytes   int
	Logger         *slog.Logger
}

type childProcess struct {
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	stdout   *bufio.Reader
	waitDone chan error
	closed   atomic.Bool
}

type workerSlot struct {
	id   int
	proc *childProcess
}

type Pool struct {
	cfg          PoolConfig
	logger       *slog.Logger
	slots        chan *workerSlot
	allSlots     []*workerSlot
	mu           sync.Mutex
	closed       bool
	respawnCount atomic.Int64
}

func NewPool(cfg PoolConfig) (*Pool, error) {
	if cfg.BinaryPath == "" {
		return nil, errors.New("BinaryPath is required")
	}
	if cfg.Workers <= 0 {
		cfg.Workers = 2
	}
	if cfg.DefaultTimeout <= 0 {
		cfg.DefaultTimeout = 4 * time.Minute
	}
	if cfg.MaxLineBytes <= 0 {
		cfg.MaxLineBytes = 4 * 1024 * 1024
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	p := &Pool{
		cfg:      cfg,
		logger:   logger,
		slots:    make(chan *workerSlot, cfg.Workers),
		allSlots: make([]*workerSlot, 0, cfg.Workers),
	}

	for i := 0; i < cfg.Workers; i++ {
		proc, err := p.spawnProcess(i)
		if err != nil {
			_ = p.Close()
			return nil, fmt.Errorf("spawn initial worker %d: %w", i, err)
		}
		slot := &workerSlot{id: i, proc: proc}
		p.allSlots = append(p.allSlots, slot)
		p.slots <- slot
	}

	return p, nil
}

func (p *Pool) RespawnCount() int64 {
	return p.respawnCount.Load()
}

func (p *Pool) Process(ctx context.Context, req Request) (Response, error) {
	slot, err := p.acquireSlot(ctx)
	if err != nil {
		return Response{}, err
	}

	needsRespawn := false
	defer func() {
		if needsRespawn {
			p.respawnSlot(slot)
		}
		p.releaseSlot(slot)
	}()

	if slot.proc == nil || !slot.proc.isAlive() {
		proc, spawnErr := p.spawnProcess(slot.id)
		if spawnErr != nil {
			return Response{}, fmt.Errorf("spawn worker %d: %w", slot.id, spawnErr)
		}
		slot.proc = proc
	}

	jobCtx := ctx
	var cancel context.CancelFunc
	if p.cfg.DefaultTimeout > 0 {
		if deadline, hasDeadline := ctx.Deadline(); !hasDeadline || time.Until(deadline) > p.cfg.DefaultTimeout {
			jobCtx, cancel = context.WithTimeout(ctx, p.cfg.DefaultTimeout)
			defer cancel()
		}
	}

	resp, err := p.roundTrip(jobCtx, slot.proc, req)
	if err != nil {
		needsRespawn = true
		return Response{}, err
	}
	return resp, nil
}

func (p *Pool) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	slots := append([]*workerSlot(nil), p.allSlots...)
	p.mu.Unlock()

	for _, slot := range slots {
		if slot.proc != nil {
			slot.proc.shutdown(2 * time.Second)
		}
	}
	return nil
}

func (p *Pool) acquireSlot(ctx context.Context) (*workerSlot, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, ErrPoolClosed
	}
	p.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case slot := <-p.slots:
		p.mu.Lock()
		closed := p.closed
		p.mu.Unlock()
		if closed {
			p.releaseSlot(slot)
			return nil, ErrPoolClosed
		}
		return slot, nil
	}
}

func (p *Pool) releaseSlot(slot *workerSlot) {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		if slot.proc != nil {
			slot.proc.shutdown(time.Second)
		}
		return
	}
	p.slots <- slot
}

func (p *Pool) respawnSlot(slot *workerSlot) {
	if slot.proc != nil {
		slot.proc.kill()
		slot.proc = nil
	}

	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return
	}

	proc, err := p.spawnProcess(slot.id)
	if err != nil {
		p.logger.Error("failed to respawn processor worker", "worker_slot", slot.id, "error", err)
		return
	}
	slot.proc = proc
	p.respawnCount.Add(1)
	p.logger.Info("respawned processor worker", "worker_slot", slot.id)
}

func (p *Pool) spawnProcess(slotID int) (*childProcess, error) {
	cmd := exec.Command(p.cfg.BinaryPath, p.cfg.Args...)
	if len(p.cfg.Env) > 0 {
		cmd.Env = append(os.Environ(), p.cfg.Env...)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start processor: %w", err)
	}

	cp := &childProcess{
		cmd:      cmd,
		stdin:    stdin,
		stdout:   bufio.NewReaderSize(stdout, 64*1024),
		waitDone: make(chan error, 1),
	}

	go func() {
		scanner := bufio.NewScanner(stderr)
		scanner.Buffer(make([]byte, 0, 16*1024), 256*1024)
		for scanner.Scan() {
			p.logger.Warn("processor stderr", "worker_slot", slotID, "line", scanner.Text())
		}
	}()

	go func() {
		cp.waitDone <- cmd.Wait()
		close(cp.waitDone)
	}()

	return cp, nil
}

func (p *Pool) roundTrip(ctx context.Context, cp *childProcess, req Request) (Response, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return Response{}, fmt.Errorf("marshal request: %w", err)
	}
	payload = append(payload, '\n')

	writeDone := make(chan error, 1)
	go func() {
		_, writeErr := cp.stdin.Write(payload)
		writeDone <- writeErr
	}()

	select {
	case <-ctx.Done():
		cp.kill()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Response{}, fmt.Errorf("%w: %v", ErrProcessTimeout, ctx.Err())
		}
		return Response{}, ctx.Err()
	case writeErr := <-writeDone:
		if writeErr != nil {
			return Response{}, fmt.Errorf("%w: write stdin: %v", ErrProcessCrashed, writeErr)
		}
	}

	type readResult struct {
		line []byte
		err  error
	}
	readDone := make(chan readResult, 1)
	go func() {
		line, readErr := readLineLimited(cp.stdout, p.cfg.MaxLineBytes)
		readDone <- readResult{line: line, err: readErr}
	}()

	select {
	case <-ctx.Done():
		cp.kill()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Response{}, fmt.Errorf("%w: %v", ErrProcessTimeout, ctx.Err())
		}
		return Response{}, ctx.Err()
	case res := <-readDone:
		if res.err != nil {
			return Response{}, fmt.Errorf("%w: read stdout: %v", ErrProcessCrashed, res.err)
		}
		var resp Response
		if err := json.Unmarshal(bytes.TrimSpace(res.line), &resp); err != nil {
			return Response{}, fmt.Errorf("%w: invalid json response: %v", ErrProcessCrashed, err)
		}
		return resp, nil
	}
}

func readLineLimited(r *bufio.Reader, maxBytes int) ([]byte, error) {
	var out []byte
	for {
		chunk, isPrefix, err := r.ReadLine()
		if err != nil {
			return nil, err
		}
		if len(out)+len(chunk) > maxBytes {
			return nil, errors.New("response line exceeds maximum size")
		}
		out = append(out, chunk...)
		if !isPrefix {
			return out, nil
		}
	}
}

func (cp *childProcess) isAlive() bool {
	if cp.closed.Load() {
		return false
	}
	select {
	case <-cp.waitDone:
		return false
	default:
		return true
	}
}

func (cp *childProcess) kill() {
	if !cp.closed.CompareAndSwap(false, true) {
		return
	}
	_ = cp.stdin.Close()
	if cp.cmd.Process != nil {
		_ = cp.cmd.Process.Kill()
	}
	<-cp.waitDone
}

func (cp *childProcess) shutdown(grace time.Duration) {
	if !cp.closed.CompareAndSwap(false, true) {
		return
	}
	_ = cp.stdin.Close()
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-cp.waitDone:
		return
	case <-timer.C:
		if cp.cmd.Process != nil {
			_ = cp.cmd.Process.Kill()
		}
		<-cp.waitDone
	}
}
