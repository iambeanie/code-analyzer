package typescript

import "testing"

// A callable that only delegates is one call, returned, awaited or bare, to
// a callee that is not itself a call's result. A chain, a second statement
// or a body that computes is not a delegation.
func TestDelegates(t *testing.T) {
	pf, err := New().Parse([]byte(`export function get(id: string) { return inner.get(id); }
export const arrow = (id: string) => inner.get(id, () => other(id));
export async function awaited(id: string) { return await inner.get(id); }
export const chain = (xs: number[]) => xs.filter(x => x > 0).map(x => x * 2);
export const sum = (a: number, b: number) => a + b;
export function two(id: string) { log(id); return inner.get(id); }
`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"get": true, "arrow": true, "awaited": true, "chain": false, "sum": false, "two": false}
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
