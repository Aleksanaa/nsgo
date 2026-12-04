---
title: HarmonyOS
description: Compilare un’anteprima HarmonyOS di un’app Go e firmarne l’HAP.
group: Compilazione e rilascio
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` scrive `<name>-<version>-harmonyos.hap` in `dist/releases`. Il motore gira come WebAssembly in ArkWeb e un host ArkTS disegna ciò che monta con viste ArkUI, quindi testo, campi, scorrimento e finestre di dialogo sono quelli di sistema. Con `hdc` su `PATH`, `-run` installa l'HAP sul dispositivo o sull'emulatore connesso e lo avvia, mentre `nsgo test -target harmonyos` esegue i test dell'app da un HAP non firmato su un emulatore con un'identità bundle `.nsgotest` separata, rimuovendo quell'HAP di test al termine dell'esecuzione in modo che l'app installata rimanga disponibile.

Per compilare l'host ArkTS dai template e usare l'`id` dell'app come nome del bundle, inserisci `hvigorw` in `PATH` e imposta `OHOS_BASE_SDK_HOME` su un OpenHarmony SDK con API 26 (`26.0.0`), la versione SDK di compilazione e target dei template. `build.harmonyos_bundles` sceglie `auto` (predefinito), `exact` (che richiede l'SDK) oppure `padded` (che riempie l'id fino alla lunghezza fissa dell'host committato e non richiede l'SDK). I test sui target usano la stessa impostazione e stampano quale host hanno impacchettato. `harmonyos.permissions` elenca i nomi `ohos.permission` richiesti dall'app, come `MICROPHONE` e `CAMERA`, e `widget.title` è ciò che mostra la sua scheda nella schermata iniziale.

HarmonyOS è un'anteprima. Gli emulatori possono installare HAP non firmati. [Le note sull'architettura](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) elencano le funzionalità ArkUI disegnate dall'anteprima.

## HAP firmati

Imposta `harmonyos.signing` per firmare un HAP con i tuoi materiali di AppGallery Connect. Un'installazione diretta su un telefono Huawei richiede un certificato di debug e un profilo per quel dispositivo. Usa i materiali di rilascio per la distribuzione. [Guida alla firma Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

I percorsi sono relativi a `nsgo.yaml`. Imposta `NSGO_HARMONY_KEYSTORE_PASSWORD` e `NSGO_HARMONY_KEY_PASSWORD` nell'ambiente. La firma utilizza `hap-sign-tool.jar` dell'SDK e Java da `JAVA_HOME` o `PATH`. La build mantiene l'`id` esatto dell'app affinché corrisponda al profilo, quindi la firma richiede l'SDK e `hvigorw` anche in modalità `auto`. `go tool nsgo doctor`, eseguito nella directory dell'app, controlla la configurazione della firma e il nome del bundle nel profilo senza password. `build -run` passa a `hdc` l'HAP firmato.
