---
title: 파일과 저장소
description: 사진과 파일을 선택하고 저장하며, 번들 에셋을 읽고, 설정과 데이터를 저장하고, 클라우드로 동기화하고, 비밀 값을 보관합니다.
group: 플랫폼 기능
order: 67
---

## 사진과 파일

`cx.PickImages`는 시스템의 사진 선택기를 표시하고 `core.PickedFile`로 응답하며, 앱은 그 바이트, 이름, 형식, 픽셀 크기를 읽습니다. `cx.TakePhoto`는 플랫폼에 카메라가 있으면 카메라를 표시하며, `cx.Env().CanTakePhoto`가 카메라가 있는지 알려 줍니다. macOS, Windows, Linux에서는 스캐너의 카메라 미리보기를 사진 찍기 버튼과 함께 표시합니다. `cx.ScanCode`는 카메라 미리보기를 열고 처음 읽은 코드로 응답합니다. `ScanOptions.Kinds`가 다른 종류를 요청하지 않으면 QR 코드이며, 사용자가 닫으면 nil로 응답합니다. `cx.Env().CanScanCode`는 플랫폼에 스캐너가 있는지 알려 주며, 카메라가 있는 macOS, iOS, Android 기기, 카메라가 있는 Windows 컴퓨터, Camera 포털과 GStreamer `pipewiresrc`가 있는 Linux 데스크톱, `getUserMedia`와 `BarcodeDetector`가 있는 브라우저가 해당됩니다. 요청한 창이 보이면 macOS는 시트를, Windows와 Linux는 창 위의 모달을, 웹은 페이지 위의 오버레이를 표시합니다. macOS와 iOS에서는 `apple.info`에 `NSCameraUsageDescription`을, Android에서는 `android.permissions`에 `CAMERA`를 넣으세요. Android, Windows, Linux는 PDF417을 제외한 모든 종류를 읽습니다. 코드의 텍스트는 신뢰할 수 없는 입력으로 취급하세요.

tvOS에서 `PickImages`는 이미지 없이 응답하고 `TakePhoto`는 `core.ErrNoCamera`를 반환합니다. NSGo는 Continuity Camera 선택기를 제공하지 않습니다.

테스트에서는 `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto`, `nsgotest.App.ScanCode`가 선택과 촬영에 대해서는 `nsgotest.ImagePick` 레코드를, 스캔에 대해서는 `nsgotest.CodeScan` 레코드를 받고, 시스템 UI 대신 응답합니다. 이 훅은 헤드리스에서도, 지원되는 `nsgo test -target` 호스트에서도 동작합니다. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})`는 카메라가 없는 타깃에 카메라를 제공합니다.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles`는 모든 형식의 파일을 선택하고, `cx.PickDirectories`는 폴더를 `fs.FS`로 선택하며, `cx.SaveFile`은 시스템의 저장 대화상자를 통해 파일이나 바이트를 저장합니다. 두 선택기 모두 `Title`, `Button` 레이블, `Start` 폴더를 받고, `PickFilesOptions.TypesName`은 형식 메뉴의 이름을 지정하므로 앱은 자신의 언어로 선택기를 표시할 수 있습니다. 이는 힌트이며, macOS, Windows, Linux는 이를 따르고, iOS는 `Start`만 따르며, Android와 웹은 전혀 따르지 않습니다. `cx.PickScreenColor`는 `cx.Env().CanPickScreenColor()`가 true인 곳, 즉 macOS, Windows, 데스크톱 Screenshot 포털이 있는 Linux, `EyeDropper`가 있는 브라우저에서 화면 어디에서든 색을 선택합니다.

macOS, Windows, Linux, iOS에서 저장 대화상자를 특정 위치에서 열려면 `core.SaveOptions.Start`를 존재하는 절대 경로 폴더로 설정하세요. 힌트가 비어 있거나 사용할 수 없는 경우, 또는 다른 타깃에서는 시스템이 폴더를 선택합니다.

쓰기 전에 선택된 저장 위치를 검증하려면 `core.SaveOptions.Accept`를 설정하세요. 이 함수는 엔진의 고루틴에서 실행됩니다. 오류를 반환하면 저장 위치는 그대로 유지됩니다. macOS, Windows, 그리고 Linux의 인프로세스 GTK 선택기에서는 대화상자가 그 이유를 표시하고 사용자가 다른 경로를 선택할 수 있게 합니다. 거부된 뒤 취소하면 `saved == false`, 거부된 경로, 오류가 보고됩니다. Android와 Linux 데스크톱 포털에서는 거부가 그 결과로 저장을 완료합니다. Android는 사용자가 폴더를 선택하게 하고, 요청한 파일 이름을 `name` 쿼리 매개변수로 가진 트리 URI를 제공합니다. 승인 후에 문서를 만들고, 성공하면 새 문서의 URI를 보고합니다. 검사가 5초 안에 응답하지 않으면 플랫폼은 쓰기를 포기합니다. iOS와 HarmonyOS는 검사가 필요한 저장에 대해 오류를 보고합니다. 웹에는 저장 위치 경로가 없으므로 일반적인 저장 흐름을 사용합니다.

헤드리스 테스트에서는 `App.PickFiles`, `App.PickDirectories`, `App.SaveFile`이 `nsgotest.FilePick`, `nsgotest.DirectoryPick`, `nsgotest.FileSave` 레코드를 받습니다. 같은 레코드가 `app.FilePicks`, `app.DirectoryPicks`, `app.Saves`에도 있습니다.

### 번들 에셋

앱의 `resources/` 디렉터리 아래에 파일을 두고 `cx.ReadAsset("asset:maps/level.bin", done)`으로 Go에서 읽으세요. 콜백은 읽기가 끝난 뒤 엔진의 고루틴에서 `([]byte, error)`를 받으며, 소유자가 사라지거나 다시 실행되면 버려집니다. 없는 파일을 식별하려면 `errors.Is(err, core.ErrAssetNotFound)`를 사용하세요. 읽기는 파일 전체를 메모리에 로드합니다.

## 저장소

`cx.Storage()`는 앱의 키-값 저장소로, 기기에 보관되며 앱의 모든 그래프가 공유합니다. 읽기는 동기적이며, 계산(computation) 안에서 읽으면 그 계산이 변경 사항을 구독합니다. `SetItem`은 할당량(`core.StorageQuota`, 기본값 5 MiB)을 넘으면 `core.StorageFullError`를 반환합니다. 저장소는 사용자의 어떤 프로그램이든 읽을 수 있는 일반 파일이므로, 토큰과 비밀번호는 대신 [비밀 정보](#비밀-정보)에 보관하세요.

`cx.Store()`는 기반 저장소를 반환합니다. 자체 고루틴에서 플러그인을 실행하는 경우처럼 `core.RootOptions.Storage`로 다른 루트를 만드는 호스트를 위한 것으로, 이렇게 하면 두 루트가 앱의 항목과 기기에 보관된 내용을 공유합니다. 이는 저장소 전체이며, `cx.ProvideStorage`가 앱이 작성하지 않은 코드에 제공하는 파티션이 아닙니다.

자체 영속성을 제공하는 호스트는 `core.StorageBackend`와 함께 `core.NewStore(backend)`를 호출합니다. `Load() (map[string]string, error)`는 한 번 로드하고, `Write(core.StorageChange)`는 변경 사항을 순서대로 받습니다. `change.Op`(`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`)로 분기하고 `change.Key`와 `change.Value`를 사용하세요. 메모리에만 보관하는 저장소라면 `nil`을 전달하세요.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()`는 키를 나열하고, `RemoveItem`은 하나를 삭제하며, `Clear`는 저장소를 비웁니다. `cx.DataDir()`와 `cx.CacheDir()`는 키-값 저장소에 담기에는 너무 큰 파일을 위한 앱의 폴더를 제공합니다. `cx.LogsDir()`는 로그 파일을 위한 플랫폼의 디렉터리를 제공하고, `Scope.ProvideStorage`는 하위 트리에 자체 파티션을 제공합니다.

iOS App Clip과 그 전체 앱은 `app_clip`과 명시적인 `apple.app_group`이 구성되어 있으면 이 데이터 및 저장소 위치를 공유하며, 캐시는 분리된 상태로 유지됩니다. 그룹을 활성화해도 기존 샌드박스 데이터가 이전되지는 않습니다. 구성과 서명은 [App Clip 저장소](building/integration.md#app-clip)에서 다룹니다.

HarmonyOS에서는 `os.ReadFile`, `os.WriteFile`, `os.Rename` 같은 Go 파일 작업이 이 디렉터리들과 `os.TempDir()` 아래에서 동작합니다. 상대 경로는 files 디렉터리에서 시작합니다. 권고(advisory) 파일 잠금과 심볼릭 링크는 사용할 수 없습니다.

### 사용자 폴더

`desktop.UserDir(cx, desktop.DownloadsDir)`는 사용자 폴더 중 하나의 경로를 반환합니다: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir`, `VideosDir`. 매번 시스템에 물어보므로 사용자가 옮긴 폴더도 따라갑니다. macOS에서는 홈 디렉터리의 폴더(동영상은 `Movies`), Windows에서는 OneDrive 폴더를 포함한 알려진 폴더(known folders), Linux에서는 XDG 사용자 디렉터리입니다. 폴더가 아직 존재하지 않을 수도 있습니다. 휴대폰, 웹, HarmonyOS에는 앱이 경로로 접근하는 이런 폴더가 없으며, Linux에서 `user-dirs.dirs`에 빠진 폴더도 마찬가지입니다. 이 경우 `UserDir`는 `core.ErrUserDirUnavailable`을 반환하며, 앱은 대신 `cx.PickDirectories`나 `cx.SaveFile`로 사용자에게 묻습니다.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

테스트는 사용자 폴더를 받지 않습니다. 각 폴더는 테스트 임시 디렉터리 안의 빈 디렉터리이며, `nsgotest.UserDirs(map[core.StandardDir]string{…})`로 고정할 수 있고 지정하지 않은 폴더는 사용할 수 없습니다.

### 크래시 보고서

네이티브 릴리스 빌드는 Go 크래시 트레이스를 `cx.LogsDir()/crashes` 아래에 보관합니다. Apple은 잡히지 않은 Objective-C 예외를, Android는 잡히지 않은 Java 예외를, Windows는 최상위 필터에 도달한 SEH 예외를 기록합니다. 다음 실행 시 `cx.CrashReports()`로 대기 중인 보고서를 나열하세요. 각 보고서에는 그것을 생성한 버전, 빌드, 플랫폼이 표시됩니다. `Open()`을 호출해 진단 텍스트를 읽고 리더를 닫은 다음, 앱이 보고서를 처리했으면 `Acknowledge()`를 호출해 삭제하세요. 이 파일 작업들은 고루틴에서 실행하세요.

## 디스크 공간

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })`는 `cx.DataDir()`가 있는 볼륨을 비동기로 조회하고 엔진 고루틴에서 콜백을 호출합니다. `Total`은 시스템이 보고한 용량, `Available`은 사용자가 요청한 작업에 앱이 사용할 수 있는 공간, `Opportunistic`은 캐시와 프리페치에 사용할 수 있는 공간입니다. 세 값 모두 바이트 단위입니다. 시스템이 해당 수치를 보고하는 경우 `Available`에는 시스템이 필요할 때 회수하는 공간이 포함됩니다. 여유 공간 수치가 하나뿐인 플랫폼은 두 필드 모두에 그 값을 반환합니다. 웹에서 `Total`은 해당 오리진에 대한 브라우저의 예상 저장소 할당량이고 `Available`은 사용되지 않은 부분입니다. 서비스를 사용할 수 없으면 `core.ErrDiskSpaceUnavailable`을 반환합니다.

Apple 빌드는 `nsgo.yaml`의 `apple.privacy.accessed_apis`에 `NSPrivacyAccessedAPICategoryDiskSpace`를 선언해야 합니다. 쓰기 전에 공간을 확인하거나 공간이 부족할 때 파일을 정리하고 그 변화를 사용자가 확인할 수 있다면 `E174.1`을 선언하세요. 사용 가능한 공간을 사용자에게 보여 준다면 `85F4.1`을 선언하세요. 앱은 측정값의 사용 및 공유에 관한 Apple의 제한을 따라야 합니다. 이 카테고리가 없는 빌드는 `core.ErrNotDeclared`를 반환합니다. [Apple이 승인한 사유](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

테스트의 응답은 `nsgotest.DiskSpace(space, err)`로 설정하세요.

## 클라우드 저장소

`cloud` 패키지는 작은 키-값 항목(`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`)과 더 큰 파일 또는 저장 스냅숏(`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`)을 기기 간에 동기화합니다. macOS와 iOS에서는 iCloud Key-Value Store와 ubiquity 문서 컨테이너를, Android에서는 Google Play Games Saved Games를 사용합니다.

모든 작업은 엔진 고루틴에서 콜백을 전달하며, `cx`가 해제되었으면 콜백을 건너뜁니다. `cx.Env().CanUseCloudStorage()`는 클라우드 저장소를 사용할 수 있는지 알려 줍니다. 사용자가 로그아웃했거나, 인타이틀먼트가 없거나, 플랫폼에 네이티브 클라우드 백엔드가 없는 경우(Windows, Linux, 웹) 모든 호출은 `cloud.ErrUnavailable`을 반환하며 쓰기를 조용히 버리는 일은 없습니다.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges`와 `cloud.OnConflict`는 외부의 여러 기기에서 발생한 변경과 버전 충돌을 엔진 고루틴에서 전달하며, `cx`가 해제되면 자동으로 정리됩니다. 충돌한 파일을 읽으면 `*cloud.ConflictError`(`errors.Is(err, cloud.ErrConflict)`와 일치)가 반환됩니다.

`nsgo build`에서 Apple iCloud 인타이틀먼트를 활성화하려면 `nsgo.yaml`에 `cloud:`(또는 `icloud:`) 섹션을 추가하세요.

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

서명 프로필은 요청한 iCloud 기능을 허용해야 합니다. macOS에서는 Mac App Store 빌드(`sign.macos_profile`)만 iCloud를 포함합니다. macOS는 프로비저닝 프로필이 있어야만 iCloud를 허용하기 때문이며, Developer ID 빌드는 경고와 함께 iCloud를 제외합니다. Android에서 클라우드 저장소를 사용하려면 앱에 Play Games Services v2 SDK가 있어야 하고 플레이어가 로그인되어 있어야 합니다.

Steam 같은 데스크톱 스토어에서는 Steam Auto-Cloud가 추가 코드 없이 `cx.DataDir()`를 직접 동기화합니다. 로컬 저장 파일을 계속 그곳에 쓰고 Steam이 디렉터리를 동기화하게 하세요.

테스트에서 `nsgotest`는 각 앱에 격리된 메모리 내 클라우드 저장소를 제공합니다. `nsgotest.CloudAvailable` 또는 `app.SetCloudAvailable`로 사용 가능 여부를 전환하고, `app.SimulateCloudChange`로 외부의 여러 기기에서 일어나는 업데이트를 시뮬레이션하며, `app.SimulateCloudConflict`로 충돌 해결을 테스트하세요.

## 비밀 정보

`cx.Secrets()`는 리프레시 토큰, API 키, 비밀번호를 위한 앱의 보안 저장소입니다. 계정별로 문자열을 `Get`, `Set`, `Delete`하며, 플랫폼이 이를 보호합니다. 없는 계정은 `("", false, nil)`로 읽히고, 웹처럼 플랫폼에 보안 저장소가 없는 경우에는 모든 호출이 `core.ErrSecretsUnavailable`을 반환합니다. NSGo는 절대 일반 저장소로 대체하지 않습니다. 키체인이 사용자에게 묻는 것처럼 시스템이 호출을 대기시킬 수 있으므로, 이 호출들은 엔진의 고루틴 밖에서 실행하고 결과는 `cx.Post`로 넘겨주세요.

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| 플랫폼 | 비밀 정보가 보관되는 곳 |
| --- | --- |
| macOS | 로그인 키체인의 일반 암호: `kSecAttrService`가 서비스, `kSecAttrAccount`가 계정 |
| iOS, tvOS, watchOS | 같은 방식의 키체인 일반 암호 |
| Windows | 대상이 `service/account`인 자격 증명 관리자의 일반 자격 증명, 최대 2560바이트 |
| Linux | `service`와 `account` 속성을 가진 Secret Service(GNOME Keyring, KWallet)의 항목. 세션에서 Secret Service가 실행되지 않으면 사용할 수 없음 |
| Android | Android Keystore의 AES 키로 암호화되어 앱의 비공개 파일에 저장되며 백업에서 제외됨. 읽기 시에는 `expo-secure-store`가 자신의 `SecureStore` `SharedPreferences`에 암호화해 둔 값으로도 대체함 |
| WeChat 미니 프로그램 | 플랫폼이 암호화하는 저장소(`encrypt: true`를 지정한 `wx.setStorage` / `wx.getStorage`, 기본 라이브러리 2.21.3 이상). 이전 기본 라이브러리에서는 사용할 수 없음 |
| 웹, 기타 미니 프로그램 | 사용할 수 없음(`core.ErrSecretsUnavailable`): 브라우저에는 OS가 보호하는 클라이언트 비밀 저장소가 없으며(웹 세션은 서버가 설정하는 `HttpOnly` 쿠키에 보관하세요), QQ, Alipay, Douyin 미니 프로그램에는 암호화 저장소가 없음 |

서비스는 기본적으로 앱의 ID(`core.App().ID`)입니다. 다른 프레임워크에서 옮겨 온 앱은 그 프레임워크가 쓴 항목을 지정해 사용자의 로그인 상태를 유지할 수 있습니다. `Service`, 그리고 Apple 플랫폼에서는 `AccessGroup`과 `Accessible`을 지정합니다. Android에서는 `expo-secure-store`가 `SharedPreferences`에 암호화한 값을 읽으려면 `Service`를 그 `keychainService`(기본값 `"key_v1"`)로 설정하세요. 쓰거나 삭제하면 이전된 항목이 지워집니다. iOS에서 `core.SecretAfterFirstUnlock`은 휴대폰이 잠겨 있는 동안에도 백그라운드 작업이 항목을 읽을 수 있게 하며, `ThisDeviceOnly` 접근성은 항목을 백업에서 제외합니다. macOS에서 `AccessGroup`은 항목을 데이터 보호 키체인으로 옮기며, 이를 위해서는 `keychain-access-groups` 인타이틀먼트에 해당 그룹을 나열한 팀이 서명한 빌드가 필요합니다. 이 인타이틀먼트는 Mac App Store 빌드와 Developer ID 빌드 모두에 대해 `nsgo.yaml`의 `macos.entitlements` 아래에 구성합니다.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest`는 앱의 비밀 정보를 메모리의 `App.Secrets`에 보관하고, `nsgotest.Secrets`로 일부 비밀 정보를 가진 채 테스트를 시작할 수 있으므로 테스트가 컴퓨터의 키체인에 손대는 일은 없습니다.
