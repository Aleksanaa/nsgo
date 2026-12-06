package driver

import "testing"

func TestShaderPictureSlot(t *testing.T) {
	var nilShader *Shader
	if got := nilShader.PictureSlot(0); got != -1 {
		t.Fatalf("nil shader PictureSlot(0) = %d, want -1", got)
	}
	if got := (&Shader{}).PictureSlot(0); got != -1 {
		t.Fatalf("nil program PictureSlot(0) = %d, want -1", got)
	}

	wgslProg := &ShaderProgram{WGSL: true}
	kageProg := &ShaderProgram{WGSL: false}

	cases := []struct {
		name string
		sh   *Shader
		want [5]int // slots 0..3 and out-of-range 4
	}{
		{"wgsl fill", &Shader{Program: wgslProg, Role: ShaderFill}, [5]int{0, 1, 2, 3, -1}},
		{"wgsl effect", &Shader{Program: wgslProg, Role: ShaderEffect}, [5]int{0, 1, 2, 3, -1}},
		{"wgsl screen", &Shader{Program: wgslProg, Role: ShaderScreen}, [5]int{0, 1, 2, 3, -1}},
		{"wgsl transition", &Shader{Program: wgslProg, Role: ShaderTransition}, [5]int{0, 1, 2, 3, -1}},
		{"wgsl nav", &Shader{Program: wgslProg, Role: ShaderNav}, [5]int{0, 1, 2, 3, -1}},
		{"kage fill", &Shader{Program: kageProg, Role: ShaderFill}, [5]int{-1, -1, -1, -1, -1}},
		{"kage effect", &Shader{Program: kageProg, Role: ShaderEffect}, [5]int{0, -1, -1, -1, -1}},
		{"kage screen", &Shader{Program: kageProg, Role: ShaderScreen}, [5]int{0, -1, -1, -1, -1}},
		{"kage transition", &Shader{Program: kageProg, Role: ShaderTransition}, [5]int{2, 3, -1, -1, -1}},
		{"kage screen transition", &Shader{Program: kageProg, Role: ShaderScreenTransition}, [5]int{2, 3, -1, -1, -1}},
		{"kage nav", &Shader{Program: kageProg, Role: ShaderNav}, [5]int{2, 3, -1, -1, -1}},
	}
	for _, tc := range cases {
		if got := tc.sh.PictureSlot(-1); got != -1 {
			t.Errorf("%s PictureSlot(-1) = %d, want -1", tc.name, got)
		}
		for i, want := range tc.want {
			if got := tc.sh.PictureSlot(i); got != want {
				t.Errorf("%s PictureSlot(%d) = %d, want %d", tc.name, i, got, want)
			}
		}
	}
}
