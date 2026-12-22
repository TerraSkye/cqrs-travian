package events

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// derivedFields are field names that hold state the read side can work out
// from earlier events and the tick: a village's stock, what its storage
// holds, its production or upkeep. An event records a decision (a player's
// order) or a fact the engine cannot recompute (a combat roll, a random
// spawn); the balance it leaves behind is computed by engine/economy, never
// stored. A field with one of these names is a snapshot sneaking into the log.
var derivedFields = map[string]bool{
	"Stock":          true,
	"Balance":        true,
	"Storage":        true,
	"Capacity":       true,
	"Production":     true,
	"ProductionRate": true,
	"Population":     true,
	"Upkeep":         true,
	"OldResources":   true,
}

// allowedSnapshots are the deliberate exceptions, each with the reason it is
// stored rather than derived. Add to this list only with such a reason.
var allowedSnapshots = map[string]string{
	// The oasis's stock after a raid is the checkpoint its regrowth counts
	// from (support.OasisStock), the way economy.Village settles from its
	// last balance-changing event.
	"OasisRaided.Stock": "regrowth checkpoint",
	// The stock the NPC merchant redistributed; ResourcesConsumed carries
	// the same amount, so readers of the trade see it without replaying.
	"NPCTradeCompleted.OldResources": "mirrors ResourcesConsumed.Amount",
}

// TestEventsCarryNoDerivedState fails when an event struct carries a field
// that holds derived state, so the economy stays computed (Stock(tick))
// instead of drifting back into snapshot events.
func TestEventsCarryNoDerivedState(t *testing.T) {
	structs := eventStructs(t)
	if len(structs) == 0 {
		t.Fatal("no event structs found")
	}

	used := map[string]bool{}
	for name, st := range structs {
		for _, f := range st.Fields.List {
			for _, id := range f.Names {
				if !derivedFields[id.Name] {
					continue
				}
				key := name + "." + id.Name
				if _, ok := allowedSnapshots[key]; ok {
					used[key] = true
					continue
				}
				t.Errorf("%s carries derived state %q: compute it on the read side, or add it to allowedSnapshots with a reason", name, id.Name)
			}
		}
	}

	for key := range allowedSnapshots {
		if !used[key] {
			t.Errorf("allowedSnapshots lists %s, which no event carries any more: remove it", key)
		}
	}
}

// eventStructs parses this package and returns every struct type with an
// EventType method, by name.
func eventStructs(t *testing.T) map[string]*ast.StructType {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	types := map[string]*ast.StructType{}
	hasEventType := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						if st, ok := ts.Type.(*ast.StructType); ok {
							types[ts.Name.Name] = st
						}
					}
				case *ast.FuncDecl:
					if d.Recv == nil || d.Name.Name != "EventType" || len(d.Recv.List) == 0 {
						continue
					}
					if name := receiverName(d.Recv.List[0].Type); name != "" {
						hasEventType[name] = true
					}
				}
			}
		}
	}

	out := map[string]*ast.StructType{}
	for name := range hasEventType {
		if st, ok := types[name]; ok {
			out[name] = st
		}
	}
	return out
}

func receiverName(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}
