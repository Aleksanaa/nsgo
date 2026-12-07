package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nativeext"
	"github.com/nsgo-dev/nsgo/ui"
	"go.yaml.in/yaml/v3"
)

type commandContribution struct {
	ID       string              `yaml:"id"`
	Title    string              `yaml:"title"`
	Callback *nativeext.Callback `yaml:"-"`
}

type panelContribution struct {
	ID          string `yaml:"id"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	ActionLabel string `yaml:"action_label"`
	CommandID   string `yaml:"command_id"`
}

func decodeStrictYAML[T any](data []byte) (T, error) {
	var v T
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	err := dec.Decode(&v)
	return v, err
}

// AppRoot constructs the host desktop application for the manifest at
// manifestPath (or NSGO_EXT_MANIFEST if empty).
func AppRoot(manifestPath string, onHost func(*nativeext.Host, *nativeext.Extension)) func(*core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		if manifestPath == "" {
			manifestPath = os.Getenv("NSGO_EXT_MANIFEST")
		}

		note := core.NewSignal(cx, "NSGo native extensions run in-process")
		commands := core.NewSignalFunc(cx, []commandContribution(nil), slices.Equal)
		panels := core.NewSignalFunc(cx, []panelContribution(nil), slices.Equal)
		result := core.NewSignal(cx, "No command run yet")
		statusText := core.NewSignal(cx, "No manifest configured")
		active := core.NewSignal(cx, false)

		host := nativeext.NewHost(cx, nativeext.HostOptions{})

		// Host-defined command extension point: extensions register declarative
		// metadata plus a C callback; dispatch stays in the host app.
		_ = host.RegisterService("app.commands", "register", nativeext.ServiceOptions{}, func(sctx *nativeext.ServiceContext, req nativeext.ServiceRequest) ([]byte, error) {
			entry, err := decodeStrictYAML[commandContribution](req.Payload)
			if err != nil || entry.ID == "" || !req.HasCallback {
				return nil, fmt.Errorf("invalid command registration")
			}
			_, cb, err := sctx.BindHandle(func() {
				commands.Update(func(list []commandContribution) []commandContribution {
					return slices.DeleteFunc(slices.Clone(list), func(c commandContribution) bool {
						return c.ID == entry.ID
					})
				})
			})
			if err != nil {
				return nil, err
			}
			entry.Callback = cb
			commands.Update(func(list []commandContribution) []commandContribution {
				return append(slices.Clone(list), entry)
			})
			return nil, nil
		})

		// Host-defined UI contribution point: extensions provide pure
		// declarative data; the host renders and owns all NSGo views.
		_ = host.RegisterService("app.ui", "register_panel", nativeext.ServiceOptions{}, func(sctx *nativeext.ServiceContext, req nativeext.ServiceRequest) ([]byte, error) {
			panel, err := decodeStrictYAML[panelContribution](req.Payload)
			if err != nil || panel.ID == "" {
				return nil, fmt.Errorf("invalid panel contribution")
			}
			if _, _, err := sctx.BindHandle(func() {
				panels.Update(func(list []panelContribution) []panelContribution {
					return slices.DeleteFunc(slices.Clone(list), func(p panelContribution) bool {
						return p.ID == panel.ID
					})
				})
			}); err != nil {
				return nil, err
			}
			panels.Update(func(list []panelContribution) []panelContribution {
				return append(slices.Clone(list), panel)
			})
			return nil, nil
		})

		var ext *nativeext.Extension
		updateStatus := func() {
			if ext == nil {
				return
			}
			st := ext.Status()
			active.Set(st.State == nativeext.StateActive)
			statusText.Set(fmt.Sprintf("%s (%s, resident=%t, restart=%t)",
				ext.Descriptor().Name, st.State, st.Resident, st.RestartRequired))
		}

		if manifestPath != "" {
			loaded, err := host.LoadManifest(context.Background(), manifestPath, nativeext.LoadOptions{
				AllowedCapabilities: nativeext.CapLog | nativeext.CapHostService,
			})
			if err != nil {
				statusText.Set("Load failed: " + err.Error())
			} else if err := loaded.Initialize(nil); err != nil {
				statusText.Set("Initialize failed: " + err.Error())
			} else if err := loaded.Activate(); err != nil {
				statusText.Set("Activate failed: " + err.Error())
			} else {
				ext = loaded
				updateStatus()
			}
		}
		if onHost != nil {
			onHost(host, ext)
		}

		runCommand := func(id string) {
			for _, c := range commands.Get() {
				if c.ID == id && c.Callback != nil {
					out, err := c.Callback.Invoke([]byte(note.Get()))
					if err != nil {
						result.Set("Error: " + err.Error())
						return
					}
					result.Set(string(out))
					return
				}
			}
			result.Set("Command unavailable")
		}

		return core.View{
			Style: core.Style{Padding: core.All(24), Gap: 16},
			Children: []core.Node{
				core.Text{TestID: "status", ContentFunc: statusText.Get},
				core.Text{TestID: "note", ContentFunc: note.Get},
				core.Text{TestID: "result", ContentFunc: result.Get},
				core.View{
					Style: core.Style{Direction: core.Row, Gap: 8},
					Children: []core.Node{
						ui.Button{
							TestID: "toggle-ext",
							TextFunc: func() string {
								if active.Get() {
									return "Deactivate"
								}
								return "Activate"
							},
							OnPress: func() {
								if ext == nil {
									return
								}
								if active.Get() {
									_ = ext.Deactivate()
								} else {
									_ = ext.Activate()
								}
								updateStatus()
							},
						},
					},
				},
				core.Each(panels.Get, func(p panelContribution) string { return p.ID },
					func(_ *core.Scope, item func() panelContribution, _ func() int) core.Node {
						p := item()
						return core.View{
							TestID: "panel-" + p.ID,
							Style:  core.Style{Padding: core.All(12), Gap: 8},
							Children: []core.Node{
								core.Text{TestID: "panel-title-" + p.ID, Content: p.Title},
								core.Text{Content: p.Description},
								ui.Button{
									TestID:  "panel-action-" + p.ID,
									Text:    p.ActionLabel,
									OnPress: func() { runCommand(p.CommandID) },
								},
							},
						}
					},
				),
			},
		}
	}
}

func Root(cx *core.Scope) core.Node {
	return AppRoot("", nil)(cx)
}

func main() {
	nsgo.Run(Root)
}
