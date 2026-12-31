package compiler

import (
	"fmt"
	"strconv"
	"strings"
)

// IRExpr is a Go-backend-neutral expression node. Lowering builds these;
// renderIRExpr is the only place that turns them into Go source. Unmigrated
// paths still use IRRaw so the rest of the compiler can keep emitting strings.
//
// FLAG mirrors this schema as maps in libraries/compiler/ir.lib (render-ir).
type IRExpr interface {
	irExpr()
}

type IRIdent struct{ Name string }

func (IRIdent) irExpr() {}

type IRString struct{ Value string }

func (IRString) irExpr() {}

type IRInt struct{ Value int64 }

func (IRInt) irExpr() {}

type IRSelector struct {
	Pkg  string
	Name string
}

func (IRSelector) irExpr() {}

type IRCall struct {
	Fun  IRExpr
	Args []IRExpr
}

func (IRCall) irExpr() {}

// IRRaw is an escape hatch for Go source not yet represented as IR.
type IRRaw struct{ Code string }

func (IRRaw) irExpr() {}

// IRIndex is X[Index], e.g. args[0].
type IRIndex struct {
	X     IRExpr
	Index IRExpr
}

func (IRIndex) irExpr() {}

// IRSlice is X[Low:High]; nil Low or High omits that bound.
type IRSlice struct {
	X    IRExpr
	Low  IRExpr
	High IRExpr
}

func (IRSlice) irExpr() {}

// IRSpread is expr... in a call argument list.
type IRSpread struct{ Expr IRExpr }

func (IRSpread) irExpr() {}

// IRUnary is a prefix operator, currently "!" which renders as !(X).
type IRUnary struct {
	Op string
	X  IRExpr
}

func (IRUnary) irExpr() {}

// IRBinary is Left Op Right, e.g. len(args) != 1.
type IRBinary struct {
	Op    string
	Left  IRExpr
	Right IRExpr
}

func (IRBinary) irExpr() {}

// IRFuncLit is an anonymous function. Params is the inside of the
// parentheses (empty means no parameters). An IIFE is IRCall{Fun: lit}
// with no args.
type IRFuncLit struct {
	Params string
	Result string
	Body   []IRStmt
}

func (IRFuncLit) irExpr() {}

// IRStmt is a Go-backend-neutral statement. Special forms lower to IIFEs
// whose bodies are these nodes.
type IRStmt interface {
	irStmt()
}

type IRExprStmt struct {
	Expr    IRExpr
	Discard bool
}

func (IRExprStmt) irStmt() {}

type IRReturn struct{ Expr IRExpr }

func (IRReturn) irStmt() {}

type IRDefer struct{ Expr IRExpr }

func (IRDefer) irStmt() {}

type IRGoStmt struct{ Expr IRExpr }

func (IRGoStmt) irStmt() {}

type IRVar struct {
	Name string
	Type string
	Expr IRExpr
}

func (IRVar) irStmt() {}

type IRAssign struct {
	Name string
	Expr IRExpr
}

func (IRAssign) irStmt() {}

type IRDefine struct {
	Names []string
	Expr  IRExpr
}

func (IRDefine) irStmt() {}

type IRIfStmt struct {
	Init string
	Cond IRExpr
	Then []IRStmt
	Else []IRStmt
}

func (IRIfStmt) irStmt() {}

type IRForStmt struct{ Body []IRStmt }

func (IRForStmt) irStmt() {}

// IRBlock is a Go block { stmts } used to scope flattened let bindings.
type IRBlock struct{ Body []IRStmt }

func (IRBlock) irStmt() {}

// IRFuncDecl is a named top-level function.
type IRFuncDecl struct {
	Name   string
	Params string
	Result string
	Body   []IRStmt
}

func (IRFuncDecl) irStmt() {}

// IRRawStmt is preformatted Go, including indent and trailing newline.
type IRRawStmt struct{ Code string }

func (IRRawStmt) irStmt() {}

func rtCall(name string, args ...IRExpr) IRExpr {
	return IRCall{Fun: IRSelector{Pkg: runtimeAlias, Name: name}, Args: args}
}

func identCall(name string, args ...IRExpr) IRExpr {
	return IRCall{Fun: IRIdent{Name: name}, Args: args}
}

func selectorCall(pkg, name string, args ...IRExpr) IRExpr {
	return IRCall{Fun: IRSelector{Pkg: pkg, Name: name}, Args: args}
}

func parseGoFun(goName string) IRExpr {
	pkg, name, ok := strings.Cut(goName, ".")
	if ok && pkg != "" && name != "" && !strings.Contains(name, ".") {
		return IRSelector{Pkg: pkg, Name: name}
	}
	return IRIdent{Name: goName}
}

func irFromGoExpr(e goExpr) IRExpr {
	if e.ir != nil {
		return e.ir
	}
	if e.code == "" {
		return nil
	}
	return IRRaw{Code: e.code}
}

func fromIR(ir IRExpr, kind exprKind) goExpr {
	return goExpr{code: renderIRExpr(ir), kind: kind, ir: ir}
}

func cloneIRStmts(stmts []IRStmt) []IRStmt {
	if len(stmts) == 0 {
		return nil
	}
	return append([]IRStmt{}, stmts...)
}

func withStmts(e goExpr, stmts []IRStmt) goExpr {
	if len(stmts) == 0 {
		return e
	}
	e.stmts = append(cloneIRStmts(stmts), e.stmts...)
	return e
}

func keepStmts(from, e goExpr) goExpr {
	e.stmts = from.stmts
	return e
}

func flattenToExpr(e goExpr) goExpr {
	if len(e.stmts) == 0 {
		return e
	}
	typeName, err := goTypeForExprKind(e.kind)
	if err != nil {
		typeName = runtimeAlias + ".Value"
	}
	body := append(cloneIRStmts(e.stmts), IRReturn{Expr: irFromGoExpr(e)})
	return fromIR(iife(typeName, body...), e.kind)
}

func goExprPrelude(e goExpr) string {
	return renderIRStmts(e.stmts, "\t")
}

func nextResultTemp(ctx compileContext, prefix string) string {
	if ctx.ifTemps == nil {
		n := 0
		ctx.ifTemps = &n
	}
	*ctx.ifTemps++
	return fmt.Sprintf("%s_%d", prefix, *ctx.ifTemps)
}

func nextIfTemp(ctx compileContext) string {
	return nextResultTemp(ctx, "if_result")
}

func fromStmt(stmt IRStmt, kind exprKind) goExpr {
	code := strings.TrimSuffix(renderIRStmt(stmt, ""), "\n")
	return goExpr{code: code, kind: kind, stmt: stmt}
}

func iife(result string, body ...IRStmt) IRExpr {
	return IRCall{Fun: IRFuncLit{Result: result, Body: body}}
}

func valueIIFE(body ...IRStmt) IRExpr {
	return iife(runtimeAlias+".Value", body...)
}

func (ctx compileContext) internIR(hint string, ir IRExpr) IRExpr {
	code := renderIRExpr(ir)
	name := flagInternName(ctx.constants, hint, code)
	if name == code {
		return ir
	}
	return IRIdent{Name: name}
}

func renderIRExpr(expr IRExpr) string {
	if src, ok := flagRenderIRExpr(expr); ok {
		return src
	}
	return renderIRExprGo(expr)
}

// rewriteMapLitCall turns a fixed-arity flagrt.NewMap into an exact literal
// constructor. Distinct NewKeyword keys use inlinable NewMapLitN. Other
// fixed maps use checked NewMapLit(n, ...). Spread and maps larger than 8
// pairs stay on NewMap.
func rewriteMapLitCall(call IRCall) IRCall {
	sel, ok := call.Fun.(IRSelector)
	if !ok || sel.Pkg != runtimeAlias || sel.Name != "NewMap" {
		return call
	}
	n := len(call.Args)
	if n%2 != 0 || n/2 > 8 {
		return call
	}
	for _, arg := range call.Args {
		if _, spread := arg.(IRSpread); spread {
			return call
		}
	}
	if name, ok := fastMapLitName(call.Args); ok {
		sel.Name = name
		call.Fun = sel
		return call
	}
	sel.Name = "NewMapLit"
	call.Fun = sel
	call.Args = append([]IRExpr{IRInt{Value: int64(n / 2)}}, call.Args...)
	return call
}

func fastMapLitName(args []IRExpr) (string, bool) {
	seen := map[string]bool{}
	for i := 0; i < len(args); i += 2 {
		name, ok := keywordConstName(args[i])
		if !ok || seen[name] {
			return "", false
		}
		seen[name] = true
	}
	return fmt.Sprintf("NewMapLit%d", len(args)/2), true
}

func keywordConstName(expr IRExpr) (string, bool) {
	call, ok := expr.(IRCall)
	if !ok {
		return "", false
	}
	sel, ok := call.Fun.(IRSelector)
	if !ok || sel.Pkg != runtimeAlias || sel.Name != "NewKeyword" || len(call.Args) != 1 {
		return "", false
	}
	s, ok := call.Args[0].(IRString)
	if !ok {
		return "", false
	}
	return s.Value, true
}

func renderIRExprGo(expr IRExpr) string {
	switch e := expr.(type) {
	case IRIdent:
		return e.Name
	case IRString:
		return strconv.Quote(e.Value)
	case IRInt:
		return strconv.FormatInt(e.Value, 10)
	case IRSelector:
		if e.Pkg == "" {
			return e.Name
		}
		return e.Pkg + "." + e.Name
	case IRCall:
		e = rewriteMapLitCall(e)
		args := make([]string, 0, len(e.Args))
		for _, arg := range e.Args {
			if spread, ok := arg.(IRSpread); ok {
				args = append(args, renderIRExprGo(spread.Expr)+"...")
				continue
			}
			args = append(args, renderIRExprGo(arg))
		}
		return fmt.Sprintf("%s(%s)", renderIRExprGo(e.Fun), strings.Join(args, ", "))
	case IRIndex:
		return renderIRExprGo(e.X) + "[" + renderIRExprGo(e.Index) + "]"
	case IRSlice:
		low, high := "", ""
		if e.Low != nil {
			low = renderIRExprGo(e.Low)
		}
		if e.High != nil {
			high = renderIRExprGo(e.High)
		}
		return renderIRExprGo(e.X) + "[" + low + ":" + high + "]"
	case IRUnary:
		if e.Op == "!" {
			return "!(" + renderIRExprGo(e.X) + ")"
		}
		return e.Op + renderIRExprGo(e.X)
	case IRBinary:
		return renderIRExprGo(e.Left) + " " + e.Op + " " + renderIRExprGo(e.Right)
	case IRFuncLit:
		var b strings.Builder
		b.WriteString("func(")
		b.WriteString(e.Params)
		b.WriteString(")")
		if e.Result != "" {
			b.WriteString(" ")
			b.WriteString(e.Result)
		}
		b.WriteString(" {\n")
		b.WriteString(renderIRStmtsGo(e.Body, "\t"))
		b.WriteString("}")
		return b.String()
	case IRRaw:
		return e.Code
	default:
		return ""
	}
}

func renderIRStmts(stmts []IRStmt, indent string) string {
	if src, ok := flagRenderIRStmts(stmts, indent); ok {
		return src
	}
	return renderIRStmtsGo(stmts, indent)
}

func renderIRStmtsGo(stmts []IRStmt, indent string) string {
	var b strings.Builder
	for _, stmt := range stmts {
		b.WriteString(renderIRStmtGo(stmt, indent))
	}
	return b.String()
}

func renderIRStmt(stmt IRStmt, indent string) string {
	if src, ok := flagRenderIRStmt(stmt, indent); ok {
		return src
	}
	return renderIRStmtGo(stmt, indent)
}

func renderIRStmtGo(stmt IRStmt, indent string) string {
	switch s := stmt.(type) {
	case IRRawStmt:
		return s.Code
	case IRExprStmt:
		if s.Discard {
			return indent + "_ = " + renderIRExprGo(s.Expr) + "\n"
		}
		return indent + renderIRExprGo(s.Expr) + "\n"
	case IRReturn:
		if s.Expr == nil {
			return indent + "return\n"
		}
		return indent + "return " + renderIRExprGo(s.Expr) + "\n"
	case IRDefer:
		return indent + "defer " + renderIRExprGo(s.Expr) + "\n"
	case IRGoStmt:
		return indent + "go " + renderIRExprGo(s.Expr) + "\n"
	case IRVar:
		switch {
		case s.Type != "" && s.Expr == nil:
			return indent + "var " + s.Name + " " + s.Type + "\n"
		case s.Type != "":
			return indent + "var " + s.Name + " " + s.Type + " = " + renderIRExprGo(s.Expr) + "\n"
		default:
			return indent + "var " + s.Name + " = " + renderIRExprGo(s.Expr) + "\n"
		}
	case IRAssign:
		return indent + s.Name + " = " + renderIRExprGo(s.Expr) + "\n"
	case IRDefine:
		return indent + strings.Join(s.Names, ", ") + " := " + renderIRExprGo(s.Expr) + "\n"
	case IRIfStmt:
		var b strings.Builder
		if s.Init != "" {
			fmt.Fprintf(&b, "%sif %s; %s {\n", indent, s.Init, renderIRExprGo(s.Cond))
		} else {
			fmt.Fprintf(&b, "%sif %s {\n", indent, renderIRExprGo(s.Cond))
		}
		b.WriteString(renderIRStmtsGo(s.Then, indent+"\t"))
		if len(s.Else) > 0 {
			b.WriteString(indent + "} else {\n")
			b.WriteString(renderIRStmtsGo(s.Else, indent+"\t"))
		}
		b.WriteString(indent + "}\n")
		return b.String()
	case IRForStmt:
		var b strings.Builder
		b.WriteString(indent + "for {\n")
		b.WriteString(renderIRStmtsGo(s.Body, indent+"\t"))
		b.WriteString(indent + "}\n")
		return b.String()
	case IRBlock:
		var b strings.Builder
		b.WriteString(indent + "{\n")
		b.WriteString(renderIRStmtsGo(s.Body, indent+"\t"))
		b.WriteString(indent + "}\n")
		return b.String()
	case IRFuncDecl:
		var b strings.Builder
		b.WriteString(indent + "func " + s.Name + "(" + s.Params + ")")
		if s.Result != "" {
			b.WriteString(" ")
			b.WriteString(s.Result)
		}
		b.WriteString(" {\n")
		b.WriteString(renderIRStmtsGo(s.Body, indent+"\t"))
		b.WriteString(indent + "}\n")
		return b.String()
	default:
		return ""
	}
}
