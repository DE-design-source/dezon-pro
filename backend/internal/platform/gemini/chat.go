package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// Vai trò của 1 lượt hội thoại.
const (
	RoleUser  = "user"
	RoleModel = "model"
)

// Kiểu tham số theo tên enum proto (Gemini nhận chắc chắn dạng IN HOA).
const (
	TypeObject  = "OBJECT"
	TypeString  = "STRING"
	TypeInteger = "INTEGER"
	TypeNumber  = "NUMBER"
	TypeBoolean = "BOOLEAN"
	TypeArray   = "ARRAY"
)

const (
	chatMaxOut      = 2048
	chatTemperature = 0.2
)

var toolNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)

// Schema: mô tả tham số của công cụ (tập con OpenAPI mà Gemini nhận).
type Schema struct {
	Type        string             `json:"type"`
	Description string             `json:"description,omitempty"`
	Format      string             `json:"format,omitempty"` // "enum" khi có Enum (kiểu STRING)
	Enum        []string           `json:"enum,omitempty"`
	Properties  map[string]*Schema `json:"properties,omitempty"`
	Required    []string           `json:"required,omitempty"`
	Items       *Schema            `json:"items,omitempty"`
}

// Tool: 1 hàm cho model gọi. Name khớp ^[A-Za-z_][A-Za-z0-9_]{0,63}$.
type Tool struct {
	Name        string
	Description string
	Parameters  *Schema // nil = không có tham số
}

// FunctionCall: 1 lệnh gọi công cụ model yêu cầu.
type FunctionCall struct {
	ID   string // có thể rỗng
	Name string
	Args map[string]any // số là float64
}

// FunctionResult: kết quả 1 công cụ gửi lại model. Response phải ra JSON object; không phải object thì gói tự bọc
// {"result": v}. Chấp nhận *omap.Map (giữ thứ tự khoá).
type FunctionResult struct {
	ID       string
	Name     string
	Response any
}

// Message: 1 lượt của hội thoại.
//   - user: có Text hoặc Results (không được có cả hai).
//   - model: Text (câu trả lời cũ client gửi lên) hoặc lượt nguyên văn Reply.Turn.
type Message struct {
	Role    string
	Text    string
	Results []FunctionResult
	raw     []json.RawMessage // parts nguyên văn của lượt model (giữ thoughtSignature), chỉ Chat / ModelTurn tạo
}

// Usage: số token của 1 lần gọi.
type Usage struct{ In, Out, Thinking, Total int }

// Reply: kết quả 1 lượt Chat.
type Reply struct {
	Text         string         // chữ (bỏ part thought), đã trim
	Calls        []FunctionCall // rỗng = model đã trả lời xong
	Turn         Message        // lượt model nguyên văn: nối vào history trước Message{Role: RoleUser, Results: ...}
	Usage        Usage
	FinishReason string
}

// ChatOptions: tuỳ chọn của 1 lượt Chat.
type ChatOptions struct {
	MaxOutputTokens int    // 0 = 2048
	NoTools         bool   // functionCallingConfig mode NONE, ép model trả chữ; tools vẫn gửi
	Thinking        string // "" = không gửi thinkingConfig; "minimal" | "low" | "medium" | "high"
}

// Bộ nhớ cấp gói cho các mức thinking cao của Chat (khoá: base URL + "|" + model),
// tránh sửa struct Client ở gemini.go và không đụng noMin/noFast dùng chung.
var (
	chatThinkMu sync.Mutex
	chatNoHigh  = map[string]bool{}
	chatNoMed   = map[string]bool{}
)

type chatContent struct {
	Role  string            `json:"role,omitempty"`
	Parts []json.RawMessage `json:"parts"`
}

type chatDecl struct {
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Parameters  *Schema `json:"parameters,omitempty"`
}

type chatTools struct {
	FunctionDeclarations []chatDecl `json:"functionDeclarations"`
}

type chatRequest struct {
	SystemInstruction *chatContent   `json:"systemInstruction,omitempty"`
	Contents          []chatContent  `json:"contents"`
	Tools             []chatTools    `json:"tools,omitempty"`
	ToolConfig        map[string]any `json:"toolConfig,omitempty"`
	GenerationConfig  map[string]any `json:"generationConfig"`
}

type chatResponse struct {
	Candidates []struct {
		Content struct {
			Parts []json.RawMessage `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	UsageMetadata *struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		ThoughtsTokenCount   int `json:"thoughtsTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

type chatPartIn struct {
	Text         *string `json:"text"`
	Thought      bool    `json:"thought"`
	FunctionCall *struct {
		ID   string          `json:"id"`
		Name string          `json:"name"`
		Args json.RawMessage `json:"args"`
	} `json:"functionCall"`
}

// Chat: 1 lượt generateContent nhiều vai, có function calling, trả chữ thường (không ép JSON).
// Gói không tự chạy vòng lặp công cụ: bên gọi tự lặp.
func (c *Client) Chat(ctx context.Context, model, system string, history []Message, tools []Tool, opt ChatOptions) (*Reply, error) {
	model = strings.TrimPrefix(strings.TrimSpace(model), "models/")
	if model == "" {
		model = c.model
	}
	body, err := buildChat(system, history, tools, opt)
	if err != nil {
		return nil, err
	}
	think := opt.Thinking
	key := c.base + "|" + model
	chatThinkMu.Lock()
	if think == "high" && chatNoHigh[key] {
		think = "medium"
	}
	if think == "medium" && chatNoMed[key] {
		think = "low"
	}
	chatThinkMu.Unlock()
	c.fastMu.Lock()
	if think == "minimal" && c.noMin[model] {
		think = "low"
	}
	if think == "low" && c.noFast[model] {
		think = ""
	}
	c.fastMu.Unlock()
	for {
		if think == "" {
			delete(body.GenerationConfig, "thinkingConfig")
		} else {
			body.GenerationConfig["thinkingConfig"] = map[string]any{"thinkingLevel": think}
		}
		rep, err := c.chatOnce(ctx, model, body)
		if think == "" || err == nil || !strings.Contains(err.Error(), "HTTP 400") || !strings.Contains(strings.ToLower(err.Error()), "think") {
			return rep, err
		}
		// Model không nhận mức thinking này: nhớ lại rồi gọi lại với mức nhẹ hơn (high -> medium -> low -> không gửi; minimal -> low -> không gửi).
		switch think {
		case "high":
			chatThinkMu.Lock()
			chatNoHigh[key] = true
			noMed := chatNoMed[key]
			chatThinkMu.Unlock()
			think = "medium"
			if noMed {
				think = "low"
			}
			c.fastMu.Lock()
			if think == "low" && c.noFast[model] {
				think = ""
			}
			c.fastMu.Unlock()
		case "medium":
			chatThinkMu.Lock()
			chatNoMed[key] = true
			chatThinkMu.Unlock()
			think = "low"
			c.fastMu.Lock()
			if c.noFast[model] {
				think = ""
			}
			c.fastMu.Unlock()
		case "minimal":
			c.fastMu.Lock()
			if c.noMin == nil {
				c.noMin = map[string]bool{}
			}
			c.noMin[model] = true
			think = "low"
			if c.noFast[model] {
				think = ""
			}
			c.fastMu.Unlock()
		case "low":
			c.fastMu.Lock()
			if c.noFast == nil {
				c.noFast = map[string]bool{}
			}
			c.noFast[model] = true
			think = ""
			c.fastMu.Unlock()
		default:
			think = ""
		}
	}
}

// ModelTurn dựng lượt model gồm chữ và functionCall (không có chữ ký), dùng cho bản giả trong test của module.
func ModelTurn(text string, calls ...FunctionCall) Message {
	m := Message{Role: RoleModel, Text: text}
	if text != "" {
		b, _ := json.Marshal(struct {
			Text string `json:"text"`
		}{text})
		m.raw = append(m.raw, b)
	}
	for _, fc := range calls {
		m.raw = append(m.raw, callPart(fc))
	}
	return m
}

func callPart(fc FunctionCall) json.RawMessage {
	args := fc.Args
	if args == nil {
		args = map[string]any{}
	}
	type call struct {
		ID   string         `json:"id,omitempty"`
		Name string         `json:"name"`
		Args map[string]any `json:"args"`
	}
	b, _ := json.Marshal(struct {
		FunctionCall call `json:"functionCall"`
	}{call{fc.ID, fc.Name, args}})
	return b
}

func buildChat(system string, history []Message, tools []Tool, opt ChatOptions) (*chatRequest, error) {
	if len(history) == 0 {
		return nil, errors.New("gemini: hội thoại rỗng")
	}
	body := &chatRequest{Contents: make([]chatContent, 0, len(history))}
	for _, m := range history {
		ct, err := toContent(m)
		if err != nil {
			return nil, err
		}
		body.Contents = append(body.Contents, ct)
	}
	if system != "" {
		b, _ := json.Marshal(struct {
			Text string `json:"text"`
		}{system})
		body.SystemInstruction = &chatContent{Parts: []json.RawMessage{b}}
	}
	if len(tools) > 0 {
		decls := make([]chatDecl, 0, len(tools))
		for _, t := range tools {
			if !toolNameRe.MatchString(t.Name) {
				return nil, errors.New("gemini: tên công cụ không hợp lệ: " + t.Name)
			}
			decls = append(decls, chatDecl{Name: t.Name, Description: t.Description, Parameters: t.Parameters})
		}
		body.Tools = []chatTools{{FunctionDeclarations: decls}}
		mode := "AUTO"
		if opt.NoTools {
			mode = "NONE"
		}
		body.ToolConfig = map[string]any{"functionCallingConfig": map[string]any{"mode": mode}}
	}
	maxOut := opt.MaxOutputTokens
	if maxOut <= 0 {
		maxOut = chatMaxOut
	}
	body.GenerationConfig = map[string]any{"temperature": chatTemperature, "maxOutputTokens": maxOut}
	return body, nil
}

func toContent(m Message) (chatContent, error) {
	switch m.Role {
	case RoleUser:
		hasText, hasRes := strings.TrimSpace(m.Text) != "", len(m.Results) > 0
		if hasText == hasRes {
			return chatContent{}, errors.New("gemini: lượt user phải có chữ hoặc kết quả công cụ")
		}
		if hasText {
			return chatContent{Role: RoleUser, Parts: []json.RawMessage{textPart(m.Text)}}, nil
		}
		parts := make([]json.RawMessage, 0, len(m.Results))
		for _, r := range m.Results {
			p, err := resultPart(r)
			if err != nil {
				return chatContent{}, err
			}
			parts = append(parts, p)
		}
		return chatContent{Role: RoleUser, Parts: parts}, nil
	case RoleModel:
		if len(m.raw) > 0 {
			return chatContent{Role: RoleModel, Parts: m.raw}, nil
		}
		if strings.TrimSpace(m.Text) == "" {
			return chatContent{}, errors.New("gemini: lượt model rỗng")
		}
		return chatContent{Role: RoleModel, Parts: []json.RawMessage{textPart(m.Text)}}, nil
	}
	return chatContent{}, errors.New("gemini: vai trò không hợp lệ")
}

func textPart(s string) json.RawMessage {
	b, _ := json.Marshal(struct {
		Text string `json:"text"`
	}{s})
	return b
}

func resultPart(r FunctionResult) (json.RawMessage, error) {
	resp, err := json.Marshal(r.Response)
	if err != nil {
		return nil, fmt.Errorf("gemini: kết quả công cụ %s không đổi được sang JSON: %w", r.Name, err)
	}
	if t := bytes.TrimSpace(resp); len(t) == 0 || t[0] != '{' {
		resp, _ = json.Marshal(struct {
			Result json.RawMessage `json:"result"`
		}{resp})
	}
	type fr struct {
		ID       string          `json:"id,omitempty"`
		Name     string          `json:"name"`
		Response json.RawMessage `json:"response"`
	}
	return json.Marshal(struct {
		FunctionResponse fr `json:"functionResponse"`
	}{fr{r.ID, r.Name, resp}})
}

func (c *Client) chatOnce(ctx context.Context, model string, body *chatRequest) (*Reply, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	u := c.base + "/models/" + url.PathEscape(model) + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.key)
	res, err := c.httpParts.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini: không gọi được API: %w", scrub(err, c.key))
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("gemini: đọc phản hồi lỗi: %w", scrub(err, c.key))
	}
	var out chatResponse
	jerr := json.Unmarshal(raw, &out)
	if res.StatusCode/100 != 2 {
		msg := http.StatusText(res.StatusCode)
		if jerr == nil && out.Error != nil && out.Error.Message != "" {
			msg = out.Error.Message
		}
		return nil, fmt.Errorf("gemini: HTTP %d: %s", res.StatusCode, strings.ReplaceAll(msg, c.key, "***"))
	}
	if jerr != nil {
		return nil, errors.New("gemini: phản hồi không phải JSON")
	}
	if out.PromptFeedback != nil && out.PromptFeedback.BlockReason != "" {
		return nil, errors.New("gemini: yêu cầu bị chặn (" + out.PromptFeedback.BlockReason + ")")
	}
	if len(out.Candidates) == 0 {
		return nil, errors.New("gemini: không có kết quả")
	}
	cand := out.Candidates[0]
	rep := &Reply{FinishReason: cand.FinishReason}
	if u := out.UsageMetadata; u != nil {
		rep.Usage = Usage{In: u.PromptTokenCount, Out: u.CandidatesTokenCount, Thinking: u.ThoughtsTokenCount, Total: u.TotalTokenCount}
	}
	var sb strings.Builder
	for _, rp := range cand.Content.Parts {
		var p chatPartIn
		if json.Unmarshal(rp, &p) != nil {
			continue
		}
		if p.FunctionCall != nil {
			fc := FunctionCall{ID: p.FunctionCall.ID, Name: p.FunctionCall.Name, Args: map[string]any{}}
			if len(p.FunctionCall.Args) > 0 {
				_ = json.Unmarshal(p.FunctionCall.Args, &fc.Args)
				if fc.Args == nil {
					fc.Args = map[string]any{}
				}
			}
			rep.Calls = append(rep.Calls, fc)
		}
		if p.Text != nil && !p.Thought {
			sb.WriteString(*p.Text)
		}
	}
	rep.Text = strings.TrimSpace(sb.String())
	if rep.Text == "" && len(rep.Calls) == 0 {
		return nil, errors.New("gemini: kết quả rỗng (" + cand.FinishReason + ")")
	}
	parts := make([]json.RawMessage, len(cand.Content.Parts))
	copy(parts, cand.Content.Parts)
	rep.Turn = Message{Role: RoleModel, Text: rep.Text, raw: parts}
	return rep, nil
}
