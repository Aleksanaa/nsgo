---
title: 테스트
description: 창 없이 또는 네이티브 창에서, 사용자가 쓰는 방식대로 앱을 테스트합니다.
group: 툴체인
order: 56
---

## 테스트

`nsgotest`는 창 없이 앱을 시작합니다. 테스트는 텍스트, 역할, 테스트 ID로 컨트롤을 찾아 사람처럼 사용합니다.

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

같은 테스트를 실제 플랫폼에서 실행하려면 `TestMain`이 `nsgotest.Main`을 호출해야 합니다. 테스트 전후의 준비와 정리에는 `MainFunc`를 씁니다.

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

함수로 시작하는 앱 `nsgo.Run(func(app *core.Scope) {...})`은 `nsgotest.StartApp`으로 테스트합니다. 에이전트가 [테스트를 기록](debugging.md#테스트-기록)하게 할 수도 있습니다.

## 뷰 찾기

| 선택자 | 찾는 것 |
| --- | --- |
| `text:Save` | 그 텍스트를 보여 주는 뷰 |
| `id:save` | 뷰의 `TestID` |
| `role:header Inbox` | 이름이 있는 역할 |
| `label:Delete` | 접근성 레이블 |
| `id:list >> text:Milk` | 다른 일치 항목 안에서 |

`app.Find`는 유일한 일치 항목을 반환하고, `app.Exists`는 존재를 확인하고, `app.Texts`는 텍스트를 나열합니다.

## 단계

- **누르기와 입력**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **포인터**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **포커스**: `Focus` 다음 `Key("Return")`.
- **메뉴와 알림**: `ChooseMenu`, `ChoosePopup`. `Alerts()`는 알림을 나열하고 `Answer`는 동작을 고릅니다. 답하지 않은 알림에는 취소가 선택됩니다.
- **창**: `Surfaces()`는 창, 패널, 트레이 아이콘을 나열하고, `Surface("title:Settings")`는 그중 하나를 조작합니다. `CloseWindow`와 `RequestQuit`로 닫기를 테스트합니다.
- **시스템**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut`, 그리고 앱이 보낸 요청(`app.Shares` 등).
- **게임 컨트롤러**: `ConnectGamepad`, `SetGamepadButton`, `SetGamepadAxis`.
- **앱 쪽에서**: `app.Post(fn)`은 앱의 고루틴에서 코드를 실행합니다.

각 단계는 앱이 안정되고 애니메이션이 끝날 때까지 기다립니다.

### 가짜 구현

- `nsgotest.NewHTTPTransport`는 프로세스 안에서 HTTP 요청에 답하며, 창 없이도 웹에서도 동작합니다.
- `nsgotest.Storage`는 저장된 데이터로 시작하고, `nsgotest.Environment`는 플랫폼, 외형, 형태 등을, `nsgotest.Locale`과 `nsgotest.Idiom`은 하나만 설정합니다.
- 창 없는 실행은 기본적으로 휴대폰 형태입니다. 데스크톱 레이아웃에는 `nsgotest.Idiom(core.IdiomDesktop)`을 넘깁니다.

## 시간

앱은 2026-01-01부터 시작하는 테스트 시계로 돌아가며, 테스트가 움직일 때만 흐릅니다. `app.Advance(d)`는 기한이 된 타이머를 실행하고, `app.FastForward(d)`는 한 번에 건너뜁니다.

- 테스트가 시간을 움직일 수 있도록 앱에서는 `time.Now()` 대신 `cx.Now()`와 `cx.WallTime()`을 쓰세요.
- 다른 고루틴의 작업은 `app.WaitFor`, `WaitForGone`, `WaitUntil`로 기다립니다. 타임아웃은 실제 시간입니다.
- `nsgotest.WallTime(t0)`은 날짜에 따라 달라지는 화면을 위해 오늘 날짜를 정합니다.
- `nsgotest.ManualFrames()`는 애니메이션을 멈춰 `Advance`로 중간 상태를 볼 수 있게 합니다.

## 테스트 실행

```sh
nsgo test
```

- `-run`은 테스트를 고르고, `-failfast`는 첫 실패에서 멈춥니다.
- `-junit report.xml`은 보고서를 쓰고, `-trace`는 각 단계의 업데이트를 출력합니다.
- `-bench`는 벤치마크를, `-json`은 `go test`의 출력을 그대로 전달합니다.
- `nsgo test . ./cmd/...`는 패키지 패턴을 받으며, 없으면 아래 모든 것을 테스트합니다.
- `--` 뒤의 플래그는 `go test`로 갑니다: `nsgo test ./pkg -- -count=3`.
- 경로 앞의 `-timeout 20m`은 Go의 패키지별 제한 시간을 설정하며, `-timeout 0`은 제한을 끕니다. 생략하면 Go의 기본값을 사용합니다. 경로 뒤에 `-- -timeout=30m`을 쓰면 그 값이 우선합니다.
- 퍼징: `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

시그널과 스코프는 앱의 고루틴에서만 다루고, 작업 고루틴에서는 `cx.Post`를 쓰세요. 위반은 테스트가 잡아냅니다.

## 플랫폼에서 실행

같은 테스트를 실제 창에서 플랫폼의 입력으로 실행합니다.

```sh
nsgo test -target macos
```

타깃: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android`, 또는 `all`.

- `app.Screenshot("en/library")`는 `.nsgo/test/screenshots/<target>/`에 PNG를 저장하고, `app.Capture()`는 이미지를 반환합니다.
- 테스트 창은 작업 중인 앱의 포커스를 빼앗지 않습니다. 필요하면 `-activate`로 허용합니다.
- 휴대폰에서는 테스트가 앱 옆에 설치되고 끝나면 제거됩니다.
- `-timeout`은 각 테스트의 기한이며 기본 3분입니다.
- `-env KEY=VALUE`는 휴대폰에서도 테스트에 환경 변수를 넘깁니다.
- `nsgotest.Measure()`는 속도를 재기 위해 실제 시계로 실행하고, `app.Mark`는 측정값에 이름을 붙이고, `nsgotest.ProcessMemory()`는 메모리를 읽습니다.
- 웹 뷰 안에서는 `page.SendInput(core.WebClick(...))`이 실제 클릭과 키를 보냅니다. `Env.CanSendWebInput`으로 지원 여부를 압니다.

NSGo의 플래그는 디렉터리 앞에 둡니다: `nsgo test -target web ./app`.

## 창 없는 그리기

`nsgotest.Render`는 캔버스가 기록한 그림을 창 없이 이미지로 만들어 픽셀을 비교하게 합니다.

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()`은 데스크톱에서 시스템의 실제 글자 측정을 씁니다.
- `GPUReadPixels`는 GPU 뷰의 픽셀을 읽습니다. 소프트웨어 GPU는 같은 아키텍처에서 정확히 일치하므로, 기기 사이에서 비교할 때는 약간의 허용 오차를 두세요.
- `nsgotest.NoGPU()`는 GPU가 없을 때의 대체 동작을 테스트합니다.
- `nsgotest.TranslateShader`는 셰이더가 모든 백엔드용으로 컴파일되는지 확인합니다.

## 위젯과 라이브 액티비티

`nsgotest.Widgets(true)`는 앱이 게시한 것을 기록하고, `app.Widgets()`로 타임라인을 읽습니다. `nsgotest.LiveActivities(true)`는 라이브 액티비티를 기록하고, `app.LiveActivities()`로 읽습니다. `false`를 넘기면 쓸 수 없는 경우를 테스트합니다.

## 미디어 보고

`app.Play(selector, core.VideoInfo{Duration: time.Second})`는 비디오 로딩 완료를 보고합니다. `app.NowPlaying()`은 앱이 시스템 미디어 컨트롤에 게시한 것을 읽고, `app.MediaCommand`는 거기에 명령을 보냅니다.

## TSX 테스트

NSGo TSX 앱의 `*.test.tsx` 파일은 Go 테스트와 함께 실행됩니다. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)를 보세요.
