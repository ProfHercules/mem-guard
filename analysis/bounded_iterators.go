package analysis

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// callReceiverInfo holds the resolved type and method information
// for a method call used as a loop condition.
type callReceiverInfo struct {
	PkgPath    string
	TypeName   string
	MethodName string
}

// boundedIterator describes a known bounded external iterator.
type boundedIterator struct {
	PkgPath    string
	TypeName   string
	MethodName string
}

var defaultBoundedIterators = []boundedIterator{
	{"database/sql", "Rows", "Next"},
	{"github.com/jackc/pgx/v4", "Rows", "Next"},
	{"github.com/jackc/pgx/v5", "Rows", "Next"},
	{"github.com/jackc/pgx/v5/pgxpool", "Rows", "Next"},
	{"bufio", "Scanner", "Scan"},
}

// ifCondValue extracts the condition value from a block's terminating If
// instruction, or returns nil if the block doesn't end with If.
func ifCondValue(header *ssa.BasicBlock) ssa.Value {
	lastInstr := header.Instrs[len(header.Instrs)-1]
	ifInstr, ok := lastInstr.(*ssa.If)
	if !ok {
		return nil
	}
	return ifInstr.Cond
}

// isBoundedIteratorCall checks if the given value (a loop condition) is a call
// to a method on a known bounded iterator type.
func isBoundedIteratorCall(v ssa.Value) bool {
	if !isMethodCall(v) {
		return false
	}
	info := extractCallReceiverInfo(v)
	if info == nil {
		return false
	}
	for _, bi := range defaultBoundedIterators {
		if info.PkgPath == bi.PkgPath && info.TypeName == bi.TypeName && info.MethodName == bi.MethodName {
			return true
		}
	}
	return false
}

// extractCallReceiverInfo extracts the receiver type and method name from a
// value that isMethodCall() has confirmed is a call result.
func extractCallReceiverInfo(v ssa.Value) *callReceiverInfo {
	switch val := v.(type) {
	case *ssa.Call:
		return infoFromCall(&val.Call)
	case *ssa.Extract:
		if call, ok := val.Tuple.(*ssa.Call); ok {
			return infoFromCall(&call.Call)
		}
	case *ssa.UnOp:
		return extractCallReceiverInfo(val.X)
	case *ssa.Phi:
		for _, edge := range val.Edges {
			if info := extractCallReceiverInfo(edge); info != nil {
				return info
			}
		}
	}
	return nil
}

// infoFromCall extracts receiver info from a CallCommon.
func infoFromCall(cc *ssa.CallCommon) *callReceiverInfo {
	if cc.IsInvoke() {
		// Invoke mode: interface dispatch.
		method := cc.Method
		if method.Pkg() == nil {
			return nil
		}
		pkgPath, typeName, ok := namedTypeInfo(cc.Value.Type())
		if !ok {
			// Fall back to the method's package.
			pkgPath = method.Pkg().Path()
			typeName = ""
		}
		return &callReceiverInfo{
			PkgPath:    pkgPath,
			TypeName:   typeName,
			MethodName: method.Name(),
		}
	}

	// Call mode: static dispatch.
	callee := cc.StaticCallee()
	if callee == nil {
		return nil
	}
	recv := callee.Signature.Recv()
	if recv == nil {
		return nil
	}
	pkgPath, typeName, ok := namedTypeInfo(recv.Type())
	if !ok {
		return nil
	}
	return &callReceiverInfo{
		PkgPath:    pkgPath,
		TypeName:   typeName,
		MethodName: callee.Name(),
	}
}

// namedTypeInfo extracts the package path and type name from a type,
// stripping pointers as needed.
func namedTypeInfo(t types.Type) (pkgPath, typeName string, ok bool) {
	if ptr, isPtr := t.(*types.Pointer); isPtr {
		t = ptr.Elem()
	}
	named, isNamed := t.(*types.Named)
	if !isNamed || named.Obj().Pkg() == nil {
		return "", "", false
	}
	return named.Obj().Pkg().Path(), named.Obj().Name(), true
}
