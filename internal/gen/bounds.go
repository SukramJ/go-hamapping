// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gen

import (
	"encoding/json"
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
	c := el.FieldByName("Constraint")
	if b, ok := boundValue(c.FieldByName("Min")); ok && b.Cmp(lo) > 0 {
		lo = b
	}
	if b, ok := boundValue(c.FieldByName("Max")); ok && b.Cmp(hi) < 0 {
		hi = b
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
	expr := b.FieldByName("Expr").String()
	if expr == "" {
		return big.NewInt(b.FieldByName("Int").Int()), true
	}
	r, ok := evalBound(json.RawMessage(expr))
	if !ok || !r.IsInt() {
		return nil, false
	}
	return new(big.Int).Set(r.Num()), true
}

// evalBound evaluates a bound expression as matter.js encodes it: a
// number, or {"type": op, "lhs": …, "rhs": …} with + - * / ^ (a negative
// base negates the power). A reference, maxOf/minOf or any other node is
// not a number here: its bound is left to the width.
func evalBound(raw json.RawMessage) (*big.Rat, bool) {
	var num json.Number
	if err := json.Unmarshal(raw, &num); err == nil {
		r, ok := new(big.Rat).SetString(num.String())
		return r, ok
	}
	var n struct {
		Type     string
		LHS, RHS json.RawMessage
	}
	if err := json.Unmarshal(raw, &n); err != nil || n.LHS == nil || n.RHS == nil {
		return nil, false
	}
	l, ok := evalBound(n.LHS)
	if !ok {
		return nil, false
	}
	r, ok := evalBound(n.RHS)
	if !ok {
		return nil, false
	}
	switch n.Type {
	case "+":
		return new(big.Rat).Add(l, r), true
	case "-":
		return new(big.Rat).Sub(l, r), true
	case "*":
		return new(big.Rat).Mul(l, r), true
	case "/":
		if r.Sign() == 0 {
			return nil, false
		}
		return new(big.Rat).Quo(l, r), true
	case "^":
		if !r.IsInt() || r.Sign() < 0 || r.Num().BitLen() > 8 {
			return nil, false
		}
		// A negative base is the negated power of its magnitude: "-2^62"
		// is -(2^62), as matter.js and go-fabric evaluate it
		// (cluster/spec/bound_expr.go, evalBound).
		out := big.NewRat(1, 1)
		base := new(big.Rat).Abs(l)
		for range r.Num().Int64() {
			out.Mul(out, base)
		}
		if l.Sign() < 0 {
			out.Neg(out)
		}
		return out, true
	}
	return nil, false
}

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
