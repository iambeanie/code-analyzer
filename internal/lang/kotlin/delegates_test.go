package kotlin

import "testing"

// A callable that only delegates is one call, returned, awaited or bare, to
// a callee that is not itself a call's result. A chain, a second statement
// or a body that computes is not a delegation.
func TestDelegates(t *testing.T) {
	pf, err := New().Parse([]byte(`class S {
    fun get(id: String) = inner.get(id)
    fun block(id: String): V { return inner.get(id) }
    fun bare(id: String) { inner.set(id) }
    fun chain(xs: List<Int>) = xs.filter { it > 0 }.size
    fun chained(xs: List<Int>) = xs.toList().sorted()
    fun sum(a: Int, b: Int) = a + b
    fun two(id: String): V { log(id); return inner.get(id) }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"get": true, "block": true, "bare": true, "chained": false, "sum": false, "two": false}
	for _, s := range pf.Symbols {
		if w, ok := want[s.Name]; ok {
			if s.Delegates != w {
				t.Errorf("%s: delegates %v, want %v", s.Name, s.Delegates, w)
			}
			delete(want, s.Name)
		}
	}
	if len(want) != 0 {
		t.Errorf("not found: %v", want)
	}
}
