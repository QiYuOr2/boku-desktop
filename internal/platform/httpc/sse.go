package httpc

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"strings"
)

const sseMaxLineBytes = 128 << 10

// StreamSSE 建立长连接读取 text/event-stream 事件流，直到 ctx 取消或连接关闭。
// 不设置单次请求总超时（由 ctx 控制生命周期），同时沿用本 Client 的系统代理决策。
func (c *Client) StreamSSE(ctx context.Context, endpoint string, headers map[string]string, onEvent func(event, data string)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	streamClient := &http.Client{Transport: c.StandardClient().Transport}
	resp, err := streamClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("sse stream: HTTP %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), sseMaxLineBytes)
	var eventName string
	var dataLines []string
	flush := func() {
		if eventName == "" && len(dataLines) == 0 {
			return
		}
		if onEvent != nil {
			ev := eventName
			if ev == "" {
				ev = "message"
			}
			onEvent(ev, strings.Join(dataLines, "\n"))
		}
		eventName = ""
		dataLines = dataLines[:0]
	}

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if v, ok := strings.CutPrefix(line, "event:"); ok {
			eventName = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(line, "data:"); ok {
			dataLines = append(dataLines, strings.TrimSpace(v))
		}
	}
	flush()
	return scanner.Err()
}
