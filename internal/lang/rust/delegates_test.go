package rust

import "testing"

// A callable that only delegates is one call, returned, awaited or bare, to
// a callee that is not itself a call's result. A chain, a second statement
// or a body that computes is not a delegation.
func TestDelegates(t *testing.T) {
	pf, err := New().Parse([]byte(`fn get(id: &str) -> V { inner::get(id) }
fn method(s: &S, id: &str) -> V { s.inner.get(id) }
fn tried(id: &str) -> Result<V, E> { inner::get(id)? }
fn chain(xs: &[i32]) -> usize { xs.iter().count() }
fn sum(a: i32, b: i32) -> i32 { a + b }
fn two(id: &str) -> V { log(id); inner::get(id) }
`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"get": true, "method": true, "tried": true, "chain": false, "sum": false, "two": false}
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
