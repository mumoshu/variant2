package app

import (
	"testing"

	"github.com/zclconf/go-cty/cty"
)

func TestRunEventMixedArgs(t *testing.T) {
	event := RunEvent{Job: "echo", Args: map[string]interface{}{
		"message": "foo",
		"verbose": true,
	}}
	got := event.toCty().GetAttr("args")
	want := cty.ObjectVal(map[string]cty.Value{
		"message": cty.StringVal("foo"),
		"verbose": cty.BoolVal(true),
	})
	if !got.RawEquals(want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestGoToCtyHomogeneousMap(t *testing.T) {
	got, err := goToCty(map[string]interface{}{"a": 1, "b": 2})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Type().Equals(cty.Map(cty.Number)) {
		t.Errorf("unexpected map type: %#v", got.Type())
	}
}
