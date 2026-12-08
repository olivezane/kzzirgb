package kb

import "testing"

func TestAllModels(t *testing.T) {
	c := LoadConfig()
	if len(c.PIDs) != 56 {
		t.Fatalf("%d PIDs", len(c.PIDs))
	}
	for _, p := range c.PIDs {
		m, err := LoadModel(p)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Keys) == 0 {
			t.Errorf("%04X: no keys", p)
		}
		if m.Picture("keyimg.png") == nil {
			t.Errorf("%04X: no picture", p)
		}
		if m.LoadEffect("audiobar") == nil {
			t.Errorf("%04X: no audiobar", p)
		}
	}
}

// The default layer of the K75V2 as the original driver wrote it.
var k75v2Layer0 = map[int]uint32{
	0: 0x29, 1: 0x35, 2: 0x2b, 3: 0x39, 4: 0x00020000, 5: 0x00010000, 7: 0x1e, 8: 0x14, 9: 0x04, 10: 0x1d,
	11: 0x00080000, 12: 0x3a, 17: 0x00040000, 35: 0x2c, 53: 0x00400000, 59: 0x0d000000, 65: 0x00100000,
	79: 0x2a, 81: 0x28, 82: 0x00200000, 83: 0x50, 84: 0x4c, 88: 0x52, 89: 0x51, 95: 0x4f,
}

func TestK75V2Defaults(t *testing.T) {
	m, err := LoadModel(0x0253)
	if err != nil {
		t.Fatal(err)
	}
	if m.Fw != 1 || len(m.Keys) != 82 && len(m.Keys) != 84 {
		t.Logf("fw %d keys %d", m.Fw, len(m.Keys))
	}
	for idx, want := range k75v2Layer0 {
		k := m.KeyByIndex(idx)
		if k == nil {
			t.Errorf("no key at %d", idx)
			continue
		}
		if got := k.Default.Uint32(); got != want {
			t.Errorf("key %d (%s): %08x, want %08x", idx, k.Name, got, want)
		}
	}
	if len(m.FN1) == 0 || len(m.FN2) == 0 {
		t.Error("no FN layers")
	}
	if s := Strings("sc"); s["tc_eft1"] == "" || s["tc_kbin1"] == "" {
		t.Error("strings")
	}
	t.Logf("keys %d, led opts %d, game groups %v", len(m.Keys), len(m.LedOpts), m.GameGroupKeys(0))
}
