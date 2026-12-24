// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"math/big"
	"reflect"
	"strings"
)

// intBounds is the range an integer attribute (or a field "A.B" of a
// struct attribute) of d accepts, as go-fabric's definition states it:
// the type's width less the null value of a nullable type, narrowed by a
// constraint whose bounds are numbers or arithmetic on numbers. A bound
// naming another attribute (minMeasuredValue) depends on the device's
// state and is left to the width. ok is false when the range is the Go
// type's own, or the attribute is not found: conv's clamp is then exact.
func (d def) intBounds(attr string, t reflect.Type) (lo, hi *big.Int, ok bool) {
	if !d.definition.IsValid() || !isInteger(t.Kind()) {
		return nil, nil, false
	}
	top, sub, _ := strings.Cut(attr, ".")
	el, found := byName(d.definition.Elem().FieldByName("Attributes"), top)
	if !found {
		return nil, nil, false
	}
	if sub != "" {
		st := el.FieldByName("Type").FieldByName("Struct")
		if st.IsNil() {
			return nil, nil, false
		}
		if el, found = byName(st.Elem().FieldByName("Fields"), sub); !found {
			return nil, nil, false
		}
	}
	bits := int(el.FieldByName("Type").FieldByName("Bits").Int())
	goBits := t.Bits()
	if bits <= 0 || bits > goBits {
		bits = goBits
	}
	nullable := el.FieldByName("Quality").FieldByName("Nullable").Bool()
	one := big.NewInt(1)
	if isSigned(t.Kind()) {
		hi = new(big.Int).Sub(new(big.Int).Lsh(one, uint(bits-1)), one)
		lo = new(big.Int).Neg(new(big.Int).Add(hi, one))
		if nullable {
			lo.Add(lo, one)
		}
	} else {
		lo = new(big.Int)
		hi = new(big.Int).Sub(new(big.Int).Lsh(one, uint(bits)), one)
		if nullable {
			hi.Sub(hi, one)
		}
	}
	// go-fabric reads a constraint's parts only (satisfiesInt): a
	// top-level bound beside them is not the constraint.
	if c := el.FieldByName("Constraint"); c.FieldByName("Parts").Len() == 0 {
		if b, ok := boundValue(c.FieldByName("Min")); ok && b.Cmp(lo) > 0 {
			lo = b
		}
		if b, ok := boundValue(c.FieldByName("Max")); ok && b.Cmp(hi) < 0 {
			hi = b
		}
	}
	goLo, goHi := typeRange(t)
	if lo.Cmp(hi) > 0 || lo.Cmp(goLo) == 0 && hi.Cmp(goHi) == 0 {
		return nil, nil, false
	}
	return lo, hi, true
}

// typeRange is the range of the Go integer type t.
func typeRange(t reflect.Type) (lo, hi *big.Int) {
	one := big.NewInt(1)
	if isSigned(t.Kind()) {
		hi = new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.Bits()-1)), one)
		return new(big.Int).Neg(new(big.Int).Add(hi, one)), hi
	}
	return new(big.Int), new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.Bits())), one)
}

// byName is the element of the slice l whose Name is name (case-blind,
// as go-fabric's AttributeByName).
func byName(l reflect.Value, name string) (reflect.Value, bool) {
	for i := range l.Len() {
		if strings.EqualFold(l.Index(i).FieldByName("Name").String(), name) {
			return l.Index(i), true
		}
	}
	return reflect.Value{}, false
}

// The operators of go-fabric's spec.BoundOp the generator tells apart, read
// by value (go-fabric cluster/spec/model.go, held by TestBoundOps): the
// generator imports no cluster/spec package beyond the <cluster>def ones.
const (
	boundNumber = 2
	boundRef    = 3
	boundAdd    = 4
	boundSub    = 5
	boundMul    = 6
	boundDiv    = 7
	boundPow    = 8
)

// boundExpr is the expression of a constraint bound (spec.Bound), a
// *spec.BoundExpr, nil for a bound without one. A go-fabric that states it
// in another form panics here: read as "no expression", every such bound
// would pass for the number 0.
func boundExpr(b reflect.Value) reflect.Value {
	e := b.FieldByName("Expr")
	if !e.IsValid() || e.Kind() != reflect.Pointer || e.Type().Elem().Kind() != reflect.Struct {
		panic("gen: go-fabric's spec.Bound.Expr is no expression tree")
	}
	return e
}

// boundValue is the value of a constraint bound (*spec.Bound): its
// number, or its expression evaluated when it uses numbers only.
func boundValue(p reflect.Value) (*big.Int, bool) {
	if p.IsNil() {
		return nil, false
	}
	b := p.Elem()
	if b.FieldByName("Ref").String() != "" {
		return nil, false
	}
	expr := boundExpr(b)
	if expr.IsNil() {
		return big.NewInt(b.FieldByName("Int").Int()), true
	}
	r, ok := evalBound(expr.Elem())
	if !ok || !r.IsInt() {
		return nil, false
	}
	return new(big.Int).Set(r.Num()), true
}

// evalBound evaluates a bound's expression (spec.BoundExpr) as go-fabric
// does: a number, or an operator of two operands. A reference, the larger or
// the smaller of several and any other node is not a number here: its bound
// is left to the width.
func evalBound(e reflect.Value) (*big.Rat, bool) {
	op := e.FieldByName("Op").Uint()
	if op == boundNumber {
		r := new(big.Rat).SetFloat64(e.FieldByName("Num").Float())
		return r, r != nil
	}
	args := e.FieldByName("Args")
	if op < boundAdd || op > boundPow || args.Len() != 2 {
		return nil, false
	}
	l, ok := evalBound(args.Index(0))
	if !ok {
		return nil, false
	}
	r, ok := evalBound(args.Index(1))
	if !ok {
		return nil, false
	}
	switch op {
	case boundAdd:
		return new(big.Rat).Add(l, r), true
	case boundSub:
		return new(big.Rat).Sub(l, r), true
	case boundMul:
		return new(big.Rat).Mul(l, r), true
	case boundDiv:
		if r.Sign() == 0 {
			return nil, false
		}
		return new(big.Rat).Quo(l, r), true
	}
	// A power, exactly for an integer base and a whole exponent up to 256, as
	// go-fabric's applyExact; it computes any other in float64, which is not
	// a bound here.
	if !l.IsInt() || !r.IsInt() || r.Sign() < 0 || r.Num().Cmp(big.NewInt(maxExactExponent)) > 0 {
		return nil, false
	}
	// A negative base is the negated power of its magnitude: "-2^62" is
	// -(2^62), as go-fabric evaluates it.
	out := new(big.Int).Exp(new(big.Int).Abs(l.Num()), r.Num(), nil)
	if l.Sign() < 0 {
		out.Neg(out)
	}
	return new(big.Rat).SetInt(out), true
}

// maxExactExponent is go-fabric's (cluster/specserver/bound_expr.go).
const maxExactExponent = 256

// refBound is a constraint bound naming another attribute of the cluster:
// fn is the runtime function that holds a value to it (atLeast, atMost),
// attr the attribute's name.
type refBound struct{ fn, attr string }

// refBounds are the bounds of attribute attr (not a struct field) that name
// another attribute of d's cluster: its value is the device's state, so
// the generated code reads it at run time (go-fabric refuses a value
// outside it: "colorTempPhysicalMinMireds to colorTempPhysicalMaxMireds").
func (d def) refBounds(attr string) []refBound {
	if !d.definition.IsValid() || strings.Contains(attr, ".") {
		return nil
	}
	attrs := d.definition.Elem().FieldByName("Attributes")
	el, found := byName(attrs, attr)
	if !found {
		return nil
	}
	var out []refBound
	c := el.FieldByName("Constraint")
	if c.FieldByName("Parts").Len() > 0 {
		return nil
	}
	for _, side := range []struct{ field, fn string }{{"Min", "atLeast"}, {"Max", "atMost"}} {
		p := c.FieldByName(side.field)
		if p.IsNil() {
			continue
		}
		ref := p.Elem().FieldByName("Ref").String()
		if ref == "" {
			continue
		}
		peer, ok := byName(attrs, ref)
		if !ok {
			continue
		}
		out = append(out, refBound{fn: side.fn, attr: peer.FieldByName("Name").String()})
	}
	return out
}

// unheld names the sides of attribute attr's constraint (an integer or a
// float, or a field "A.B") that the generated code does not hold a value
// to: what intBounds and refBounds cannot express — a bound naming a
// field or using a reference inside an expression, maxOf or minOf, a
// non-integer quotient, a constraint of parts or of a single value, and
// every bound of a float. go-fabric refuses the whole Set for a value
// outside it, so the row states min or max for that side.
//
// A bound that names an attribute the row never gives a value (given
// false: no attributes mapping, no initial value; unset or start_null)
// holds vacuously: go-fabric cannot evaluate a bound whose peer is
// unresolved, null or no number (boundExact:
// go-fabric cluster/specserver/bound_expr.go:45-61,101-109,173-188 @v0.47.0),
// and a bound it cannot evaluate holds (satisfiesInt, "as in satisfies":
// go-fabric cluster/specserver/write.go:506-511 @v0.47.0).
func (d def) unheld(attr string, t reflect.Type, given func(string) bool) (lo, hi bool, why string) {
	if !d.definition.IsValid() {
		return false, false, ""
	}
	top, sub, _ := strings.Cut(attr, ".")
	attrs := d.definition.Elem().FieldByName("Attributes")
	el, found := byName(attrs, top)
	if found && sub != "" {
		st := el.FieldByName("Type").FieldByName("Struct")
		if st.IsNil() {
			return false, false, ""
		}
		el, found = byName(st.Elem().FieldByName("Fields"), sub)
	}
	if !found {
		return false, false, ""
	}
	c := el.FieldByName("Constraint")
	text := c.FieldByName("Text").String()
	if c.FieldByName("Parts").Len() > 0 || !c.FieldByName("Value").IsNil() {
		return true, true, text
	}
	float := t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64
	held := func(p reflect.Value) bool {
		if p.IsNil() {
			return true
		}
		for _, r := range boundRefs(p.Elem()) {
			if peer, _, _ := strings.Cut(r, "."); !given(peer) {
				return true
			}
		}
		if float {
			return false
		}
		if _, ok := boundValue(p); ok {
			return true
		}
		ref := p.Elem().FieldByName("Ref").String()
		if ref == "" || sub != "" {
			return false
		}
		_, ok := byName(attrs, ref)
		return ok
	}
	return !held(c.FieldByName("Min")), !held(c.FieldByName("Max")), text
}

// boundRefs are the attribute names a bound (spec.Bound) refers to: its
// Ref, or every reference of its expression; a dotted name as it stands.
func boundRefs(b reflect.Value) []string {
	if ref := b.FieldByName("Ref").String(); ref != "" {
		return []string{ref}
	}
	expr := boundExpr(b)
	if expr.IsNil() {
		return nil
	}
	var out []string
	var walk func(e reflect.Value)
	walk = func(e reflect.Value) {
		if e.FieldByName("Op").Uint() == boundRef {
			out = append(out, e.FieldByName("Ref").String())
		}
		args := e.FieldByName("Args")
		for i := range args.Len() {
			walk(args.Index(i))
		}
	}
	walk(expr.Elem())
	return out
}
