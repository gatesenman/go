package codec

import (
	"encoding/hex"
	"reflect"
	"testing"
)

func TestCborDuplicateKeyIndefBstrThenArray459(t *testing.T) {
	// CBOR map with duplicate key 3: first indefinite bstr "aabb", then indefinite array [1, 2].
	raw, err := hex.DecodeString("a30127035f426161426262ff039f0102ff")
	if err != nil {
		t.Fatal(err)
	}
	var h CborHandle
	var out any
	if err := NewDecoderBytes(raw, &h).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	m, ok := out.(map[interface{}]interface{})
	if !ok {
		t.Fatalf("unexpected type %T: %#v", out, out)
	}

	var got any
	for k, v := range m {
		switch x := k.(type) {
		case uint64:
			if x == 3 {
				got = v
			}
		case int64:
			if x == 3 {
				got = v
			}
		case int:
			if x == 3 {
				got = v
			}
		}
	}
	if got == nil {
		t.Fatalf("missing key 3 in %#v", out)
	}
	if _, isBytes := got.([]byte); isBytes {
		t.Fatalf("duplicate key left stale []byte %#v; want array [1 2]", got)
	}
	rv := reflect.ValueOf(got)
	if rv.Kind() != reflect.Slice {
		t.Fatalf("got %T %#v; want slice", got, got)
	}
	if rv.Len() != 2 {
		t.Fatalf("got len=%d value %#v; want len 2", rv.Len(), got)
	}
	for i, want := range []uint64{1, 2} {
		el := rv.Index(i).Interface()
		switch x := el.(type) {
		case uint64:
			if x != want {
				t.Fatalf("elem[%d]=%v; want %d", i, el, want)
			}
		case int64:
			if uint64(x) != want {
				t.Fatalf("elem[%d]=%v; want %d", i, el, want)
			}
		case uint8, int, int8, int32, uint32:
			if reflect.ValueOf(el).Convert(reflect.TypeOf(uint64(0))).Uint() != want {
				t.Fatalf("elem[%d]=%v; want %d", i, el, want)
			}
		default:
			t.Fatalf("elem[%d] unexpected type %T (%v)", i, el, el)
		}
	}
}
