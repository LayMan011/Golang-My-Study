package lessonsgrpc

import (
	"context"
	"fmt"
	"strings"
	"time"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	lessonsservice "github.com/LayMan011/Golang-My-Study/internal/features/lessons/service"
	lessonsv1 "github.com/diekinari/lessons/api/lessonspb/lessons/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const defaultTimeout = 3 * time.Second

type Client struct {
	conn    *grpc.ClientConn
	api     lessonsv1.LessonsServiceClient
	timeout time.Duration
}

var _ lessonsservice.LessonsClient = (*Client)(nil)

func New(address string) (*Client, error) {
	if strings.TrimSpace(address) == "" {
		return nil, fmt.Errorf("lessons address is empty: %w", coreerrors.ErrInvalidArgument)
	}
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create lessons connection: %w", err)
	}
	return &Client{conn: conn, api: lessonsv1.NewLessonsServiceClient(conn), timeout: defaultTimeout}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func invoke[T any](c *Client, ctx context.Context, operation string, call func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, err := call(ctx)
	if err != nil {
		var zero T
		if ctx.Err() != nil {
			return zero, fmt.Errorf("lessons %s: %w", operation, ctx.Err())
		}
		return zero, mapError(operation, err)
	}
	return response, nil
}
