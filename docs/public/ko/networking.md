---
title: 네트워킹
description: 네트워크 상태를 따르고, 메인 goroutine 밖에서 데이터를 불러오며, 로컬 서비스를 찾고, 백그라운드에서 다운로드합니다.
group: 플랫폼 기능
order: 68
---

`cx.Env().Network()`는 시스템에 사용 가능한 경로가 있는지(`Online`), 그리고 시스템이 그 경로를 종량제이거나 비용이 많이 드는 것으로 간주하는지(`Expensive`)를 알려 줍니다. 바인딩은 다른 환경 값과 마찬가지로 이를 따릅니다. `cx.OnNetworkChange(func(core.Network))`는 스코프가 살아 있는 동안 변경이 있을 때마다 엔진의 고루틴에서 핸들러를 호출합니다. 시스템의 경로는 특정 서버가 응답하는지에 대해서는 아무것도 알려 주지 않습니다. 연결 상태를 보고할 수 없는 타깃은 기본적으로 온라인이며, 알 수 없는 비용은 기본적으로 false입니다.

오프라인 동작을 테스트하려면 `nsgotest.Environment` 또는 `App.SetEnvironment`를 통해 `core.Environment{Network: &core.Network{Online: false}}`를 설정하세요.

Go 자체의 `net/http`는 시스템의 TLS 및 프록시 설정을 사용해 모든 타깃에서 요청을 보냅니다. 시그널은 엔진의 고루틴에 속하므로, 다른 고루틴에서 받은 응답은 `cx.Post`를 통해 시그널에 전달합니다.

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`cx.Post`는 시그널을 설정할 수 있는 그래프의 고루틴에서 함수를 실행합니다. Android에서는 매니페스트가 인터넷 권한을 요청하며, 이미지 다운로드는 디스크에 자동으로 캐시됩니다.

`core.NewResource`는 소스에서 로드되는 값에 대해 같은 일을 합니다. 페처(fetcher)는 자체 고루틴에서 실행되며, 소스가 바뀌면 다시 로드합니다.

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

`items.Get()`, `items.Err()`, `items.Loading()`은 바인딩이 따르는 시그널입니다. 새 쿼리는 아직 실행 중인 요청을 `ctx`를 통해 취소하므로, 늦게 도착한 응답이 더 새로운 응답을 대체하는 일은 없습니다. `items.Refetch()`는 다시 시도하며, 로드하는 동안 마지막 목록을 유지합니다. `items.Mutate`는 낙관적 업데이트를 위해 값을 즉시 설정합니다.

`core.Suspense`는 콘텐츠가 읽는 리소스가 첫 값을 로드하는 동안 대체 화면을 표시하므로, 화면에 별도의 로딩 플래그가 필요 없습니다.

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

콘텐츠는 기다리는 동안 마운트된 채로 숨겨져 있으므로 값이 도착하면 즉시 표시됩니다. 다시 가져오는(refetch) 동안에는 마지막 값으로 계속 표시됩니다.

## 로컬 서비스 탐색

macOS, iOS, Android, Windows, Linux에서 `cx.AdvertiseService`는 수신 대기 포트와 TXT 속성을 게시합니다. `cx.BrowseServices`는 확인된(resolved) 서비스를 호스트, 포트, TXT 속성과 함께 보고합니다. `Host`는 DNS 호스트 이름이거나 IP 주소일 수 있습니다. 서비스가 사라지면 콜백은 `Removed`가 설정된 상태로 그 서비스를 다시 받습니다. 플랫폼 지원 여부는 `cx.Env().CanDiscoverServices()`로 확인하세요. 두 호출 모두 중지 함수를 반환하며, 스코프가 해제되면 종료됩니다. 플랫폼 오류는 엔진 고루틴에서 비동기로 보고됩니다. Linux는 Avahi를 사용하며, 데몬을 사용할 수 없으면 오류를 보고합니다.

Apple 플랫폼의 Bonjour를 사용하려면 `nsgo.yaml`에 서비스 타입을 선언하고 로컬 네트워크 접근에 대한 설명을 넣으세요. 시스템이 권한 요청 창을 관리하고 사용자의 선택을 기억합니다.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android는 `NsdManager`를 사용합니다. Android 12 이하, 그리고 T Extensions 7 이전의 Android 13에서는 Wi-Fi 탐색에 `CHANGE_WIFI_MULTICAST_STATE`가 필요합니다. 독립 실행형 빌드는 이 권한을 선언합니다. NSGo를 Android 호스트에 임베드한다면 해당 기기를 위해 호스트 매니페스트에 이 권한을 추가하세요. Android의 원시 TXT API(API 37 또는 T Extensions 22)가 없는 기기에서는 게시하는 TXT 값이 유효한 UTF-8이어야 합니다. 탐색 시에는 원시 TXT 값이 보존됩니다. Android 호스트가 API 37 이상을 대상으로 한다면 Android 17 이상에서 `ACCESS_LOCAL_NETWORK`를 선언하고 요청해야 합니다.

헤드리스 테스트에서 탐색 결과를 제공하려면 `nsgotest.LocalServices`를 사용하세요.

## 백그라운드 다운로드

독립 실행형 iOS 및 macOS 앱과 Android에서는 `cx.Download`와 `cx.OnDownloadUpdate`를 사용하세요. 임베드된 Apple 뷰에는 전송 호스트가 없습니다. Android 앱은 `nsgo.yaml`에서 `android.background_downloads: true`를 활성화합니다. 다운로드는 앱이 보이는 동안 사용자 동작으로 시작하세요. 앱이 쓸 수 있고 부모 디렉터리가 존재하는 절대 경로를 저장 위치로 사용하세요.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

전송은 GET을 사용하며 선택적인 요청 헤더를 받습니다. `CertificatePEM`이 서버의 리프 인증서를 고정(pin)하지 않는 한 일반 HTTPS 신뢰 저장소를 사용합니다. 고정을 사용할 때도 호스트 이름이 일치하고 인증서가 유효해야 합니다. 서비스는 해당 URL로부터의 성공 응답을 요구하므로 최종 URL을 사용하세요.

Apple에서 공개 호스트 이름의 자체 서명 인증서를 사용하려면 `apple.info`에 해당 호스트에 대한 App Transport Security 예외가 필요합니다. 전송은 여전히 정확한 인증서 고정, 호스트 이름, 유효성을 확인합니다. 로컬 NAS 연결에는 접근 이유를 설명하는 `NSLocalNetworkUsageDescription`도 필요하며, 정규화되지 않은 호스트나 `.local` 호스트는 `NSAllowsLocalNetworking`을 사용합니다. [Apple의 ATS 설정](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Android 포그라운드 서비스는 액티비티가 화면을 벗어난 뒤에도 계속됩니다. Android의 알림 권한에 따라 진행률 알림을 게시합니다. 진행률은 바이트 수를 사용하며, 전체 크기를 알 때까지 `Total`을 -1로 설정합니다. 성공하면 저장 위치를 원자적으로 대체합니다. `task.Pause()`는 부분 파일을 유지하고, `task.Resume()`은 서버가 검증자(validator)를 제공하면 HTTP 범위 요청을 사용하며, `task.Cancel()`은 부분 파일을 제거합니다.

iOS는 앱이 일시 중단된 동안에도 전송을 계속하는 시스템 백그라운드 URLSession을 사용합니다. 앱은 실행 시 세션에 다시 연결하고, 백그라운드 완료를 확인하기 전에 파일을 게시합니다. macOS 전송은 프로세스 안에서 실행됩니다. Apple 플랫폼은 일시 정지된 다운로드에 네이티브 재개 데이터를 사용하며, 최종 결과가 저장될 때까지 요청 메타데이터를 앱의 비공개 저장소에 보관합니다. 재개할 수 없는 서버라면 전송을 처음부터 다시 시작합니다.

앱이 시작될 때 `OnDownloadUpdate`를 다시 등록하면 활성 작업과 저장된 결과를 볼 수 있습니다. 최종 결과를 처리한 뒤에는 `p.Task.Forget()`을 사용하세요. Android는 예를 들어 포그라운드 전송 시간이 만료되면 서비스를 중지할 수 있습니다. 그러면 앱은 `DownloadInterrupted`를 받습니다. Windows, Linux, tvOS, watchOS, 웹에서는 `Download`가 `ErrDownloadUnavailable`을 반환합니다.
