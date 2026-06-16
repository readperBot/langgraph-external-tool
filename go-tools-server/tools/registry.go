package tools

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// ToolParameter describes a single parameter in a tool's schema.
type ToolParameter struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// ToolSchema is the JSON Schema for a tool's input parameters.
type ToolSchema struct {
	Type       string                   `json:"type"`
	Properties map[string]ToolParameter `json:"properties"`
	Required   []string                 `json:"required"`
}

// ToolDefinition is what we expose via GET /tools.
type ToolDefinition struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Parameters  ToolSchema `json:"parameters"`
}

// ExecuteRequest is the body of POST /tools/:name/execute.
type ExecuteRequest struct {
	Parameters map[string]any `json:"parameters"`
}

// ExecuteResponse is the response of POST /tools/:name/execute.
type ExecuteResponse struct {
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

// Registry holds all available tools.
var Registry = map[string]ToolDefinition{
	"get_weather": {
		Name:        "get_weather",
		Description: "取得指定城市的天氣資訊",
		Parameters: ToolSchema{
			Type: "object",
			Properties: map[string]ToolParameter{
				"city": {Type: "string", Description: "城市名稱（中文或英文）"},
			},
			Required: []string{"city"},
		},
	},
	"calculator": {
		Name:        "calculator",
		Description: "執行數學四則運算，支援 +、-、*、/ 與括號",
		Parameters: ToolSchema{
			Type: "object",
			Properties: map[string]ToolParameter{
				"expression": {Type: "string", Description: "數學算式，例如 2 + 3 * 4 或 (10 + 5) / 3"},
			},
			Required: []string{"expression"},
		},
	},
}

// Execute dispatches a tool call and returns the result.
func Execute(name string, params map[string]any) (string, error) {
	switch name {
	case "get_weather":
		city, ok := params["city"].(string)
		if !ok || city == "" {
			return "", fmt.Errorf("city 參數不能為空")
		}
		return getWeather(city), nil

	case "calculator":
		expr, ok := params["expression"].(string)
		if !ok || expr == "" {
			return "", fmt.Errorf("expression 參數不能為空")
		}
		result, err := evalExpr(expr)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%g", result), nil

	default:
		return "", fmt.Errorf("找不到 tool: %s", name)
	}
}

// --- weather tool ---

var weatherData = map[string]string{
	"taipei":    "台北：晴天，28°C，濕度 65%，風速 15 km/h",
	"台北":        "台北：晴天，28°C，濕度 65%，風速 15 km/h",
	"kaohsiung": "高雄：多雲，30°C，濕度 75%，風速 10 km/h",
	"高雄":        "高雄：多雲，30°C，濕度 75%，風速 10 km/h",
	"tainan":    "台南：晴天，31°C，濕度 70%，風速 8 km/h",
	"台南":        "台南：晴天，31°C，濕度 70%，風速 8 km/h",
	"tokyo":     "東京：小雨，18°C，濕度 80%，風速 20 km/h",
	"東京":        "東京：小雨，18°C，濕度 80%，風速 20 km/h",
	"osaka":     "大阪：陰天，20°C，濕度 72%，風速 12 km/h",
	"大阪":        "大阪：陰天，20°C，濕度 72%，風速 12 km/h",
}

func getWeather(city string) string {
	key := strings.ToLower(strings.TrimSpace(city))
	if data, ok := weatherData[key]; ok {
		return data
	}
	// 也試試原始大小寫
	if data, ok := weatherData[strings.TrimSpace(city)]; ok {
		return data
	}
	return fmt.Sprintf("%s：天氣資料不存在（demo 僅支援 台北/高雄/台南/東京/大阪）", city)
}

// --- calculator (recursive descent parser) ---

type calcLexer struct {
	input []rune
	pos   int
}

func (l *calcLexer) skip() {
	for l.pos < len(l.input) && unicode.IsSpace(l.input[l.pos]) {
		l.pos++
	}
}

func (l *calcLexer) next() string {
	l.skip()
	if l.pos >= len(l.input) {
		return ""
	}
	if unicode.IsDigit(l.input[l.pos]) || l.input[l.pos] == '.' {
		start := l.pos
		for l.pos < len(l.input) && (unicode.IsDigit(l.input[l.pos]) || l.input[l.pos] == '.') {
			l.pos++
		}
		return string(l.input[start:l.pos])
	}
	ch := string(l.input[l.pos])
	l.pos++
	return ch
}

type calcParser struct {
	lex *calcLexer
	cur string
}

func (p *calcParser) advance() string {
	tok := p.cur
	p.cur = p.lex.next()
	return tok
}

func (p *calcParser) parseExpr() (float64, error) { return p.parseAddSub() }

func (p *calcParser) parseAddSub() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}
	for p.cur == "+" || p.cur == "-" {
		op := p.advance()
		right, err := p.parseMulDiv()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func (p *calcParser) parseMulDiv() (float64, error) {
	left, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for p.cur == "*" || p.cur == "/" {
		op := p.advance()
		right, err := p.parseFactor()
		if err != nil {
			return 0, err
		}
		if op == "*" {
			left *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("除以零")
			}
			left /= right
		}
	}
	return left, nil
}

func (p *calcParser) parseFactor() (float64, error) {
	if p.cur == "-" {
		p.advance()
		val, err := p.parseFactor()
		return -val, err
	}
	if p.cur == "(" {
		p.advance()
		val, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if p.cur != ")" {
			return 0, fmt.Errorf("缺少右括號")
		}
		p.advance()
		return val, nil
	}
	tok := p.advance()
	val, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		return 0, fmt.Errorf("無效的數字: %q", tok)
	}
	return val, nil
}

func evalExpr(expression string) (float64, error) {
	l := &calcLexer{input: []rune(strings.TrimSpace(expression))}
	p := &calcParser{lex: l, cur: l.next()}
	result, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	if p.cur != "" {
		return 0, fmt.Errorf("無效的算式，多餘的字元: %q", p.cur)
	}
	return result, nil
}
