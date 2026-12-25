package detect

import (
	"testing"

	"github.com/lythka/hao/core/pyjson"
)

func TestCompose_MacBookPro154_FirmwareT2(t *testing.T) {
	tree := realTree(t)
	target, err := tree.Compose(nil, "MacBookPro15,4", false)
	if err != nil {
		t.Fatal(err)
	}
	facts, _ := target.Doc.Get("facts").(*pyjson.Object)
	if facts == nil || facts.Str("firmware") != "t2" {
		t.Fatalf("facts.firmware = %v, want t2", facts)
	}
	if target.Support != Composed && target.Support != Partial {
		t.Fatalf("unexpected support %s", target.Support)
	}
}