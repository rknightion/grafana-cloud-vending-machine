package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"gopkg.in/yaml.v3"
)

type publishWorkflowDoc struct {
	Name        string                      `yaml:"name"`
	Concurrency *publishWorkflowConcurrency `yaml:"concurrency"`
}

type publishWorkflowConcurrency struct {
	Group            string `yaml:"group"`
	CancelInProgress any    `yaml:"cancel-in-progress"`
}

type ghaRunContext struct {
	name      string
	workflow  string
	eventName string
	ref       string
	refName   string
	refType   string
	headRef   string
	baseRef   string
	prNumber  string
}

func (c ghaRunContext) lookup(path string) (any, bool) {
	switch path {
	case "github.workflow":
		return c.workflow, true
	case "github.event_name":
		return c.eventName, true
	case "github.ref":
		return c.ref, true
	case "github.ref_name":
		return c.refName, true
	case "github.ref_type":
		return c.refType, true
	case "github.head_ref":
		return c.headRef, true
	case "github.base_ref":
		return c.baseRef, true
	case "github.repository":
		return "rknightion/grafana-cloud-vending-machine", true
	case "github.event.pull_request.number":
		if c.prNumber == "" {
			return nil, true
		}
		n, err := strconv.Atoi(c.prNumber)
		if err != nil {
			return c.prNumber, true
		}
		return n, true
	default:
		return nil, false
	}
}

func TestPublishFunctionConcurrency(t *testing.T) {
	repo := coverageRepositoryRoot(t)
	workflowPath := filepath.Join(repo, ".github", "workflows", "publish-function.yml")
	raw, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("read %s: %v", workflowPath, err)
	}

	var doc publishWorkflowDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", workflowPath, err)
	}
	if doc.Concurrency == nil {
		t.Fatalf("%s must declare a top-level concurrency block", workflowPath)
	}
	if strings.TrimSpace(doc.Concurrency.Group) == "" {
		t.Fatalf("%s concurrency.group must not be empty", workflowPath)
	}

	workflowName := doc.Name
	if workflowName == "" {
		workflowName = "Publish Grafana vending function"
	}

	contexts := []ghaRunContext{
		{
			name:      "pr_101",
			workflow:  workflowName,
			eventName: "pull_request",
			ref:       "refs/pull/101/merge",
			refName:   "101/merge",
			refType:   "branch",
			headRef:   "feat-a",
			baseRef:   "main",
			prNumber:  "101",
		},
		{
			name:      "pr_102",
			workflow:  workflowName,
			eventName: "pull_request",
			ref:       "refs/pull/102/merge",
			refName:   "102/merge",
			refType:   "branch",
			headRef:   "feat-b",
			baseRef:   "main",
			prNumber:  "102",
		},
		{
			name:      "main_push",
			workflow:  workflowName,
			eventName: "push",
			ref:       "refs/heads/main",
			refName:   "main",
			refType:   "branch",
		},
		{
			name:      "branch_push_a",
			workflow:  workflowName,
			eventName: "push",
			ref:       "refs/heads/feature-a",
			refName:   "feature-a",
			refType:   "branch",
		},
		{
			name:      "branch_push_b",
			workflow:  workflowName,
			eventName: "push",
			ref:       "refs/heads/feature-b",
			refName:   "feature-b",
			refType:   "branch",
		},
		{
			name:      "tag_push_v1",
			workflow:  workflowName,
			eventName: "push",
			ref:       "refs/tags/v1.0.0",
			refName:   "v1.0.0",
			refType:   "tag",
		},
		{
			name:      "tag_push_v2",
			workflow:  workflowName,
			eventName: "push",
			ref:       "refs/tags/v1.0.1",
			refName:   "v1.0.1",
			refType:   "tag",
		},
		{
			name:      "dispatch_main",
			workflow:  workflowName,
			eventName: "workflow_dispatch",
			ref:       "refs/heads/main",
			refName:   "main",
			refType:   "branch",
		},
		{
			name:      "dispatch_branch",
			workflow:  workflowName,
			eventName: "workflow_dispatch",
			ref:       "refs/heads/feature-a",
			refName:   "feature-a",
			refType:   "branch",
		},
		{
			name:      "dispatch_tag",
			workflow:  workflowName,
			eventName: "workflow_dispatch",
			ref:       "refs/tags/v1.0.0",
			refName:   "v1.0.0",
			refType:   "tag",
		},
	}

	groupsByRef := make(map[string]string)
	for _, ctx := range contexts {
		group, err := evalGHATemplate(doc.Concurrency.Group, ctx)
		if err != nil {
			t.Fatalf("evaluate concurrency.group for %s: %v", ctx.name, err)
		}
		if strings.TrimSpace(group) == "" {
			t.Fatalf("concurrency.group evaluated to empty for %s", ctx.name)
		}
		if prev, exists := groupsByRef[group]; exists {
			// Same ref triggered via different events (e.g. push vs workflow_dispatch on main or tag)
			// is expected to serialize on that ref; distinct refs must never collide.
			if prev != ctx.ref {
				t.Errorf("concurrency.group collapsed distinct refs %q and %q (%s) into %q", prev, ctx.ref, ctx.name, group)
			}
		} else {
			groupsByRef[group] = ctx.ref
		}

		cancel, err := evalGHABool(doc.Concurrency.CancelInProgress, ctx)
		if err != nil {
			t.Fatalf("evaluate concurrency.cancel-in-progress for %s: %v", ctx.name, err)
		}
		wantCancel := ctx.eventName == "pull_request"
		if cancel != wantCancel {
			t.Errorf("concurrency.cancel-in-progress for %s (event=%s ref=%s) = %v, want %v", ctx.name, ctx.eventName, ctx.ref, cancel, wantCancel)
		}
	}

	// Verify two runs on the same PR ref share a concurrency group so superseded runs cancel.
	pr101GroupA, err := evalGHATemplate(doc.Concurrency.Group, contexts[0])
	if err != nil {
		t.Fatalf("evaluate concurrency.group for pr_101: %v", err)
	}
	pr101Retry := contexts[0]
	pr101GroupB, err := evalGHATemplate(doc.Concurrency.Group, pr101Retry)
	if err != nil {
		t.Fatalf("evaluate concurrency.group for pr_101 retry: %v", err)
	}
	if pr101GroupA != pr101GroupB {
		t.Errorf("same PR ref produced inconsistent groups %q vs %q", pr101GroupA, pr101GroupB)
	}
}

func evalGHATemplate(tmpl string, ctx ghaRunContext) (string, error) {
	var b strings.Builder
	rest := tmpl
	for {
		start := strings.Index(rest, "${{")
		if start < 0 {
			b.WriteString(rest)
			return b.String(), nil
		}
		b.WriteString(rest[:start])
		rest = rest[start+3:]
		end := strings.Index(rest, "}}")
		if end < 0 {
			return "", fmt.Errorf("unterminated expression in %q", tmpl)
		}
		val, err := evalGHAExpr(rest[:end], ctx)
		if err != nil {
			return "", err
		}
		b.WriteString(ghaToString(val))
		rest = rest[end+2:]
	}
}

func evalGHABool(raw any, ctx ghaRunContext) (bool, error) {
	switch v := raw.(type) {
	case bool:
		return v, nil
	case string:
		trimmed := strings.TrimSpace(v)
		if strings.HasPrefix(trimmed, "${{") && strings.HasSuffix(trimmed, "}}") && strings.Count(trimmed, "${{") == 1 {
			val, err := evalGHAExpr(trimmed[3:len(trimmed)-2], ctx)
			if err != nil {
				return false, err
			}
			return ghaTruthy(val), nil
		}
		rendered, err := evalGHATemplate(v, ctx)
		if err != nil {
			return false, err
		}
		return ghaTruthy(rendered), nil
	case nil:
		return false, nil
	default:
		return false, fmt.Errorf("unexpected cancel-in-progress type %T", raw)
	}
}

type ghaTokenKind int

const (
	tokEOF ghaTokenKind = iota
	tokIdent
	tokString
	tokNumber
	tokLParen
	tokRParen
	tokComma
	tokBang
	tokEq
	tokNeq
	tokAnd
	tokOr
)

type ghaToken struct {
	kind ghaTokenKind
	val  string
}

type ghaParser struct {
	tokens []ghaToken
	pos    int
	ctx    ghaRunContext
}

func evalGHAExpr(expr string, ctx ghaRunContext) (any, error) {
	tokens, err := tokenizeGHA(expr)
	if err != nil {
		return nil, err
	}
	p := &ghaParser{tokens: tokens, ctx: ctx}
	val, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, fmt.Errorf("unexpected token %q in expression %q", p.peek().val, expr)
	}
	return val, nil
}

func tokenizeGHA(expr string) ([]ghaToken, error) {
	var tokens []ghaToken
	for i := 0; i < len(expr); {
		r := rune(expr[i])
		if unicode.IsSpace(r) {
			i++
			continue
		}
		switch expr[i] {
		case '(':
			tokens = append(tokens, ghaToken{kind: tokLParen, val: "("})
			i++
		case ')':
			tokens = append(tokens, ghaToken{kind: tokRParen, val: ")"})
			i++
		case ',':
			tokens = append(tokens, ghaToken{kind: tokComma, val: ","})
			i++
		case '!':
			if i+1 < len(expr) && expr[i+1] == '=' {
				tokens = append(tokens, ghaToken{kind: tokNeq, val: "!="})
				i += 2
			} else {
				tokens = append(tokens, ghaToken{kind: tokBang, val: "!"})
				i++
			}
		case '=':
			if i+1 < len(expr) && expr[i+1] == '=' {
				tokens = append(tokens, ghaToken{kind: tokEq, val: "=="})
				i += 2
			} else {
				return nil, fmt.Errorf("unexpected '=' in %q", expr)
			}
		case '&':
			if i+1 < len(expr) && expr[i+1] == '&' {
				tokens = append(tokens, ghaToken{kind: tokAnd, val: "&&"})
				i += 2
			} else {
				return nil, fmt.Errorf("unexpected '&' in %q", expr)
			}
		case '|':
			if i+1 < len(expr) && expr[i+1] == '|' {
				tokens = append(tokens, ghaToken{kind: tokOr, val: "||"})
				i += 2
			} else {
				return nil, fmt.Errorf("unexpected '|' in %q", expr)
			}
		case '\'':
			j := i + 1
			var sb strings.Builder
			closed := false
			for j < len(expr) {
				if expr[j] == '\'' {
					if j+1 < len(expr) && expr[j+1] == '\'' {
						sb.WriteByte('\'')
						j += 2
						continue
					}
					j++
					closed = true
					break
				}
				sb.WriteByte(expr[j])
				j++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated string literal in %q", expr)
			}
			tokens = append(tokens, ghaToken{kind: tokString, val: sb.String()})
			i = j
		default:
			if unicode.IsDigit(r) {
				j := i + 1
				for j < len(expr) && unicode.IsDigit(rune(expr[j])) {
					j++
				}
				tokens = append(tokens, ghaToken{kind: tokNumber, val: expr[i:j]})
				i = j
				continue
			}
			if unicode.IsLetter(r) || expr[i] == '_' {
				j := i + 1
				for j < len(expr) && (unicode.IsLetter(rune(expr[j])) || unicode.IsDigit(rune(expr[j])) || expr[j] == '_' || expr[j] == '.' || expr[j] == '-') {
					j++
				}
				tokens = append(tokens, ghaToken{kind: tokIdent, val: expr[i:j]})
				i = j
				continue
			}
			return nil, fmt.Errorf("unexpected character %q in %q", expr[i], expr)
		}
	}
	tokens = append(tokens, ghaToken{kind: tokEOF})
	return tokens, nil
}

func (p *ghaParser) peek() ghaToken {
	return p.tokens[p.pos]
}

func (p *ghaParser) next() ghaToken {
	tok := p.tokens[p.pos]
	p.pos++
	return tok
}

func (p *ghaParser) parseOr() (any, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOr {
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		if ghaTruthy(left) {
			continue
		}
		left = right
	}
	return left, nil
}

func (p *ghaParser) parseAnd() (any, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokAnd {
		p.next()
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		if !ghaTruthy(left) {
			continue
		}
		left = right
	}
	return left, nil
}

func (p *ghaParser) parseEquality() (any, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokEq || p.peek().kind == tokNeq {
		op := p.next().kind
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		eq := ghaEqual(left, right)
		if op == tokNeq {
			eq = !eq
		}
		left = eq
	}
	return left, nil
}

func (p *ghaParser) parseUnary() (any, error) {
	if p.peek().kind == tokBang {
		p.next()
		val, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return !ghaTruthy(val), nil
	}
	return p.parsePrimary()
}

func (p *ghaParser) parsePrimary() (any, error) {
	tok := p.next()
	switch tok.kind {
	case tokLParen:
		val, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind != tokRParen {
			return nil, fmt.Errorf("expected ')' before %q", p.peek().val)
		}
		p.next()
		return val, nil
	case tokString:
		return tok.val, nil
	case tokNumber:
		n, err := strconv.Atoi(tok.val)
		if err != nil {
			return nil, err
		}
		return n, nil
	case tokIdent:
		if p.peek().kind == tokLParen {
			p.next()
			var args []any
			if p.peek().kind != tokRParen {
				for {
					arg, err := p.parseOr()
					if err != nil {
						return nil, err
					}
					args = append(args, arg)
					if p.peek().kind == tokComma {
						p.next()
						continue
					}
					break
				}
			}
			if p.peek().kind != tokRParen {
				return nil, fmt.Errorf("expected ')' in call to %s", tok.val)
			}
			p.next()
			return callGHAFunction(tok.val, args)
		}
		switch strings.ToLower(tok.val) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "null":
			return nil, nil
		}
		val, ok := p.ctx.lookup(tok.val)
		if !ok {
			return nil, fmt.Errorf("unsupported context reference %q", tok.val)
		}
		return val, nil
	default:
		return nil, fmt.Errorf("unexpected token %q", tok.val)
	}
}

func callGHAFunction(name string, args []any) (any, error) {
	switch strings.ToLower(name) {
	case "startswith":
		if len(args) != 2 {
			return nil, fmt.Errorf("startsWith expects 2 args, got %d", len(args))
		}
		return strings.HasPrefix(strings.ToLower(ghaToString(args[0])), strings.ToLower(ghaToString(args[1]))), nil
	case "endswith":
		if len(args) != 2 {
			return nil, fmt.Errorf("endsWith expects 2 args, got %d", len(args))
		}
		return strings.HasSuffix(strings.ToLower(ghaToString(args[0])), strings.ToLower(ghaToString(args[1]))), nil
	case "contains":
		if len(args) != 2 {
			return nil, fmt.Errorf("contains expects 2 args, got %d", len(args))
		}
		return strings.Contains(strings.ToLower(ghaToString(args[0])), strings.ToLower(ghaToString(args[1]))), nil
	case "format":
		if len(args) < 1 {
			return nil, fmt.Errorf("format expects at least 1 arg")
		}
		out := ghaToString(args[0])
		for idx, arg := range args[1:] {
			out = strings.ReplaceAll(out, fmt.Sprintf("{%d}", idx), ghaToString(arg))
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported GitHub Actions function %q", name)
	}
}

func ghaToString(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func ghaTruthy(v any) bool {
	switch val := v.(type) {
	case nil:
		return false
	case bool:
		return val
	case int:
		return val != 0
	case string:
		return val != "" && !strings.EqualFold(val, "false")
	default:
		return true
	}
}

func ghaEqual(a, b any) bool {
	if aBool, ok := a.(bool); ok {
		return aBool == ghaTruthy(b)
	}
	if bBool, ok := b.(bool); ok {
		return ghaTruthy(a) == bBool
	}
	return strings.EqualFold(ghaToString(a), ghaToString(b))
}
