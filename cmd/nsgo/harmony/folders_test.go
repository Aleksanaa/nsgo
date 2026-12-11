package harmony

import (
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// TestFolderBridgeLogic executes the actual ArkTS FolderBridge.ets helpers in
// moejs to verify success/error envelopes and read-size limits.
func TestFolderBridgeLogic(t *testing.T) {
	source, err := templates.ReadFile("templates/entry/src/main/ets/pages/FolderBridge.ets")
	if err != nil {
		t.Fatal(err)
	}
	js := api.Transform(string(source), api.TransformOptions{
		Loader:     api.LoaderTS,
		Format:     api.FormatIIFE,
		GlobalName: "folderbridge",
	})
	if len(js.Errors) > 0 {
		t.Fatal(js.Errors)
	}
	cases := []struct {
		name, expr string
	}{
		{
			"empty directory envelope",
			`folderbridge.folderListOk([]) === '{"ok":true,"entries":[]}'`,
		},
		{
			"populated directory envelope",
			`folderbridge.folderListOk([{n:'a.txt',d:false,s:12},{n:'sub',d:true,s:0}]) === '{"ok":true,"entries":[{"n":"a.txt","d":false,"s":12},{"n":"sub","d":true,"s":0}]}'`,
		},
		{
			"empty file envelope",
			`folderbridge.folderDataOk('') === '{"ok":true,"data":""}'`,
		},
		{
			"non-empty file envelope",
			`folderbridge.folderDataOk('aGVsbG8=') === '{"ok":true,"data":"aGVsbG8="}'`,
		},
		{
			"error envelope preserves message and code",
			`folderbridge.folderError('No such file', 13900002) === '{"ok":false,"err":"No such file","code":13900002}'`,
		},
		{
			"error envelope normalizes empty message and non-finite code",
			`folderbridge.folderError('', NaN) === '{"ok":false,"err":"harmonyos folder error","code":0}'`,
		},
		{
			"zero and cap-boundary sizes allowed",
			`folderbridge.checkFolderReadSize(0) === '' && folderbridge.checkFolderReadSize(folderbridge.MAX_FOLDER_READ_BYTES) === ''`,
		},
		{
			"oversized file rejected with EFBIG",
			`var r = JSON.parse(folderbridge.checkFolderReadSize(folderbridge.MAX_FOLDER_READ_BYTES + 1)); r.ok === false && r.code === 13900024 && r.err.indexOf('file too large') >= 0`,
		},
		{
			"negative and NaN sizes rejected with EINVAL",
			`var a = JSON.parse(folderbridge.checkFolderReadSize(-1)); var b = JSON.parse(folderbridge.checkFolderReadSize(NaN)); a.ok === false && a.code === 13900020 && b.ok === false && b.code === 13900020`,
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

// TestHostWiresFolderEnvelopes verifies Index.ets uses FolderBridge envelopes,
// checks file sizes before allocating an ArrayBuffer, and closes the file
// descriptor in a finally block.
func TestHostWiresFolderEnvelopes(t *testing.T) {
	srcBytes, err := templates.ReadFile("templates/entry/src/main/ets/pages/Index.ets")
	if err != nil {
		t.Fatal(err)
	}
	src := string(srcBytes)
	for _, want := range []string{
		"from './FolderBridge';",
		"folderError('harmonyos host unavailable', 0)",
		"return folderListOk(out);",
		"return folderCatchError(e as Error);",
		"const sizeErr = checkFolderReadSize(st.size);",
		"if (st.size === 0) {",
		"return folderDataOk('');",
		"return folderDataOk(new util.Base64Helper().encodeToStringSync(new Uint8Array(buf, 0, total)));",
		"fs.closeSync(f);",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("Index.ets missing folder bridge wiring %q", want)
		}
	}
}
