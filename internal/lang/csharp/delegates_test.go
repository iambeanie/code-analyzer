package csharp

import "testing"

// A callable that only delegates is one call, returned, awaited or bare, to
// a callee that is not itself a call's result. A chain, a second statement
// or a body that computes is not a delegation.
func TestDelegates(t *testing.T) {
	pf, err := New().Parse([]byte(`class S {
    Task<C> Abandon(string id, R request) =>
        Idempotent(id, request.OperationId, "abandon", new { id }, () => AbandonOnce(id, request));
    int Block(int a) { return inner.Get(a); }
    async Task<int> Awaited(int a) => await inner.GetAsync(a);
    void Bare(int a) { inner.Set(a); }
    List<int> Chain(List<int> xs) => xs.Where(x => x > 0).ToList();
    int Sum(int a, int b) => a + b;
    int Two(int a) { Log(a); return inner.Get(a); }
    int Lambda(int a) => Run(() => { Log(a); return a; });
}
`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"Abandon": true, "Block": true, "Awaited": true, "Bare": true, "Chain": false, "Sum": false, "Two": false, "Lambda": false}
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
