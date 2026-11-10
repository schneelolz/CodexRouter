package router

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func syntheticPageContext(name string) string {
	return `{"type":"function_call_output","namespace":"agent","name":"` + name + `","id":"synthetic-context","output":"synthetic 页面 <context>\nsecond line","internal_chat_message_metadata_passthrough":{"create_time":1,"turn_id":"synthetic-turn"}}`
}

func syntheticPageRequest(item string) []byte {
	return []byte(`{"model":"client-model","unknown":{"keep":[1,true,"value"]},"input":[{"type":"additional_tools","role":"developer","tools":[]},` + item + `,{"type":"message","role":"user","content":"synthetic user"}]}`)
}

func TestDesktopPageContextRecognition(t *testing.T) {
	base := syntheticPageContext("codex_apps_open_page")
	cases := []struct {
		name string
		item string
		want bool
	}{
		{"当前页面", base, true},
		{"选中第一段", syntheticPageContext("codex_apps_selected_page_part_1_of_2"), true},
		{"选中末段", syntheticPageContext("codex_apps_selected_page_part_2_of_2"), true},
		{"无可选id", strings.Replace(base, `,"id":"synthetic-context"`, "", 1), true},
		{"无可选元数据", strings.Replace(base, `,"internal_chat_message_metadata_passthrough":{"create_time":1,"turn_id":"synthetic-turn"}`, "", 1), true},
		{"null元数据", strings.Replace(base, `{"create_time":1,"turn_id":"synthetic-turn"}`, `null`, 1), true},
		{"错误元数据", strings.Replace(base, `{"create_time":1,"turn_id":"synthetic-turn"}`, `"invalid"`, 1), false},
		{"重复元数据字段", strings.Replace(base, `{"create_time":1,"turn_id":"synthetic-turn"}`, `{"turn_id":"one","turn_id":"two"}`, 1), false},
		{"空文本", strings.Replace(base, `"synthetic 页面 <context>\nsecond line"`, `""`, 1), true},
		{"未知工具", syntheticPageContext("codex_apps_other_tool"), false},
		{"未知命名空间", strings.Replace(base, `"namespace":"agent"`, `"namespace":"other"`, 1), false},
		{"非工具输出", strings.Replace(base, `"type":"function_call_output"`, `"type":"message"`, 1), false},
		{"真实调用", strings.Replace(base, `"output":`, `"call_id":"synthetic-real-call","output":`, 1), false},
		{"空调用字段", strings.Replace(base, `"output":`, `"call_id":"","output":`, 1), false},
		{"null调用字段", strings.Replace(base, `"output":`, `"call_id":null,"output":`, 1), false},
		{"大小写调用字段", strings.Replace(base, `"output":`, `"Call_ID":"synthetic","output":`, 1), false},
		{"非文本输出", strings.Replace(base, `"synthetic 页面 <context>\nsecond line"`, `[]`, 1), false},
		{"null输出", strings.Replace(base, `"synthetic 页面 <context>\nsecond line"`, `null`, 1), false},
		{"缺输出", `{"type":"function_call_output","namespace":"agent","name":"codex_apps_open_page"}`, false},
		{"未知扩展", strings.Replace(base, `"output":`, `"unexpected":true,"output":`, 1), false},
		{"非法id", strings.Replace(base, `"id":"synthetic-context"`, `"id":null`, 1), false},
		{"零段号", syntheticPageContext("codex_apps_selected_page_part_0_of_2"), false},
		{"段号越界", syntheticPageContext("codex_apps_selected_page_part_3_of_2"), false},
		{"非规范段号", syntheticPageContext("codex_apps_selected_page_part_01_of_2"), false},
		{"非规范总数", syntheticPageContext("codex_apps_selected_page_part_1_of_02"), false},
		{"符号段号", syntheticPageContext("codex_apps_selected_page_part_+1_of_2"), false},
		{"溢出段号", syntheticPageContext("codex_apps_selected_page_part_1_of_999999999999999999999"), false},
		{"名称后缀", syntheticPageContext("codex_apps_selected_page_part_1_of_1_extra"), false},
		{"重复字段", strings.Replace(base, `"name":`, `"name":"different","name":`, 1), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item, unique := decodeUniqueJSONObject([]byte(tc.item))
			_, got := desktopPageContextText(item)
			got = unique && got
			if got != tc.want {
				t.Fatalf("识别=%t, 期望=%t", got, tc.want)
			}
			raw := syntheticPageRequest(tc.item)
			out, changed, err := normalizeDesktopPageContext(raw)
			if err != nil || changed != tc.want {
				t.Fatalf("转换=%t, 期望=%t, err=%v", changed, tc.want, err)
			}
			if !tc.want && !bytes.Equal(out, raw) {
				t.Fatal("未知格式正文被改写")
			}
			if hasFreshInput(raw) != tc.want {
				t.Fatal("页面附件与首次证据判断不一致")
			}
		})
	}
}

func TestDesktopPageContextDoesNotProveUnknownHistory(t *testing.T) {
	page := syntheticPageContext("codex_apps_open_page")
	for name, raw := range map[string]string{
		"只有页面上下文":     `{"input":[` + page + `]}`,
		"响应续接":        `{"previous_response_id":"synthetic-response","input":[` + page + `,{"role":"user"}]}`,
		"会话续接":        `{"conversation":"synthetic-conversation","input":[` + page + `,{"role":"user"}]}`,
		"assistant历史": `{"input":[` + page + `,{"role":"assistant"},{"role":"user"}]}`,
		"真实工具历史":      `{"input":[` + page + `,{"type":"function_call_output","call_id":"synthetic-call"},{"role":"user"}]}`,
		"重复顶层input":   `{"input":[{"role":"assistant"}],"input":[` + page + `,{"role":"user"}]}`,
		"重复顶层续接":      `{"previous_response_id":"synthetic","previous_response_id":null,"input":[` + page + `,{"role":"user"}]}`,
		"重复输入角色":      `{"input":[` + page + `,{"role":"assistant","role":"user"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if hasFreshInput([]byte(raw)) {
				t.Fatal("页面附件放宽了历史来源保护")
			}
		})
	}
}

func TestDesktopPageContextNormalizationPreservesOtherValues(t *testing.T) {
	page := syntheticPageContext("codex_apps_open_page")
	selected := syntheticPageContext("codex_apps_selected_page_part_2_of_2")
	tool := `{"type":"function_call_output","call_id":"synthetic-call","output":"synthetic real output","extension":42}`
	raw := syntheticPageRequest(page + `,` + tool + `,` + selected)
	out, changed, err := normalizeDesktopPageContext(raw)
	if err != nil || !changed {
		t.Fatalf("转换失败: %v", err)
	}
	var before, after map[string]json.RawMessage
	_ = json.Unmarshal(raw, &before)
	_ = json.Unmarshal(out, &after)
	for _, key := range []string{"model", "unknown"} {
		if !bytes.Equal(before[key], after[key]) {
			t.Fatalf("顶层字段 %s 改变", key)
		}
	}
	var items []map[string]json.RawMessage
	_ = json.Unmarshal(after["input"], &items)
	for _, index := range []int{1, 3} {
		item := items[index]
		if string(item["type"]) != `"message"` || string(item["role"]) != `"user"` {
			t.Fatal("页面附件没有转换为用户上下文")
		}
		if len(item) != 4 || !bytes.Equal(item["internal_chat_message_metadata_passthrough"], []byte(`{"create_time":1,"turn_id":"synthetic-turn"}`)) {
			t.Fatal("残留工具身份或输出字段，或已知页面元数据丢失")
		}
		var content []struct{ Type, Text string }
		_ = json.Unmarshal(item["content"], &content)
		if len(content) != 1 || content[0].Type != "input_text" || content[0].Text != "synthetic 页面 <context>\nsecond line" {
			t.Fatal("页面文本改变、丢失或顺序错误")
		}
	}
	toolBytes, _ := json.Marshal(items[2])
	var wantTool map[string]json.RawMessage
	_ = json.Unmarshal([]byte(tool), &wantTool)
	wantBytes, _ := json.Marshal(wantTool)
	if !bytes.Equal(toolBytes, wantBytes) {
		t.Fatal("真实工具结果被改写")
	}
	again, againChanged, err := normalizeDesktopPageContext(out)
	if err != nil || againChanged || !bytes.Equal(again, out) {
		t.Fatal("规范化不幂等")
	}
}

func TestDesktopPageContextMalformedAndOversized(t *testing.T) {
	for _, raw := range []string{`{`, `null`, `[]`, `{"input":"text"}`, `{"input":[null]}`, `{"input":[{}]} trailing`, `{"input":[],"input":[]}`} {
		out, changed, err := normalizeDesktopPageContext([]byte(raw))
		if err != nil || changed || string(out) != raw {
			t.Fatal("不应改写未知格式")
		}
	}
	// HTML不应因无意义转义而膨胀；真正转义膨胀导致的超限仍必须拒绝。
	prefix := `{"input":[{"type":"function_call_output","namespace":"agent","name":"codex_apps_open_page","output":"`
	suffix := `"}]}`
	html := []byte(prefix + strings.Repeat("<", maxEvidenceBody/5) + suffix)
	if out, changed, err := normalizeDesktopPageContext(html); err != nil || !changed || len(out) > len(html)+128 || bytes.Contains(out, []byte(`\u003c`)) {
		t.Fatal("页面HTML被无意义转义放大")
	}
	// U+2028在JSON字符串中会被转义为六字节，12MiB输入可超过16MiB输出。
	raw := []byte(prefix + strings.Repeat("\u2028", maxEvidenceBody/4) + suffix)
	if _, _, err := normalizeDesktopPageContext(raw); err != errDesktopContextTooLarge {
		t.Fatalf("转换后超限没有拒绝: %v", err)
	}
}
