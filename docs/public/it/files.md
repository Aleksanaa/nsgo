---
title: File e archiviazione
description: Scegliere e salvare foto e file, leggere le risorse incluse, salvare impostazioni e dati, sincronizzare tramite cloud e conservare segreti.
group: Funzionalità di piattaforma
order: 67
---

## Foto e file

`cx.PickImages` mostra il selettore di foto del sistema e risponde con dei `core.PickedFile`, di cui l'app legge byte, nome, tipo e dimensioni in pixel. `cx.TakePhoto` mostra la fotocamera dove la piattaforma ne ha una; `cx.Env().CanTakePhoto` indica se c'è. Su macOS, Windows e Linux mostra l'anteprima della fotocamera dello scanner con un pulsante Scatta foto. `cx.ScanCode` apre un'anteprima della fotocamera e risponde con il primo codice che legge, un codice QR a meno che `ScanOptions.Kinds` non ne chieda altri, oppure nil quando l'utente la chiude; `cx.Env().CanScanCode` indica se la piattaforma ha uno scanner, su dispositivi macOS, iOS e Android con fotocamera, macchine Windows che ne hanno una, desktop Linux con il portale Camera e `pipewiresrc` di GStreamer, e browser con `getUserMedia` e `BarcodeDetector`. macOS presenta un foglio quando la finestra richiedente è visibile, Windows e Linux una finestra modale sopra la finestra, e il web un overlay sopra la pagina. Inserisci `NSCameraUsageDescription` in `apple.info` per macOS e iOS, e `CAMERA` in `android.permissions` per Android. Android, Windows e Linux leggono tutti i tipi tranne PDF417. Tratta il testo del codice come input non attendibile.

Su tvOS, `PickImages` risponde senza immagini e `TakePhoto` restituisce `core.ErrNoCamera`; NSGo non fornisce il selettore di Continuity Camera.

Nei test, `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` e `nsgotest.App.ScanCode` ricevono record `nsgotest.ImagePick` per selezioni e scatti e record `nsgotest.CodeScan` per le scansioni, e rispondono al posto dell'interfaccia di sistema. Gli hook funzionano in modalità headless e con gli host `nsgo test -target` supportati. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` dà una fotocamera a un target che non ne ha.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` seleziona file di qualsiasi tipo, `cx.PickDirectories` seleziona cartelle come `fs.FS`, e `cx.SaveFile` salva un file o dei byte tramite la finestra di salvataggio del sistema. Entrambi i selettori accettano un `Title`, un'etichetta `Button` e una cartella `Start`, e `PickFilesOptions.TypesName` dà il nome al menu dei tipi, così un'app può mostrarli nella propria lingua; sono suggerimenti, che macOS, Windows e Linux seguono, iOS solo per `Start`, e Android e il web per niente. `cx.PickScreenColor` preleva un colore in qualsiasi punto dello schermo dove `cx.Env().CanPickScreenColor()` è true: macOS, Windows, Linux con il portale desktop Screenshot e browser con `EyeDropper`.

Imposta `core.SaveOptions.Start` su una cartella assoluta esistente per aprire lì la finestra di salvataggio su macOS, Windows, Linux e iOS. Con un suggerimento vuoto o inutilizzabile, o su altri target, è il sistema a scegliere la cartella.

Imposta `core.SaveOptions.Accept` per convalidare la destinazione scelta prima di scrivere. Viene eseguito sulla goroutine del motore. Restituire un errore lascia intatta la destinazione. Su macOS, Windows e nel selettore GTK in-process su Linux, la finestra di dialogo mostra il motivo e permette all'utente di scegliere un altro percorso. Annullare dopo un rifiuto riporta `saved == false`, il percorso rifiutato e l'errore. Su Android e nel portale desktop di Linux, un rifiuto completa il salvataggio con quel risultato. Android permette all'utente di scegliere una cartella e fornisce un URI di albero con il nome di file richiesto come parametro di query `name`. Crea il documento dopo l'approvazione e, in caso di successo, riporta l'URI del nuovo documento. La piattaforma abbandona la scrittura se il controllo non risponde entro cinque secondi. iOS e HarmonyOS riportano un errore per i salvataggi che richiedono un controllo. Il web non ha un percorso di destinazione e usa il suo normale flusso di salvataggio.

Nei test headless, `App.PickFiles`, `App.PickDirectories` e `App.SaveFile` ricevono record `nsgotest.FilePick`, `nsgotest.DirectoryPick` e `nsgotest.FileSave`. Gli stessi record si trovano in `app.FilePicks`, `app.DirectoryPicks` e `app.Saves`.

### Asset inclusi

Metti i file nella cartella `resources/` dell'app e usa `cx.ReadAsset("asset:maps/level.bin", done)` per leggerli da Go. Il callback riceve `([]byte, error)` sulla goroutine del motore dopo la lettura e viene scartato se il suo proprietario scompare o viene eseguito di nuovo. Usa `errors.Is(err, core.ErrAssetNotFound)` per riconoscere i file mancanti. La lettura carica l'intero file in memoria.

## Archiviazione

`cx.Storage()` è l'archivio chiave-valore dell'app, conservato sul dispositivo e condiviso da tutti i grafi dell'app. Le letture sono sincrone, e una lettura all'interno di un calcolo lo sottoscrive alle modifiche; `SetItem` restituisce un `core.StorageFullError` oltre la quota (`core.StorageQuota`, 5 MiB per impostazione predefinita). È un semplice file che qualsiasi programma dell'utente può leggere, quindi conserva token e password nei [segreti](#segreti).

`cx.Store()` restituisce l'archivio sottostante, per un host che crea un'altra radice con `core.RootOptions.Storage`, come uno che esegue un plugin su una goroutine propria: entrambe le radici condividono allora le voci dell'app e ciò che è conservato sul dispositivo. È l'intero archivio, non la partizione che `cx.ProvideStorage` dà al codice non scritto dall'app.

Un host che fornisce la propria persistenza chiama `core.NewStore(backend)` con un `core.StorageBackend`: `Load() (map[string]string, error)` carica una volta, e `Write(core.StorageChange)` riceve le modifiche in ordine. Fai uno switch su `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) e usa `change.Key` e `change.Value`. Passa `nil` per un archivio tenuto solo in memoria.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` elenca le chiavi, `RemoveItem` ne elimina una e `Clear` svuota l'archivio. `cx.DataDir()` e `cx.CacheDir()` forniscono le cartelle dell'app per i file per cui l'archivio chiave-valore è troppo piccolo; `cx.LogsDir()` fornisce la cartella della piattaforma per i file di log, e uno `Scope.ProvideStorage` dà a un sottoalbero una partizione propria.

Un App Clip iOS e la sua app completa condividono questi percorsi di dati e archiviazione quando sono configurati `app_clip` e un `apple.app_group` esplicito; le loro cache restano separate. Abilitare il gruppo non migra i dati esistenti della sandbox. [Archiviazione degli App Clip](building/integration.md#app-clip) tratta configurazione e firma.

Su HarmonyOS, le operazioni sui file di Go come `os.ReadFile`, `os.WriteFile` e `os.Rename` funzionano in queste cartelle e in `os.TempDir()`. I percorsi relativi partono dalla cartella dei file. I lock consultivi sui file e i collegamenti simbolici non sono disponibili.

### Le cartelle dell'utente

`desktop.UserDir(cx, desktop.DownloadsDir)` restituisce il percorso di una delle cartelle dell'utente: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` o `VideosDir`. Lo chiede al sistema ogni volta, così segue una cartella che l'utente ha spostato: le cartelle nella directory home su macOS (`Movies` per i video), le cartelle note su Windows, incluse quelle di OneDrive, e le directory utente XDG su Linux. La cartella potrebbe non esistere ancora. I telefoni, il web e HarmonyOS non hanno cartelle di questo tipo raggiungibili da un'app tramite percorso, né le ha Linux per una cartella che `user-dirs.dirs` tralascia: `UserDir` restituisce `core.ErrUserDirUnavailable`, e l'app chiede invece all'utente con `cx.PickDirectories` o `cx.SaveFile`.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

I test non ricevono mai le cartelle dell'utente: ciascuna è una directory vuota all'interno di quella temporanea del test, e `nsgotest.UserDirs(map[core.StandardDir]string{…})` le fissa, mentre una cartella tralasciata risulta non disponibile.

### Rapporti di crash

Le build native di release conservano le tracce dei crash di Go in `cx.LogsDir()/crashes`. Apple registra le eccezioni Objective-C non gestite, Android registra le eccezioni Java non gestite, e Windows registra le eccezioni SEH che raggiungono il suo filtro di primo livello. Elenca i rapporti in sospeso all'avvio successivo con `cx.CrashReports()`. Ogni rapporto identifica la versione, la build e la piattaforma che lo hanno prodotto. Chiama `Open()` per leggere il testo diagnostico, chiudi il reader, poi chiama `Acknowledge()` per eliminare il rapporto quando l'app lo ha elaborato. Esegui queste operazioni sui file su una goroutine.

## Spazio su disco

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` interroga in modo asincrono il volume che contiene `cx.DataDir()` e richiama il callback sulla goroutine del motore. `Total` è la capacità riportata dal sistema, `Available` è ciò che l'app può usare per un'operazione richiesta dall'utente, e `Opportunistic` è ciò che può usare per cache e prefetch. Tutti e tre sono in byte. `Available` include lo spazio che il sistema recupera su richiesta, dove riporta quel valore. Le piattaforme con un solo valore di spazio libero lo restituiscono in entrambi i campi. Sul web, `Total` è la quota di archiviazione stimata dal browser per l'origine e `Available` è la parte non usata. Quando il servizio non è disponibile restituisce `core.ErrDiskSpaceUnavailable`.

Le build Apple richiedono che `apple.privacy.accessed_apis` in `nsgo.yaml` dichiari `NSPrivacyAccessedAPICategoryDiskSpace`. Dichiara `E174.1` per controllare lo spazio prima di scrivere o per liberare file quando lo spazio è scarso, con una modifica che l'utente può osservare. Dichiara `85F4.1` per mostrare all'utente lo spazio disponibile. L'app deve rispettare le restrizioni di Apple sull'uso e la condivisione delle letture. Una build senza la categoria restituisce `core.ErrNotDeclared`. [Le motivazioni approvate da Apple](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Imposta la risposta di un test con `nsgotest.DiskSpace(space, err)`.

## Archiviazione cloud

Il package `cloud` sincronizza tra dispositivi piccole voci chiave-valore (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) e file più grandi o istantanee di salvataggio (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`): iCloud Key-Value Store e container di documenti ubiquity su macOS e iOS, e Saved Games di Google Play Games su Android.

Ogni operazione consegna il suo callback sulla goroutine del motore e lo salta se `cx` è stato eliminato. `cx.Env().CanUseCloudStorage()` indica se l'archiviazione cloud è disponibile; quando l'utente non ha effettuato l'accesso, mancano gli entitlement o la piattaforma non ha un backend cloud nativo (Windows, Linux e il web), ogni chiamata restituisce `cloud.ErrUnavailable` e non scarta mai le scritture in silenzio.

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

`cloud.WatchChanges` e `cloud.OnConflict` consegnano sulla goroutine del motore le modifiche esterne da più dispositivi e i conflitti di versione, e si ripuliscono automaticamente quando `cx` viene eliminato. Leggere un file in conflitto restituisce un `*cloud.ConflictError` (che soddisfa `errors.Is(err, cloud.ErrConflict)`).

Per abilitare gli entitlement iCloud di Apple in `nsgo build`, aggiungi una sezione `cloud:` (o `icloud:`) a `nsgo.yaml`:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

Il profilo di firma deve concedere le capacità iCloud che richiedi. Su macOS solo le build per il Mac App Store (`sign.macos_profile`) includono iCloud, poiché macOS lo concede solo con un provisioning profile; una build Developer ID lo omette con un avviso. Su Android, l'archiviazione cloud richiede l'SDK Play Games Services v2 nell'app e un giocatore che abbia effettuato l'accesso.

Sugli store desktop come Steam, Steam Auto-Cloud sincronizza direttamente `cx.DataDir()` senza codice aggiuntivo — continua a scrivere lì i file di salvataggio locali e lascia che Steam sincronizzi la cartella.

Nei test, `nsgotest` dà a ogni app un archivio cloud isolato in memoria: attiva o disattiva la disponibilità con `nsgotest.CloudAvailable` o `app.SetCloudAvailable`, simula aggiornamenti esterni da più dispositivi con `app.SimulateCloudChange`, e verifica la risoluzione dei conflitti con `app.SimulateCloudConflict`.

## Segreti

`cx.Secrets()` è l'archivio sicuro dell'app, per refresh token, chiavi API e password: `Get`, `Set` e `Delete` di una stringa per account, che la piattaforma protegge. Un account mancante si legge come `("", false, nil)`, e dove la piattaforma non ha un archivio sicuro, come sul web, ogni chiamata restituisce `core.ErrSecretsUnavailable`; NSGo non ripiega mai su un archivio in chiaro. Il sistema può far attendere una chiamata, come fa un portachiavi che interpella l'utente, quindi chiamale fuori dalla goroutine del motore e riporta il risultato con `cx.Post`.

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

| Piattaforma | Dove viene conservato un segreto |
| --- | --- |
| macOS | Una password generica del portachiavi di login: `kSecAttrService` è il servizio, `kSecAttrAccount` l'account |
| iOS, tvOS, watchOS | Una password generica del portachiavi, allo stesso modo |
| Windows | Una credenziale generica di Gestione credenziali il cui target è `service/account`, al massimo 2560 byte |
| Linux | Un elemento del Secret Service (GNOME Keyring, KWallet) con attributi `service` e `account`; non disponibile dove la sessione non ne esegue nessuno |
| Android | Cifrato con una chiave AES dell'Android Keystore, nei file privati dell'app, fuori dai backup; le letture ripiegano anche sui valori che `expo-secure-store` ha cifrato nelle sue `SharedPreferences` `SecureStore` |
| Mini programmi WeChat | Archiviazione cifrata dalla piattaforma (`wx.setStorage` / `wx.getStorage` con `encrypt: true`, libreria base 2.21.3+); non disponibile con librerie base precedenti |
| Web, altri mini programmi | Non disponibile (`core.ErrSecretsUnavailable`): i browser non hanno un archivio di segreti lato client protetto dal sistema operativo (conserva le sessioni web in cookie `HttpOnly` impostati dal server), e i mini programmi QQ, Alipay e Douyin non dispongono di archiviazione cifrata |

Il servizio è per impostazione predefinita l'ID dell'app (`core.App().ID`). Un'app che proviene da un altro framework mantiene l'accesso dei suoi utenti indicando gli elementi scritti da quel framework: `Service` e, sulle piattaforme Apple, `AccessGroup` e `Accessible`. Su Android, imposta `Service` sul `keychainService` di `expo-secure-store` (`"key_v1"` per impostazione predefinita) per leggere i valori che ha cifrato in `SharedPreferences`; scrivere o eliminare cancella la voce migrata. Su iOS, `core.SecretAfterFirstUnlock` permette al lavoro in background di leggere un elemento mentre il telefono è bloccato, e un'accessibilità `ThisDeviceOnly` lo tiene fuori dai backup. Su macOS un `AccessGroup` sposta gli elementi nel portachiavi con protezione dei dati, che richiede una build firmata da un team il cui entitlement `keychain-access-groups` elenca il gruppo, configurato sotto `macos.entitlements` in `nsgo.yaml` sia per le build Mac App Store sia per quelle Developer ID.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` conserva i segreti di un'app in memoria, in `App.Secrets`, e `nsgotest.Secrets` avvia un test con alcuni segreti già presenti, così un test non tocca mai il portachiavi della macchina.
