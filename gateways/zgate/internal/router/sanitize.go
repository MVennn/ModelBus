package router

import (
	"bytes"
	"regexp"
)

// controlMarkerRe 匹配上游会被当成控制符的字面量标记：
// <|im_start|>、<|im_end|>、<|begin_of_sentence|>、<|DSML|>、<|tool▁calls|>，
// 以及同样语义的全角写法 <｜...｜>。
//
// 字符类排除了 <> 与换行：标记总是一行内的短片段，放宽到这个程度足够，
// 又不会把普通代码里的尖括号比较式卷进来。
var controlMarkerRe = regexp.MustCompile("<[|｜][^<>\r\n]{1,40}[|｜]>")

// zeroWidthSpace 是插进标记内部的 U+200B。它在终端与编辑器里不可见，
// 但字节层面已经破坏了控制符，上游不会再把它解析成提示词控制段。
const zeroWidthSpace = "\u200b"

// SanitizeControlMarkers 破坏请求体里出现的控制标记字面量，返回新 body 与命中次数。
//
// 为什么需要它：上游把工具调用降级成正文（DSML 标记）时，根因是上下文里已经存在
// 这类字面量 —— 模型读到历史里自己的标记，就继续用同一种写法输出。客户端重试
// 重放的是逐字节相同的 body，降级是确定性的，所以 maxRetries 全部打光也不会变。
// 在网关侧把标记破坏掉，客户端重放同一份原始 body 也会被改写成干净版本，
// 重试才有机会成功。
//
// 只做字节级插入，不解析 JSON、不改结构：JSON 字符串允许裸 UTF-8，
// 插入后 body 仍是合法 JSON。零宽字符让替换对人工查看几乎不可见。
// 幂等：已消毒的标记不再匹配，重复调用不会继续加字符。
func SanitizeControlMarkers(body []byte) ([]byte, int) {
	if len(body) == 0 {
		return body, 0
	}
	idx := controlMarkerRe.FindAllIndex(body, -1)
	if len(idx) == 0 {
		return body, 0
	}
	out := make([]byte, 0, len(body)+len(idx)*len(zeroWidthSpace))
	last := 0
	for _, m := range idx {
		// 插在起始尖括号之后，标记外形基本保留，语义已失效。
		at := m[0] + 1
		out = append(out, body[last:at]...)
		out = append(out, zeroWidthSpace...)
		last = at
	}
	out = append(out, body[last:]...)
	return out, len(idx)
}

// containsControlMarker 供调用方先做一次廉价判断，避免每个请求都跑正则。
func containsControlMarker(body []byte) bool {
	return bytes.Contains(body, []byte("<|")) || bytes.Contains(body, []byte("<｜"))
}
