package grpc

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	dcachev1 "github.com/utkarsh/local-dcache/proto/dcachev1"
)

type Client struct {
	conn *grpc.ClientConn
	cli  dcachev1.CacheServiceClient
}

func Dial(addr string) (*Client, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, cli: dcachev1.NewCacheServiceClient(conn)}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) Get(ctx context.Context, key string) ([]byte, bool, error) {
	resp, err := c.cli.Get(ctx, &dcachev1.Key{Key: key})
	if err != nil {
		return nil, false, err
	}
	return resp.Value, resp.Found, nil
}

func (c *Client) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	var ttlMs int64
	if ttl > 0 {
		ttlMs = int64(ttl / time.Millisecond)
	}
	_, err := c.cli.Set(ctx, &dcachev1.KeyValue{Key: key, Value: value, TtlMs: ttlMs})
	return err
}

func (c *Client) Delete(ctx context.Context, key string) error {
	_, err := c.cli.Delete(ctx, &dcachev1.Key{Key: key})
	return err
}

func (c *Client) Heartbeat(ctx context.Context, id, addr string) error {
	_, err := c.cli.Heartbeat(ctx, &dcachev1.NodeInfo{Id: id, Address: addr})
	return err
}

func (c *Client) Replicate(ctx context.Context, items []dcachev1.KeyValue) error {
	// convert to []*dcachev1.KeyValue as required by proto-generated API
	ptrs := make([]*dcachev1.KeyValue, 0, len(items))
	for i := range items {
		kv := items[i]
		// create a new variable to take address to avoid aliasing
		kvCopy := dcachev1.KeyValue{Key: kv.Key, Value: kv.Value, TtlMs: kv.TtlMs}
		ptrs = append(ptrs, &kvCopy)
	}
	_, err := c.cli.Replicate(ctx, &dcachev1.ReplicateBatch{Items: ptrs})
	return err
}
