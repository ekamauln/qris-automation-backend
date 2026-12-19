package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"qris-automation-backend/internal/platform/crypto"
)

type Client struct {
	httpClient *http.Client
	isProd     bool
}

func NewClient(timeoutSec int, isProd bool) *Client {
	dialer := &net.Dialer{
		Timeout:   time.Duration(timeoutSec) * time.Second,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if isProd {
				host, _, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}
				ips, err := net.LookupIP(host)
				if err != nil {
					return nil, err
				}
				for _, ip := range ips {
					if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
						return nil, fmt.Errorf("blocked SSRF destination ip: %s", ip.String())
					}
				}
			}
			return dialer.DialContext(ctx, network, addr)
		},
		ResponseHeaderTimeout: time.Duration(timeoutSec) * time.Second,
	}

	return &Client{
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   time.Duration(timeoutSec) * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return errors.New("stopped after 3 redirects")
				}
				return nil
			},
		},
		isProd: isProd,
	}
}

func (c *Client) Send(ctx context.Context, targetURL, eventType, secret, payload string) (int, error) {
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return 0, fmt.Errorf("invalid webhook url: %w", err)
	}

	if c.isProd && parsedURL.Scheme != "https" {
		return 0, errors.New("production webhooks must use HTTPS")
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	signature := crypto.ComputeHMACSHA256(payload, secret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewBufferString(payload))
	if err != nil {
		return 0, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Anuku-Webhook-Worker/1.0")
	req.Header.Set("X-Payment-Event", eventType)
	req.Header.Set("X-Payment-Timestamp", timestamp)
	req.Header.Set("X-Payment-Signature", signature)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("non-2xx response from webhook target: %d", resp.StatusCode)
	}

	return resp.StatusCode, nil
}
