package cbr

import (
	"github.com/hollyhox-21/bank_system/pkg/closer"
	"resty.dev/v3"
)

type Client struct {
	client *resty.Client
	url    string
}

func New(url string) *Client {
	c := &Client{client: resty.New(), url: url}
	closer.Add(c.Close)
	return c
}

func (c *Client) Close() error {
	return c.client.Close()
}
