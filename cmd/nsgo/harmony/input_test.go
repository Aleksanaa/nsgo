package harmony

import (
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// TestInputLimitsLogic runs the actual ArkTS InputLimits.ets helpers in the JS
// VM to verify UTF-16 MaxLength capping (preserving surrogate pairs) and
// PasteBehavior dispatch/preventDefault decisions.
func TestInputLimitsLogic(t *testing.T) {
	source, err := templates.ReadFile("templates/entry/src/main/ets/pages/InputLimits.ets")
	if err != nil {
		t.Fatal(err)
	}
	js := api.Transform(string(source), api.TransformOptions{
		Loader:     api.LoaderTS,
		Format:     api.FormatIIFE,
		GlobalName: "limits",
	})
	if len(js.Errors) > 0 {
		t.Fatal(js.Errors)
	}
	cases := []struct {
		name, expr string
	}{
		{
			"clipUTF16 basic and boundary",
			`limits.clipUTF16('1234567890', 6) === '123456' && limits.clipUTF16('abc', 6) === 'abc' && limits.clipUTF16('abc', 0) === '' && limits.clipUTF16('abc', -1) === ''`,
		},
		{
			"clipUTF16 preserves surrogate pair",
			`limits.clipUTF16('1234😀ab', 6) === '1234😀' && limits.clipUTF16('1234😀ab', 5) === '1234' && limits.clipUTF16('😀', 1) === '' && limits.clipUTF16('😀', 2) === '😀'`,
		},
		{
			"canInsertInput readonly blocks",
			`limits.canInsertInput(true, '', 0, 0, 0, 'a', 0) === false && limits.canInsertInput(true, '', 0, 0, 0, 'a', 6) === false`,
		},
		{
			"canInsertInput unlimited allows",
			`limits.canInsertInput(false, '123456', 6, 6, 6, '7', 0) === true && limits.canInsertInput(false, '123456', 6, 6, 6, '', 6) === true`,
		},
		{
			"canInsertInput caps at maxLength and counts surrogate pair as two",
			`limits.canInsertInput(false, '123456', 6, 6, 6, '7', 6) === false && limits.canInsertInput(false, '12345', 5, 5, 5, '😀', 6) === false && limits.canInsertInput(false, '1234', 4, 4, 4, '😀', 6) === true && limits.canInsertInput(false, '1234', 4, 4, 4, '😀ab', 6) === true`,
		},
		{
			"canInsertInput accounts for replaced selection at matching offset",
			`limits.canInsertInput(false, '123456', 2, 4, 2, 'X', 6) === true && limits.canInsertInput(false, '123456', 4, 2, 2, 'ABCD', 6) === true && limits.canInsertInput(false, '123456', 2, 4, 6, 'X', 6) === false`,
		},
		{
			"canInsertInput handles over-cap programmatic value",
			`limits.canInsertInput(false, '12345678', 8, 8, 8, '9', 6) === false && limits.canInsertInput(false, '12345678', 0, 8, 0, 'abcdef', 6) === true`,
		},
		{
			"clampInputText unlimited and within cap",
			`JSON.stringify(limits.clampInputText('abc', 'abcdefghij', 0)) === '{"text":"abcdefghij","caret":10}' && JSON.stringify(limits.clampInputText('123', '123456', 6)) === '{"text":"123456","caret":6}'`,
		},
		{
			"clampInputText clips paste past cap from empty and middle",
			`JSON.stringify(limits.clampInputText('', '1234567890', 6)) === '{"text":"123456","caret":6}' && JSON.stringify(limits.clampInputText('123456', '1234567', 6)) === '{"text":"123456","caret":6}' && JSON.stringify(limits.clampInputText('123456', '123X456', 6)) === '{"text":"123456","caret":3}' && JSON.stringify(limits.clampInputText('123456', '12ABCD56', 6)) === '{"text":"12AB56","caret":4}'`,
		},
		{
			"clampInputText surrogate pair counts as two and never splits on shared surrogate",
			`JSON.stringify(limits.clampInputText('12345', '12345😀', 6)) === '{"text":"12345","caret":5}' && JSON.stringify(limits.clampInputText('1234', '1234😀ab', 6)) === '{"text":"1234😀","caret":6}' && JSON.stringify(limits.clampInputText('1234😀', '1234😁x', 6)) === '{"text":"1234😁","caret":6}' && JSON.stringify(limits.clampInputText('a\uD83D\uDE00', 'b\uD83E\uDE00c', 3)) === '{"text":"b\uD83E\uDE00","caret":3}'`,
		},
		{
			"clampInputText allows deletion and blocks insertion on over-cap programmatic value",
			`JSON.stringify(limits.clampInputText('12345678', '1234567', 6)) === '{"text":"1234567","caret":7}' && JSON.stringify(limits.clampInputText('12345678', '123456789', 6)) === '{"text":"12345678","caret":8}'`,
		},
		{
			"decideInputPaste matches PasteInsert and PasteReport",
			`JSON.stringify(limits.decideInputPaste(false, false, 0)) === '{"dispatch":true,"preventDefault":false}' && JSON.stringify(limits.decideInputPaste(false, false, 1)) === '{"dispatch":true,"preventDefault":true}' && JSON.stringify(limits.decideInputPaste(true, false, 0)) === '{"dispatch":false,"preventDefault":true}' && JSON.stringify(limits.decideInputPaste(false, true, 0)) === '{"dispatch":false,"preventDefault":true}'`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vm := jsvm.New()
			if _, err := vm.RunString(string(js.Code)); err != nil {
				t.Fatal(err)
			}
			res, err := vm.RunString(tc.expr)
			if err != nil || !res.ToBoolean() {
				t.Fatalf("%s: result %v, err %v", tc.expr, res, err)
			}
		})
	}
}

// TestHostWiresInputLimitsAndPaste checks that Index.ets reads MaxLength (o[24])
// and PasteBehavior (o[25]) from the "in" op, enforces UTF-16 length caps in
// onWillInsert/onChange, and wires onPaste with EventPaste dispatch and
// event.preventDefault().
func TestHostWiresInputLimitsAndPaste(t *testing.T) {
	data, err := templates.ReadFile("templates/entry/src/main/ets/pages/Index.ets")
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	for _, want := range []string{
		"import { canInsertInput, clampInputText, decideInputPaste } from './InputLimits';",
		"maxLength: number = 0;",
		"pasteBehavior: number = 0;",
		"o.length > 24 ? (o[24] as number) : 0",
		"o.length > 25 ? (o[25] as number) : 0",
		".onWillInsert((info: InsertValue): boolean => canInsertInput(",
		".onPaste((value: string, event?: PasteEvent) => {",
		"decideInputPaste(v.disabled || v.propDisabled, v.readonly, v.pasteBehavior)",
		"event.preventDefault()",
		"host.send('paste', v.id, 0, 0, value)",
		"clampInputText(prev, t, v.maxLength)",
		"control.caretPosition(caret)",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("Index.ets missing input limits/paste wiring %q", want)
		}
	}
}
