package golang

import "testing"

// A callable that only delegates is one call, returned, awaited or bare, to
// a callee that is not itself a call's result. A chain, a second statement
// or a body that computes is not a delegation.
func TestDelegates(t *testing.T) {
	pf, err := New().Parse([]byte(`package p

func (s *S) Get(id string) (V, error) { return s.inner.Get(ctx, id) }
func Bare(a int)                      { set(a) }
func Chain(a int) int                 { return load(a).Len() }
func Sum(a, b int) int                { return a + b }
func Two(a int) int {
	log(a)
	return get(a)
}
`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"Get": true, "Bare": true, "Chain": false, "Sum": false, "Two": false}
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
