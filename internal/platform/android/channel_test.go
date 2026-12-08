package android

import "testing"

func TestReadEnvironmentInstallChannel(t *testing.T) {
	buildEnvPacket := func() []byte {
		var w writer
		w.points(0) // safe area
		w.points(0)
		w.points(0)
		w.points(0)
		w.points(0) // keyboard
		w.u32(250)  // keyboard duration
		w.byte(0)   // flags
		w.byte(0)   // caps
		w.byte(0)   // caps2
		w.float(1)  // font scale
		w.float(2)  // pixel ratio
		w.byte(0)   // idiom
		w.str("zh-CN")
		w.str("Phone")
		w.str("Model")
		w.points(56)
		w.points(96)
		w.u32(34)
		w.byte(1) // thermal
		w.byte(1) // power save
		return w.buf
	}

	t.Setenv(installChannelEnv, "")
	if got := readEnvironment(&reader{buf: buildEnvPacket()}).InstallChannel; got != "" {
		t.Fatalf("unset channel = %q, want empty", got)
	}

	t.Setenv(installChannelEnv, " appgallery ")
	if got := readEnvironment(&reader{buf: buildEnvPacket()}).InstallChannel; got != "appgallery" {
		t.Fatalf("InstallChannel = %q, want appgallery", got)
	}
}
