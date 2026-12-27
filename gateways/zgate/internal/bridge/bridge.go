// Package bridge translates OpenAI Chat Completions into Anthropic Messages or
// OpenAI Responses and back. It is the Go 正本 (tools/protocol_bridge.js was the
// original port source and is now retired, no longer shipped).
//
// Two paths: when Options.Stream && Options.OnChunk != nil, forwardStream pushes
// upstream SSE deltas to the client token-by-token (Accept: text/event-stream).
// Otherwise postJSON collects one upstream response; if the caller asked for a
// streaming chat envelope, sseOf synthesises a single-chunk SSE reply. The
// streaming path is what every bridge hop in the router uses; the non-streaming
// branch is the deterministic small-translation fallback.
package bridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// maxUpstreamTokens 是桥接上游接受的 max_tokens 上限（Anthropic Messages 约定）。
const maxUpstreamTokens = 65536

// DefaultTimeout bounds one upstream bridge call when Options.Timeout is 0.
// A negative Options.Timeout disables this ceiling and leaves the deadline to
// the inbound request context (chainBudget / client disconnect).
const DefaultTimeout = 120 * time.Second

// DefaultIdle 是流式桥接的「空闲上限」：上游连上后若连续这么久一个字节都没发，
// 就主动断开并返回 504，而不是干等到 DefaultTimeout。
//
// 为什么需要它：七牛的 Conatus 是聚合端点，实测会接受连接后完全静默，
// 唯一的兜底是 120 秒总超时 —— 用户端表现为「2 分钟没响应」。
// 桥接模型的正常首字实测在 0.5–1.8s，30 秒有十几倍余量；
// 只有真正僵死的上游才会触发。
const DefaultIdle = 30 * time.Second

// DefaultIdleNonStream 是非流式桥接调用的空闲上限。非流式上游是「整段生成完才吐
// 一个字节」，用 30 秒判静默会把生成超过 30 秒的正常回答误判成 upstream silent 504
// （2026-11-06 实测 Claude-Haiku-5.5 走非流式时，长回答必挂在这一步）。
// 这里放宽到与总超时同量级，让 DefaultTimeout 当唯一硬闸。
const DefaultIdleNonStream = DefaultTimeout

// Options describes one bridged call.
type Options struct {
	Protocol      string // messages | responses
	Base          string
	Key           string
	Body          []byte
	UpstreamModel string
	DisplayModel  string
	// Timeout 是桥接调用的总超时：0 = DefaultTimeout（120s）；负数 = 不设总超时，
	// 交给 Ctx（链预算 / 客户端断开）与流式 Idle 看门狗兜底（2026-12-27：QW 尾跳
	// 大上下文等响应头会超过 120s，硬闸会把它误杀成 context deadline exceeded）。
	Timeout time.Duration
	// Ctx is the inbound request context; cancellation stops the upstream
	// call instead of pinning a connection after the client has gone away.
	Ctx context.Context
	// Stream 为 true 时，上行（客户端）请求了 SSE 流式；桥接器把上游的流式响应
	// 逐 delta 转成 chat SSE 经 OnChunk 推给客户端，首字不再等到整段生成完才出现。
	// OnChunk 为空（非流式调用方）时退化为原行为：整段合成一个 chunk（与旧版一致）。
	Stream  bool
	OnChunk func([]byte) error
	// Idle 是流式路径的空闲上限（0 = DefaultIdle）。上游连续这么久没有任何字节
	// 到达就断开并返回 504，把「上游僵死」变成可判定的错误。
	Idle time.Duration
}

// Result is what the router writes back.
type Result struct {
	Status      int
	ContentType string
	Body        []byte
}

// Forward performs the upstream call and returns the chat-format response.
func Forward(client *http.Client, opts Options) Result {
	var payload any
	var headers map[string]string
	var url string
	switch opts.Protocol {
	case "messages":
		payload = chatToAnthropic(opts.Body, opts.UpstreamModel, opts.Stream)
		headers = map[string]string{
			"content-type":       "application/json",
			"user-agent":         "opencode-cli/1.0",
			"x-opencode-session": "unified-bridge",
			"x-api-key":          opts.Key,
			"anthropic-version":  "2023-06-01",
		}
		url = strings.TrimRight(opts.Base, "/") + "/messages"
	case "responses":
		payload = chatToResponses(opts.Body, opts.UpstreamModel, opts.Stream)
		headers = map[string]string{
			"content-type":       "application/json",
			"user-agent":         "opencode-cli/1.0",
			"x-opencode-session": "unified-bridge",
			"authorization":      "Bearer " + opts.Key,
		}
		url = strings.TrimRight(opts.Base, "/") + "/responses"
	default:
		return jsonResult(500, errorBody("unknown bridge protocol: "+opts.Protocol, "proxy_error"))
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	parent := opts.Ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx := parent
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(parent, timeout)
		defer cancel()
	}

	// 流式上行：把上游的流式响应逐 delta 经 OnChunk 推给客户端，首字不再等整段。
	// 与旧版的区别：上游也按 stream=true 请求，桥接器边收边发，而不是收完再合成一个 chunk。
	if opts.Stream && opts.OnChunk != nil {
		return forwardStream(ctx, client, opts, url, headers, payload)
	}

	status, raw := postJSON(ctx, client, url, headers, payload)
	if status < 200 || status >= 300 {
		msg := upstreamMessage(raw, status)
		// Keep the upstream status: a 4xx is a client/credential problem that
		// must not be retried across every hop, and callers need the real code.
		return jsonResult(status, errorBody("bridge upstream error: "+msg, "upstream_error"))
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return jsonResult(502, errorBody("bridge upstream returned non-JSON: "+truncate(string(raw), 300), "upstream_error"))
	}
	var chat map[string]any
	if opts.Protocol == "messages" {
		chat = anthropicToChat(data, opts.DisplayModel)
	} else {
		chat = responsesToChat(data, opts.DisplayModel)
	}
	// 这里过去把 opts.Body 整份再 Unmarshal 一遍只为读 stream；调用方
	// （routeAlias / routeFallback）传进来的 opts.Stream 就是同一个字段
	// 的解析结果，直接复用，省掉一次全量 JSON 解析。
	if opts.Stream {
		return Result{Status: 200, ContentType: "text/event-stream; charset=utf-8", Body: sseOf(chat)}
	}
	return jsonResult(200, chat)
}

func postJSON(ctx context.Context, client *http.Client, url string, headers map[string]string, payload any) (int, []byte) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 502, []byte(err.Error())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 502, []byte(err.Error())
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 502, []byte(err.Error())
	}
	defer resp.Body.Close()
	// 非流式同样要防「连上但不说话」：否则 Conatus 这类僵死上游会干等满总超时。
	ir := newIdleReader(resp.Body, DefaultIdleNonStream)
	defer ir.stop()
	raw, err := io.ReadAll(ir)
	if err != nil {
		if ir.timedOut() {
			return 504, []byte("upstream silent for " + DefaultIdle.String())
		}
		return 502, []byte(err.Error())
	}
	return resp.StatusCode, raw
}

func upstreamMessage(raw []byte, status int) string {
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err == nil {
		if e, ok := obj["error"].(map[string]any); ok {
			if m, ok := e["message"].(string); ok && m != "" {
				return m
			}
		}
		if m, ok := obj["message"].(string); ok && m != "" {
			return m
		}
	}
	if text := strings.TrimSpace(string(raw)); text != "" {
		return truncate(text, 500)
	}
	return fmt.Sprintf("upstream HTTP %d", status)
}

// forwardStream 把上游的流式响应逐 delta 转成 chat SSE 经 OnChunk 推给客户端。
// 上游按 stream=true 请求；收到第一个 content delta 即转发，首字不再等整段生成完。
// 上游返回 4xx/5xx（或连接错误）时退回标准 Result，让路由按原逻辑回落 / 报真实状态码。
func forwardStream(ctx context.Context, client *http.Client, opts Options, url string, headers map[string]string, payload any) Result {
	body, err := json.Marshal(payload)
	if err != nil {
		return jsonResult(502, errorBody("bridge request build failed: "+err.Error(), "proxy_error"))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return jsonResult(502, errorBody("bridge request build failed: "+err.Error(), "proxy_error"))
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	// 关键：声明接受 SSE，让上游按事件流返回（Anthropic / OpenAI responses 都认）。
	req.Header.Set("Accept", "text/event-stream")
	resp, err := client.Do(req)
	if err != nil {
		return jsonResult(502, errorBody("bridge upstream error: "+err.Error(), "upstream_error"))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		msg := upstreamMessage(raw, resp.StatusCode)
		return jsonResult(resp.StatusCode, errorBody("bridge upstream error: "+msg, "upstream_error"))
	}

	// 空闲看门狗：上游连上后一直不发字节时，主动断开，让 Read 返回错误。
	idle := opts.Idle
	if idle <= 0 {
		idle = DefaultIdle
	}
	ir := newIdleReader(resp.Body, idle)
	defer ir.stop()

	writeChunk := func(delta map[string]any, finish any) error {
		chunk := map[string]any{
			"id":      "chatcmpl-" + longID(),
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   opts.DisplayModel,
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
		}
		line, _ := json.Marshal(chunk)
		out := append([]byte("data: "), line...)
		out = append(out, '\n', '\n')
		return opts.OnChunk(out)
	}

	// 首块 role 延迟到「真有数据要发」时才写：否则上游僵死时我们已经落了 SSE 头，
	// 既回不了真实错误码、也没法让路由回落。emitted 记录是否已经动过客户端。
	emitted := false
	emit := func(delta map[string]any, finish any) error {
		if !emitted {
			emitted = true
			if err := writeChunk(map[string]any{"role": "assistant"}, nil); err != nil {
				return err
			}
		}
		return writeChunk(delta, finish)
	}

	var sawTool bool
	var streamErr error
	if opts.Protocol == "responses" {
		sawTool, streamErr = streamResponses(ir, emit)
	} else {
		sawTool, streamErr = streamAnthropic(ir, emit)
	}
	if streamErr != nil {
		if !emitted {
			// 一个字节都没转出去：干净地返回错误码，路由可以正常回落/报错。
			if ir.timedOut() {
				return jsonResult(504, errorBody(
					fmt.Sprintf("bridge upstream silent for %s: %s", idle, opts.UpstreamModel),
					"upstream_timeout"))
			}
			return jsonResult(502, errorBody("bridge upstream error: "+streamErr.Error(), "upstream_error"))
		}
		// 已经流出去一部分：只能在流里报错并收尾（SSE 头已发，改不了状态码）。
		_ = emit(map[string]any{"content": "\n[bridge stream error: " + streamErr.Error() + "]"}, "stop")
		_ = opts.OnChunk([]byte("data: [DONE]\n\n"))
		return Result{Status: 200}
	}
	// 收尾：空 delta + finish_reason，再发 [DONE]。有工具调用时必须是 tool_calls，
	// 否则客户端会把这一轮当成「已说完、没有动作」而不是去执行工具。
	finish := "stop"
	if sawTool {
		finish = "tool_calls"
	}
	if err := emit(map[string]any{}, finish); err != nil {
		return Result{Status: 200}
	}
	_ = opts.OnChunk([]byte("data: [DONE]\n\n"))
	return Result{Status: 200}
}

// idleReader 在连续 idle 时长没有任何字节到达时关闭底层连接。
// 用于把「上游接受了连接但永远不说话」变成一次可判定的读错误。
//
// 并发口径：Read 的 timer.Reset 与看门狗回调共用 ir.mu。看门狗触发时按
// 「距上一个字节是否已空满 idle」判定，而不是无条件判超时 —— 字节在窗口
// 边缘到达时（Reset 与触发在同一线竞争交错）不算超时，按剩余窗口重排。
// 旧实现两边无锁，这种边界字节会被误判成 504 静默，让链路白付一次 5min 冷却。
type idleReader struct {
	r       io.Reader
	rc      io.ReadCloser
	d       time.Duration
	timer   *time.Timer
	mu      sync.Mutex
	last    time.Time // 最后一个字节到达（Read 返回 n>0）的时刻
	tripped bool
	stopped bool
}

func newIdleReader(rc io.ReadCloser, d time.Duration) *idleReader {
	ir := &idleReader{r: rc, rc: rc, d: d, last: time.Now()}
	ir.timer = time.AfterFunc(d, ir.watchdog)
	return ir
}

// watchdog 是空闲看门狗：只在确实空满 idle 窗口时关流。
func (ir *idleReader) watchdog() {
	ir.mu.Lock()
	if ir.stopped {
		ir.mu.Unlock()
		return
	}
	remaining := ir.d - time.Since(ir.last)
	if remaining > 0 {
		// 窗口边缘来过字节：不算超时。必须重排，否则这条流再没有人排看门狗，
		// 真僵死时要拖到外层总超时才断。
		ir.timer.Reset(remaining)
		ir.mu.Unlock()
		return
	}
	ir.tripped = true
	ir.mu.Unlock()
	_ = ir.rc.Close()
}

func (ir *idleReader) Read(p []byte) (int, error) {
	n, err := ir.r.Read(p)
	if n > 0 {
		now := time.Now()
		ir.mu.Lock()
		ir.last = now
		if !ir.tripped && !ir.stopped {
			ir.timer.Reset(ir.d)
		}
		ir.mu.Unlock()
	}
	return n, err
}

func (ir *idleReader) stop() {
	ir.mu.Lock()
	ir.stopped = true
	ir.mu.Unlock()
	ir.timer.Stop()
}

func (ir *idleReader) timedOut() bool {
	ir.mu.Lock()
	defer ir.mu.Unlock()
	return ir.tripped
}

// streamAnthropic 解析 Anthropic Messages 的 SSE 流，把 text/thinking/tool_use
// 三种增量都翻译成 chat SSE。返回本轮是否出现过工具调用（决定 finish_reason）。
func streamAnthropic(r io.Reader, emit func(map[string]any, any) error) (bool, error) {
	sc := bufio.NewScanner(r)
	// 初始缓冲给小的：Scanner 行超长会自动翻倍到 8MB 上限，急切占 1MB 只浪费。
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	var ev string
	sawTool := false
	toolIndex := -1
	// Anthropic 的 content block index -> chat tool_calls 的连续序号
	toolOf := map[int]int{}
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			// 一个 event 以空行结束；data 多行时这里只取最后一段，够用（单行 JSON）。
			ev = ""
			continue
		}
		if strings.HasPrefix(line, "event:") {
			ev = strings.TrimSpace(line[len("event:"):])
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(line[len("data:"):])
		if data == "[DONE]" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(data), &obj); err != nil {
			continue
		}
		kind, _ := obj["type"].(string)
		if kind == "" {
			kind = ev
		}
		switch kind {
		case "content_block_start":
			block, _ := obj["content_block"].(map[string]any)
			if block == nil {
				continue
			}
			if bt, _ := block["type"].(string); bt == "tool_use" {
				toolIndex++
				toolOf[toInt(obj["index"])] = toolIndex
				sawTool = true
				id, _ := block["id"].(string)
				if id == "" {
					id = "call_" + shortID()
				}
				name, _ := block["name"].(string)
				if name == "" {
					name = "tool"
				}
				if err := emit(map[string]any{"tool_calls": []any{map[string]any{
					"index":    toolIndex,
					"id":       id,
					"type":     "function",
					"function": map[string]any{"name": name, "arguments": ""},
				}}}, nil); err != nil {
					return sawTool, err
				}
			}
		case "content_block_delta":
			delta, _ := obj["delta"].(map[string]any)
			if delta == nil {
				continue
			}
			switch delta["type"] {
			case "text_delta":
				if t, _ := delta["text"].(string); t != "" {
					if err := emit(map[string]any{"content": t}, nil); err != nil {
						return sawTool, err
					}
				}
			case "thinking_delta":
				if t, _ := delta["thinking"].(string); t != "" {
					if err := emit(map[string]any{"reasoning_content": t}, nil); err != nil {
						return sawTool, err
					}
				}
			case "input_json_delta":
				partial, _ := delta["partial_json"].(string)
				if partial == "" {
					continue
				}
				idx, ok := toolOf[toInt(obj["index"])]
				if !ok {
					continue
				}
				if err := emit(map[string]any{"tool_calls": []any{map[string]any{
					"index":    idx,
					"function": map[string]any{"arguments": partial},
				}}}, nil); err != nil {
					return sawTool, err
				}
			}
		}
	}
	return sawTool, sc.Err()
}

// streamResponses 解析 OpenAI Responses 的 SSE 流：正文增量 + function_call 增量
// 都翻译成 chat SSE。返回本轮是否出现过工具调用（决定 finish_reason）。
func streamResponses(r io.Reader, emit func(map[string]any, any) error) (bool, error) {
	sc := bufio.NewScanner(r)
	// 同 streamAnthropic：初始缓冲给小的，Scanner 按需翻倍到 8MB 上限。
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	sawTool := false
	toolIndex := -1
	// item id / call_id -> chat tool_calls 的连续序号
	toolOf := map[string]int{}
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(line[len("data:"):])
		if data == "[DONE]" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(data), &obj); err != nil {
			continue
		}
		switch typ, _ := obj["type"].(string); typ {
		case "response.output_text.delta":
			if delta, _ := obj["delta"].(string); delta != "" {
				if err := emit(map[string]any{"content": delta}, nil); err != nil {
					return sawTool, err
				}
			}
		case "response.output_item.added":
			item, _ := obj["item"].(map[string]any)
			if item == nil {
				continue
			}
			if it, _ := item["type"].(string); it != "function_call" {
				continue
			}
			toolIndex++
			id, _ := item["call_id"].(string)
			if id == "" {
				id, _ = item["id"].(string)
			}
			if id == "" {
				id = "call_" + shortID()
			}
			name, _ := item["name"].(string)
			if name == "" {
				name = "tool"
			}
			if key, _ := item["id"].(string); key != "" {
				toolOf[key] = toolIndex
			}
			if key, _ := item["call_id"].(string); key != "" {
				toolOf[key] = toolIndex
			}
			sawTool = true
			if err := emit(map[string]any{"tool_calls": []any{map[string]any{
				"index":    toolIndex,
				"id":       id,
				"type":     "function",
				"function": map[string]any{"name": name, "arguments": ""},
			}}}, nil); err != nil {
				return sawTool, err
			}
		case "response.function_call_arguments.delta":
			partial, _ := obj["delta"].(string)
			if partial == "" {
				continue
			}
			idx, ok := toolOf[toString(obj["item_id"])]
			if !ok {
				continue
			}
			if err := emit(map[string]any{"tool_calls": []any{map[string]any{
				"index":    idx,
				"function": map[string]any{"arguments": partial},
			}}}, nil); err != nil {
				return sawTool, err
			}
		}
	}
	return sawTool, sc.Err()
}

func toString(v any) string {
	s, _ := v.(string)
	return s
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	// Count characters, not bytes: cutting a multi-byte rune in half produces
	// invalid UTF-8 in the error text returned to the client.
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func jsonResult(status int, payload any) Result {
	body, _ := json.Marshal(payload)
	return Result{Status: status, ContentType: "application/json; charset=utf-8", Body: body}
}

func errorBody(message, kind string) map[string]any {
	return map[string]any{"error": map[string]any{"message": message, "type": kind}}
}

// sseOf renders the chat SSE ZCode expects from a non-streaming chat response.
func sseOf(chat map[string]any) []byte {
	var buf bytes.Buffer
	id, _ := chat["id"].(string)
	model, _ := chat["model"].(string)
	created := chat["created"]
	base := map[string]any{"id": id, "object": "chat.completion.chunk", "created": created, "model": model}

	send := func(delta map[string]any, finish any) {
		chunk := map[string]any{
			"id":      base["id"],
			"object":  base["object"],
			"created": base["created"],
			"model":   base["model"],
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
		}
		line, _ := json.Marshal(chunk)
		buf.WriteString("data: ")
		buf.Write(line)
		buf.WriteString("\n\n")
	}

	send(map[string]any{"role": "assistant"}, nil)
	choices, _ := chat["choices"].([]any)
	var message map[string]any
	var finish any
	if len(choices) > 0 {
		if c, ok := choices[0].(map[string]any); ok {
			message, _ = c["message"].(map[string]any)
			finish = c["finish_reason"]
		}
	}
	if message != nil {
		if v, ok := message["reasoning_content"]; ok && v != "" {
			send(map[string]any{"reasoning_content": v}, nil)
		}
		if v, ok := message["content"]; ok && v != "" {
			send(map[string]any{"content": v}, nil)
		}
		if calls, ok := message["tool_calls"].([]any); ok {
			for i, call := range calls {
				entry := map[string]any{"index": float64(i)}
				if m, ok := call.(map[string]any); ok {
					for k, v := range m {
						entry[k] = v
					}
				}
				send(map[string]any{"tool_calls": []any{entry}}, nil)
			}
		}
	}
	send(map[string]any{}, finish)
	buf.WriteString("data: [DONE]\n\n")
	return buf.Bytes()
}

// ---------------------------------------------------------------- request side

func textOf(content any) string {
	switch v := content.(type) {
	case string:
		return v
	case []any:
		var b strings.Builder
		for _, part := range v {
			switch p := part.(type) {
			case string:
				b.WriteString(p)
			case map[string]any:
				if s, ok := p["text"].(string); ok {
					b.WriteString(s)
				} else if s, ok := p["content"].(string); ok {
					b.WriteString(s)
				}
			}
		}
		return b.String()
	}
	return ""
}

func safeJSON(v any) any {
	switch x := v.(type) {
	case nil:
		return map[string]any{}
	case string:
		var out any
		if err := json.Unmarshal([]byte(x), &out); err == nil {
			return out
		}
		return map[string]any{"value": x}
	case map[string]any:
		return x
	default:
		return map[string]any{"value": x}
	}
}

// chatParts 是桥接请求侧真正需要的三块：messages、tools 和顶层其它字段。
// 过去 messagesOf / toolsOf / rawMap 各自把同一个 body 完整 Unmarshal 一遍，
// 一条长对话（几万 token 上下文）在 chatToAnthropic 里要被解析三次；
// 现在一次解完，两个方向的桥接函数共用。
type chatParts struct {
	Messages []any
	Tools    []any
	Raw      map[string]any
}

func parseChatParts(body []byte) chatParts {
	var raw map[string]any
	_ = json.Unmarshal(body, &raw)
	if raw == nil {
		return chatParts{}
	}
	parts := chatParts{Raw: raw}
	if v, ok := raw["messages"].([]any); ok {
		parts.Messages = v
	}
	if v, ok := raw["tools"].([]any); ok {
		parts.Tools = v
	}
	return parts
}

func toInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	}
	return 0
}

func toolFunction(tool any) map[string]any {
	if m, ok := tool.(map[string]any); ok {
		if fn, ok := m["function"].(map[string]any); ok {
			return fn
		}
	}
	return map[string]any{}
}

func chatToAnthropic(body []byte, model string, stream bool) map[string]any {
	parts := parseChatParts(body)
	systemParts := []string{}
	messages := []any{}
	for _, raw := range parts.Messages {
		msg, _ := raw.(map[string]any)
		if msg == nil {
			continue
		}
		role, _ := msg["role"].(string)
		switch role {
		case "system":
			systemParts = append(systemParts, textOf(msg["content"]))
		case "tool":
			id, _ := msg["tool_call_id"].(string)
			messages = append(messages, map[string]any{
				"role": "user",
				"content": []any{map[string]any{
					"type":        "tool_result",
					"tool_use_id": id,
					"content":     textOf(msg["content"]),
				}},
			})
		case "assistant":
			blocks := []any{}
			if text := textOf(msg["content"]); text != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": text})
			}
			if calls, ok := msg["tool_calls"].([]any); ok {
				for _, c := range calls {
					call, _ := c.(map[string]any)
					if call == nil {
						continue
					}
					id, _ := call["id"].(string)
					if id == "" {
						id = "call_" + shortID()
					}
					fn, _ := call["function"].(map[string]any)
					name, _ := fn["name"].(string)
					if name == "" {
						name = "tool"
					}
					blocks = append(blocks, map[string]any{
						"type":  "tool_use",
						"id":    id,
						"name":  name,
						"input": safeJSON(fn["arguments"]),
					})
				}
			}
			if len(blocks) == 0 {
				blocks = append(blocks, map[string]any{"type": "text", "text": ""})
			}
			messages = append(messages, map[string]any{"role": "assistant", "content": blocks})
		default:
			messages = append(messages, map[string]any{
				"role":    "user",
				"content": []any{map[string]any{"type": "text", "text": textOf(msg["content"])}},
			})
		}
	}
	if len(messages) == 0 {
		messages = append(messages, map[string]any{
			"role":    "user",
			"content": []any{map[string]any{"type": "text", "text": ""}},
		})
	}

	tools := []any{}
	for _, t := range parts.Tools {
		fn := toolFunction(t)
		name, _ := fn["name"].(string)
		if name == "" {
			name = "tool"
		}
		desc, _ := fn["description"].(string)
		params, ok := fn["parameters"].(map[string]any)
		if !ok {
			params = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		tools = append(tools, map[string]any{
			"name":         name,
			"description":  desc,
			"input_schema": params,
		})
	}

	src := parts.Raw
	maxTokens := toInt(src["max_completion_tokens"])
	if maxTokens == 0 {
		maxTokens = toInt(src["max_tokens"])
	}
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	// 上游对区间有硬校验（千问：`Range of max_tokens should be [1, 65536]`）。
	// ZCode 会按客户端设置发 128000 这类值，不夹住就是硬 400，整条链都过不去。
	if maxTokens > maxUpstreamTokens {
		maxTokens = maxUpstreamTokens
	}
	payload := map[string]any{
		"model":      model,
		"max_tokens": maxTokens,
		"messages":   messages,
		"stream":     stream,
	}
	if filtered := nonEmpty(systemParts); len(filtered) > 0 {
		payload["system"] = strings.Join(filtered, "\n\n")
	}
	if len(tools) > 0 {
		payload["tools"] = tools
	}
	optionalNumber(payload, src, "temperature", "temperature")
	optionalNumber(payload, src, "top_p", "top_p")
	if stop, ok := src["stop"]; ok && stop != nil {
		if arr, ok := stop.([]any); ok {
			if len(arr) > 0 {
				payload["stop_sequences"] = arr
			}
		} else if s, isStr := stop.(string); !isStr || s != "" {
			// The JS version skipped every falsy value; an empty string would
			// become [""] here and can be rejected upstream.
			payload["stop_sequences"] = []any{stop}
		}
	}
	switch tc := src["tool_choice"].(type) {
	case string:
		if tc == "auto" {
			payload["tool_choice"] = map[string]any{"type": "auto"}
		} else if tc == "none" {
			payload["tool_choice"] = map[string]any{"type": "none"}
		}
	case map[string]any:
		if fn, ok := tc["function"].(map[string]any); ok {
			name, _ := fn["name"].(string)
			payload["tool_choice"] = map[string]any{"type": "tool", "name": name}
		}
	}
	// reasoning_effort 是 OpenAI 方言；Anthropic Messages 用 thinking 对象表达同一件事。
	// 不翻译的话，QW 这类只提供 Anthropic 协议的上游会把客户端档位整包丢掉——表现为
	// 「off 关不掉思考、各档也没有梯度」（实测 Qwen-3.8-Flash 的 off 仍吐 286 字符思考）。
	// 只在客户端真的带了档位时介入，没带或空串一律不碰，保持上游默认。
	if srcEffort, ok := src["reasoning_effort"].(string); ok && strings.TrimSpace(srcEffort) != "" {
		switch strings.ToLower(strings.TrimSpace(srcEffort)) {
		case "off", "disabled", "none":
			payload["thinking"] = map[string]any{"type": "disabled"}
		default:
			// Anthropic 要求 budget_tokens >= 1024 且严格小于 max_tokens。max_tokens 装不下
			// 时按一半折算，把档位差异保住（实测 max_tokens=512 的请求若直接不发 thinking，
			// low/high/max 会全部退化成上游默认，看起来像"档位无效"）；折半后仍低于 1024
			// 才整个不发——那种请求本来也留不出思考空间，硬发只会 400 打断整条链。
			if budget := thinkingBudget(srcEffort); budget > 0 {
				if budget >= maxTokens {
					budget = maxTokens / 2
				}
				if budget >= minAnthropicThinkingTokens {
					payload["thinking"] = map[string]any{
						"type":          "enabled",
						"budget_tokens": budget,
					}
				}
			}
		}
	}
	return payload
}

// minAnthropicThinkingTokens 是 Anthropic Messages 对 budget_tokens 的硬下限。
const minAnthropicThinkingTokens = 1024

// thinkingBudget 把 OpenAI 的档位名换算成 Anthropic 的思考预算（token）。
// 认不出的档位返回 0，调用方据此跳过——宁可不发也不发一个上游会 400 的值。
func thinkingBudget(effort string) int {
	switch strings.ToLower(strings.TrimSpace(effort)) {
	case "minimal", "low":
		return 1024
	case "medium":
		return 2048
	case "high":
		return 4096
	case "xhigh":
		return 8192
	case "max":
		return 16000
	}
	return 0
}

func chatToResponses(body []byte, model string, stream bool) map[string]any {
	parts := parseChatParts(body)
	systemParts := []string{}
	input := []any{}
	for _, raw := range parts.Messages {
		msg, _ := raw.(map[string]any)
		if msg == nil {
			continue
		}
		role, _ := msg["role"].(string)
		switch role {
		case "system":
			systemParts = append(systemParts, textOf(msg["content"]))
		case "tool":
			id, _ := msg["tool_call_id"].(string)
			input = append(input, map[string]any{
				"type":    "function_call_output",
				"call_id": id,
				"output":  textOf(msg["content"]),
			})
		case "assistant":
			if text := textOf(msg["content"]); text != "" {
				input = append(input, map[string]any{"role": "assistant", "content": text})
			}
			if calls, ok := msg["tool_calls"].([]any); ok {
				for _, c := range calls {
					call, _ := c.(map[string]any)
					if call == nil {
						continue
					}
					id, _ := call["id"].(string)
					if id == "" {
						id = "call_" + shortID()
					}
					fn, _ := call["function"].(map[string]any)
					name, _ := fn["name"].(string)
					args, _ := fn["arguments"].(string)
					if name == "" {
						name = "tool"
					}
					if args == "" {
						args = "{}"
					}
					input = append(input, map[string]any{
						"type":      "function_call",
						"call_id":   id,
						"name":      name,
						"arguments": args,
					})
				}
			}
		default:
			input = append(input, map[string]any{"role": "user", "content": textOf(msg["content"])})
		}
	}

	tools := []any{}
	for _, t := range parts.Tools {
		fn := toolFunction(t)
		name, _ := fn["name"].(string)
		if name == "" {
			name = "tool"
		}
		desc, _ := fn["description"].(string)
		params, ok := fn["parameters"].(map[string]any)
		if !ok {
			params = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		tools = append(tools, map[string]any{
			"type":        "function",
			"name":        name,
			"description": desc,
			"parameters":  params,
		})
	}

	src := parts.Raw
	payload := map[string]any{"model": model, "input": input, "stream": stream}
	if filtered := nonEmpty(systemParts); len(filtered) > 0 {
		payload["instructions"] = strings.Join(filtered, "\n\n")
	}
	if len(tools) > 0 {
		payload["tools"] = tools
	}
	max := toInt(src["max_completion_tokens"])
	if max == 0 {
		max = toInt(src["max_tokens"])
	}
	if max > 0 {
		payload["max_output_tokens"] = max
	}
	optionalNumber(payload, src, "temperature", "temperature")
	optionalNumber(payload, src, "top_p", "top_p")
	switch tc := src["tool_choice"].(type) {
	case string:
		if tc == "auto" || tc == "none" {
			payload["tool_choice"] = tc
		}
	case map[string]any:
		if fn, ok := tc["function"].(map[string]any); ok {
			name, _ := fn["name"].(string)
			payload["tool_choice"] = map[string]any{"type": "function", "name": name}
		}
	}
	return payload
}

// --------------------------------------------------------------- response side

func anthropicToChat(data map[string]any, model string) map[string]any {
	texts := []string{}
	reasoning := []string{}
	toolCalls := []any{}
	blocks, _ := data["content"].([]any)
	for _, raw := range blocks {
		block, _ := raw.(map[string]any)
		if block == nil {
			continue
		}
		kind, _ := block["type"].(string)
		switch kind {
		case "text":
			s, _ := block["text"].(string)
			texts = append(texts, s)
		case "thinking":
			s, _ := block["thinking"].(string)
			reasoning = append(reasoning, s)
		case "tool_use":
			id, _ := block["id"].(string)
			if id == "" {
				id = "call_" + shortID()
			}
			name, _ := block["name"].(string)
			if name == "" {
				name = "tool"
			}
			input, _ := json.Marshal(safeJSON(block["input"]))
			toolCalls = append(toolCalls, map[string]any{
				"id":   id,
				"type": "function",
				"function": map[string]any{
					"name":      name,
					"arguments": string(input),
				},
			})
		}
	}
	message := map[string]any{"role": "assistant", "content": strings.Join(texts, "")}
	if len(reasoning) > 0 {
		message["reasoning_content"] = strings.Join(reasoning, "")
	}
	if len(toolCalls) > 0 {
		message["tool_calls"] = toolCalls
	}
	stopReason, _ := data["stop_reason"].(string)
	finish := "stop"
	switch {
	case len(toolCalls) > 0:
		finish = "tool_calls"
	case stopReason == "max_tokens":
		finish = "length"
	case stopReason == "tool_use":
		finish = "tool_calls"
	}
	return chatEnvelope(model, message, finish, usageOf(data))
}

func responsesToChat(data map[string]any, model string) map[string]any {
	texts := []string{}
	reasoning := []string{}
	toolCalls := []any{}
	output, _ := data["output"].([]any)
	for _, raw := range output {
		item, _ := raw.(map[string]any)
		if item == nil {
			continue
		}
		kind, _ := item["type"].(string)
		switch kind {
		case "message":
			parts, _ := item["content"].([]any)
			for _, p := range parts {
				part, _ := p.(map[string]any)
				if part == nil {
					continue
				}
				if t, _ := part["type"].(string); t == "output_text" || t == "text" {
					s, _ := part["text"].(string)
					texts = append(texts, s)
				}
			}
		case "function_call":
			id, _ := item["call_id"].(string)
			if id == "" {
				id, _ = item["id"].(string)
			}
			if id == "" {
				id = "call_" + shortID()
			}
			name, _ := item["name"].(string)
			if name == "" {
				name = "tool"
			}
			args, _ := item["arguments"].(string)
			if args == "" {
				args = "{}"
			}
			toolCalls = append(toolCalls, map[string]any{
				"id":       id,
				"type":     "function",
				"function": map[string]any{"name": name, "arguments": args},
			})
		case "reasoning":
			summary, _ := item["summary"].([]any)
			for _, s := range summary {
				part, _ := s.(map[string]any)
				if part == nil {
					continue
				}
				if t, _ := part["text"].(string); t != "" {
					reasoning = append(reasoning, t)
				}
			}
		}
	}
	if len(texts) == 0 {
		if s, ok := data["output_text"].(string); ok {
			texts = append(texts, s)
		}
	}
	message := map[string]any{"role": "assistant", "content": strings.Join(texts, "")}
	if len(reasoning) > 0 {
		message["reasoning_content"] = strings.Join(reasoning, "")
	}
	if len(toolCalls) > 0 {
		message["tool_calls"] = toolCalls
	}
	finish := "stop"
	if len(toolCalls) > 0 {
		finish = "tool_calls"
	} else if status, _ := data["status"].(string); status == "incomplete" {
		finish = "length"
	}
	return chatEnvelope(model, message, finish, usageOf(data))
}

func chatEnvelope(model string, message map[string]any, finish string, usage map[string]any) map[string]any {
	out := map[string]any{
		"id":      "chatcmpl-" + longID(),
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   model,
		"choices": []any{map[string]any{
			"index":         0,
			"message":       message,
			"finish_reason": finish,
		}},
	}
	if usage != nil {
		out["usage"] = usage
	}
	return out
}

func usageOf(data map[string]any) map[string]any {
	usage, ok := data["usage"].(map[string]any)
	if !ok {
		return nil
	}
	in := toInt(usage["input_tokens"])
	out := toInt(usage["output_tokens"])
	return map[string]any{
		"prompt_tokens":     in,
		"completion_tokens": out,
		"total_tokens":      in + out,
	}
}

func optionalNumber(dst, src map[string]any, from, to string) {
	if v, ok := src[from]; ok && v != nil {
		dst[to] = v
	}
}

func nonEmpty(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
