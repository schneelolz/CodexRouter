package router

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
)

var errDesktopContextTooLarge = errors.New("页面上下文转换后的正文超过上限")

// decodeUniqueJSONObject 避免重复字段使首次证据检查与上游解释不一致。
func decodeUniqueJSONObject(raw []byte) (map[string]json.RawMessage, bool) {
	d := json.NewDecoder(bytes.NewReader(raw))
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	fields := make(map[string]json.RawMessage)
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, false
		}
		name, ok := token.(string)
		if !ok {
			return nil, false
		}
		if _, duplicate := fields[name]; duplicate {
			return nil, false
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, false
		}
		fields[name] = value
	}
	if token, err := d.Token(); err != nil || token != json.Delim('}') {
		return nil, false
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, false
	}
	return fields, true
}

func desktopContextString(raw json.RawMessage) (string, bool) {
	var value string
	if len(raw) == 0 || raw[0] != '"' || json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	return value, true
}

// desktopPageContextText 只识别实测的无调用关联页面附件，不将普通工具结果降格为用户输入。
func desktopPageContextText(item map[string]json.RawMessage) (string, bool) {
	for name := range item {
		switch name {
		case "type", "namespace", "name", "id", "output", "internal_chat_message_metadata_passthrough":
		default:
			// 包括空值 call_id 与未知扩展在内，都不猜测为页面附件。
			return "", false
		}
	}
	kind, _ := desktopContextString(item["type"])
	namespace, _ := desktopContextString(item["namespace"])
	name, _ := desktopContextString(item["name"])
	if kind != "function_call_output" || namespace != "agent" || !desktopPageContextName(name) {
		return "", false
	}
	if id, exists := item["id"]; exists {
		if value, ok := desktopContextString(id); !ok || value == "" {
			return "", false
		}
	}
	if metadata, exists := item["internal_chat_message_metadata_passthrough"]; exists && string(metadata) != "null" {
		if _, unique := decodeUniqueJSONObject(metadata); !unique {
			return "", false
		}
	}
	return desktopContextString(item["output"])
}

func desktopPageContextName(name string) bool {
	if name == "codex_apps_open_page" {
		return true
	}
	parts, ok := strings.CutPrefix(name, "codex_apps_selected_page_part_")
	if !ok {
		return false
	}
	partText, totalText, ok := strings.Cut(parts, "_of_")
	if !ok {
		return false
	}
	part, partErr := strconv.Atoi(partText)
	total, totalErr := strconv.Atoi(totalText)
	return partErr == nil && totalErr == nil && part > 0 && part <= total &&
		strconv.Itoa(part) == partText && strconv.Itoa(total) == totalText
}

// normalizeDesktopPageContext 将桌面页面附件转换为普通用户上下文；未知格式保留原始字节。
// 真实工具结果、其他输入项及顶层扩展不变，不伪造 call_id 或提升为系统指令。
func normalizeDesktopPageContext(raw []byte) ([]byte, bool, error) {
	fields, ok := decodeUniqueJSONObject(raw)
	if !ok {
		return raw, false, nil
	}
	var input []json.RawMessage
	if json.Unmarshal(fields["input"], &input) != nil {
		return raw, false, nil
	}
	changed := false
	for i, value := range input {
		item, unique := decodeUniqueJSONObject(value)
		if !unique {
			// 不部分重写含歧义对象的输入，保持与首次证据判定一致。
			return raw, false, nil
		}
		text, match := desktopPageContextText(item)
		if !match {
			continue
		}
		// 原 id 属于工具输出项，不沿用为消息 id；文本仍按用户提供的上下文传递。
		message := struct {
			Type     string          `json:"type"`
			Role     string          `json:"role"`
			Metadata json.RawMessage `json:"internal_chat_message_metadata_passthrough,omitempty"`
			Content  []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		}{Type: "message", Role: "user", Metadata: item["internal_chat_message_metadata_passthrough"]}
		message.Content = append(message.Content, struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{Type: "input_text", Text: text})
		encoded, err := encodeDesktopContextJSON(message)
		if err != nil {
			return nil, false, err
		}
		input[i] = encoded
		changed = true
	}
	if !changed {
		return raw, false, nil
	}
	encodedInput, err := encodeDesktopContextJSON(input)
	if err != nil {
		return nil, false, err
	}
	fields["input"] = encodedInput
	out, err := encodeDesktopContextJSON(fields)
	return out, err == nil, err
}

// encodeDesktopContextJSON 不将页面HTML扩成六倍长度，并限制每一层重编码的结果。
func encodeDesktopContextJSON(value any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	out := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	if len(out) > maxEvidenceBody {
		return nil, errDesktopContextTooLarge
	}
	return out, nil
}
