package client

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"time"

	workerpb "github.com/RinatGazizullin/searchive/gen/go/worker/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type GRPCClient struct {
	conn   *grpc.ClientConn
	client workerpb.ContentWorkerServiceClient
}

func NewGRPCClient(addr, token string, insecureMode bool, extraOpts ...grpc.DialOption) (*GRPCClient, error) {
	if addr == "" {
		return nil, errors.New("grpc address is required")
	}
	if token == "" {
		return nil, errors.New("grpc auth token is required")
	}

	opts := make([]grpc.DialOption, 0, len(extraOpts)+2)
	if insecureMode {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})))
	}
	opts = append(opts, grpc.WithUnaryInterceptor(bearerAuthInterceptor(token)))
	opts = append(opts, extraOpts...)

	conn, err := grpc.NewClient(addr, opts...)
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}

	return &GRPCClient{
		conn:   conn,
		client: workerpb.NewContentWorkerServiceClient(conn),
	}, nil
}

func bearerAuthInterceptor(token string) grpc.UnaryClientInterceptor {
	headerValue := "Bearer " + token
	return func(
		ctx context.Context,
		method string,
		req any,
		reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		outCtx := metadata.AppendToOutgoingContext(ctx, "authorization", headerValue)
		return invoker(outCtx, method, req, reply, cc, opts...)
	}
}

func (c *GRPCClient) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *GRPCClient) FetchJob(ctx context.Context, workerID string, waitSeconds int32) (*workerpb.FetchJobResponse, error) {
	return c.client.FetchJob(ctx, &workerpb.FetchJobRequest{
		WorkerId:    workerID,
		WaitSeconds: waitSeconds,
	})
}

func (c *GRPCClient) PublishResult(ctx context.Context, req *workerpb.PublishResultRequest) (*workerpb.PublishResultResponse, error) {
	return c.client.PublishResult(ctx, req)
}

func (c *GRPCClient) PublishResultWithRetry(
	ctx context.Context,
	req *workerpb.PublishResultRequest,
	maxAttempts int,
	initialBackoff time.Duration,
	maxBackoff time.Duration,
) (*workerpb.PublishResultResponse, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if initialBackoff <= 0 {
		initialBackoff = 500 * time.Millisecond
	}
	if maxBackoff < initialBackoff {
		maxBackoff = initialBackoff
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		resp, err := c.client.PublishResult(ctx, req)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !isRetryableGRPCError(err) || attempt+1 == maxAttempts {
			return nil, err
		}

		delay := BackoffDuration(attempt, initialBackoff, maxBackoff)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

	return nil, lastErr
}

func BackoffDuration(attempt int, initial, max time.Duration) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	delay := initial
	for i := 0; i < attempt; i++ {
		if delay >= max/2 {
			return max
		}
		delay *= 2
	}
	if delay > max {
		return max
	}
	return delay
}

func isRetryableGRPCError(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return true
	}
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted, codes.Internal, codes.Unknown:
		return true
	default:
		return false
	}
}
