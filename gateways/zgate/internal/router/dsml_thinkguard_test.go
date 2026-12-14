package router

import (
	"bytes"
	"strings"
	"testing"
)

// 上游把推理连同 </think> 一起写进正文时要扣留，否则用户看到的是半截思考。
func TestDSMLFilterHoldsReasoningLeak(t *testing.T) {
	f := newDSMLFilter("WB:test", testDSMLLogger(t), nil)
	out := f.feed(sseContentEvent("好，执行。</think>版式检查已通过，复述已定稿。"))
	if len(out) != 0 {
		t.Fatalf("命中推理泄漏后应当扣留，实际透传 %q", out)
	}
	if !f.hit || f.leakReason != "reasoning_leak" {
		t.Fatalf("应当标记 reasoning_leak，得到 hit=%v reason=%q", f.hit, f.leakReason)
	}
	if extra := f.feed(sseContentEvent("后续正文")); len(extra) != 0 {
		t.Fatalf("扣留期间不应再透传，得到 %q", extra)
	}
	var buf bytes.Buffer
	f.finish(&buf, nil)
	if !strings.Contains(buf.String(), "推理内容写进了正文") {
		t.Fatalf("503 文案应当说明推理泄漏，得到 %q", buf.String())
	}
}

func TestDSMLFilterKeepsNormalContent(t *testing.T) {
	f := newDSMLFilter("WB:test", testDSMLLogger(t), nil)
	// content 里的换行必须是 JSON 转义（反斜杠 + n）：塞真换行会让这条 SSE 帧在 content 中间断开，
	// 那不是上游的行为，测出来的差异也不是过滤器的差异。
	const text = "## 判定\\n\\n| 项 | 值 |\\n| --- | --- |\\n| 技能 | deep-ptc-clean-code |\\n"
	if got := string(f.feed(sseContentEvent(text))); got != string(sseContentEvent(text)) {
		t.Fatalf("正常正文应当原样透传，得到 %q", got)
	}
	if f.hit {
		t.Fatal("正常正文不应命中")
	}
}

// 原有 DSML 工具调用降级的文案不能被子句改动带跑偏。
func TestDSMLGuardKeepsToolCallMessage(t *testing.T) {
	f := newDSMLFilter("WB:test", testDSMLLogger(t), nil)
	f.feed(sseContentEvent(dsmlPipe + "DSML" + dsmlPipe + "invoke name=\"pwsh\""))
	var buf bytes.Buffer
	f.finish(&buf, nil)
	if !strings.Contains(buf.String(), "DSML 标记") {
		t.Fatalf("DSML 场景文案应当保持原样，得到 %q", buf.String())
	}
	if got := leakMessage(""); !strings.Contains(got, "tool_call") {
		t.Fatalf("未知原因走 DSML 文案，得到 %q", got)
	}
}

// 流末尾残段常不补齐换行分隔，标记落在这一段时同样要拦下。
func TestDSMLFilterCatchesLeakInTail(t *testing.T) {
	f := newDSMLFilter("WB:test", testDSMLLogger(t), nil)
	tail := strings.TrimRight(string(sseContentEvent("好，执行。</think>版式检查已通过")), "\n")
	if got := f.feed([]byte(tail)); len(got) != 0 {
		t.Fatalf("残段不应透传，得到 %q", got)
	}
	var buf bytes.Buffer
	f.finish(&buf, nil)
	if f.leakReason != "reasoning_leak" {
		t.Fatalf("残段命中应标记 reasoning_leak，得到 %q", f.leakReason)
	}
	if !strings.Contains(buf.String(), "推理内容写进了正文") {
		t.Fatalf("残段命中也要出 503 文案，得到 %q", buf.String())
	}
}
