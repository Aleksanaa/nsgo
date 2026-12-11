---
title: Games
description: Mark an app as a game, read gamepads, and use Game Center and Play Games.
group: Platform features
order: 70
---

## Marking a game

In `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

For engines, scenes and templates, see [NSGo Game](https://github.com/nsgo-dev/game). For WeChat and Douyin, see [mini games](building/mini-games.md).

## Gamepads

Package `gamepad` reads controllers in the standard layout, on desktops, iOS, Android and browsers. Poll it in a frame loop:

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `gamepad.Pads(cx)` lists connected controllers, with their `Family` (Xbox, PlayStation, Nintendo), whether they are `Mapped` to the standard layout, and whether they `CanRumble`.
- `Pad.Motion` reports the controller's rotation rate in radians per second when it has a gyroscope, such as a Switch Pro Controller on Windows, or from the Linux `hid-nintendo` IMU node.
- `gamepad.AddMappings(text)` loads additional SDL GameControllerDB lines (overriding built-in entries) for non-standard browsers, Windows raw HID pads and Linux evdev controllers.
- `gamepad.Rumble` vibrates; it stops on its own after the duration or when the app leaves the foreground.
- `gamepad.EnableFocusNavigation(cx)` lets the controller move focus through menus; `gamepad.CaptureInput(cx)` pauses that during play.

## Game services

Package `gameservices` signs the player in to Game Center or Google Play Games, and reports achievements and scores:

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

- `LoadScores` reads leaderboards; `ShowAchievements` and `ShowLeaderboard` open the system screens.
- Keep Game Center and Google Play Games achievement and leaderboard definitions in `store/games.yaml` and sync them to both stores with `nsgo publish games` ([App stores](building/stores.md#game-center-and-play-games)).
- Android needs the Play Games Services v2 library and the project ID in its manifest:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Elsewhere, `cx.Env().CanUseGameServices()` is false. Tests use a fake with `App.SetGameServicesPlayer`, `App.SetGameServicesIdentityProof` and friends.

### Server-verifiable sign-in

Never trust a raw `Player.ID` sent by the client. After `Authenticate` succeeds, call `gameservices.IdentityProof` to fetch a platform proof your server can verify:

```go
gameservices.IdentityProof(cx, func(proof gameservices.Proof, err error) {
	if err != nil {
		return
	}
	// Send proof to your backend over HTTPS.
})
```

Unsupported platforms answer `gameservices.ErrUnsupported`, and an unauthenticated player answers `gameservices.ErrUnauthenticated`.

#### Apple Game Center

On macOS, iOS and tvOS, `Proof` carries the items from `GKLocalPlayer.fetchItemsForIdentityVerificationSignature:` alongside the player's team-scoped ID and app bundle identifier: `PublicKeyURL`, `Signature`, `Salt`, `Timestamp` (Unix milliseconds), `TeamPlayerID` and `BundleID`.

To verify a proof on your server:

1. Check that `BundleID` matches your app and that `Timestamp` is recent to limit replay.
2. Check that `PublicKeyURL` uses `https` on an Apple Game Center host (`*.gc.apple.com`, such as `static.gc.apple.com`), download the DER X.509 certificate, verify its certificate chain and validity window, and cache it according to its HTTP cache headers.
3. Build the signed payload by concatenating `UTF-8(TeamPlayerID) || UTF-8(BundleID) || big-endian uint64(Timestamp) || Salt`.
4. Verify `Signature` over that payload using RSASSA-PKCS1-v1_5 with SHA-256 and the certificate's public key.

Go servers can import `github.com/nsgo-dev/nsgo/gameservices/verify`, which depends only on the standard library. Set `BundleIDs` to your allowed app bundle identifiers (`GameCenterVerifier` fails closed if `BundleIDs` is empty); when `Roots` is nil, it verifies the signing certificate chain against its embedded trust roots (`GameCenterRootCertPool` and `GameCenterIntermediateCertPool`) and requires an Apple Inc. certificate subject:

```go
verifier := &verify.GameCenterVerifier{
	BundleIDs: []string{"com.example.mygame"},
}
if err := verifier.Verify(ctx, verify.GameCenterProof{
	PublicKeyURL: req.PublicKeyURL,
	Signature:    req.Signature,
	Salt:         req.Salt,
	Timestamp:    req.Timestamp,
	TeamPlayerID: req.TeamPlayerID,
	BundleID:     req.BundleID,
}); err != nil {
	// reject sign-in
}
```

#### Google Play Games Services

On Android, configure your OAuth 2.0 web application client ID in `nsgo.yaml`:

```yaml
android:
  play_games:
    server_client_id: 1234567890-abc.apps.googleusercontent.com
```

`gameservices.IdentityProof` calls `GamesSignInClient.requestServerSideAccess(serverClientID, false)` and returns the one-time `Proof.ServerAuthCode`. On your server:

1. Exchange `ServerAuthCode` by POSTing `grant_type=authorization_code`, `code`, `client_id` and your server's `client_secret` to `https://oauth2.googleapis.com/token` (or `https://www.googleapis.com/oauth2/v4/token`) for an `access_token`.
2. Call `GET https://games.googleapis.com/games/v1/players/me` (or `https://www.googleapis.com/games/v1/players/me`) with `Authorization: Bearer <access_token>` and read `playerId`, which matches `Player.ID`.

`gameservices/verify` provides `PlayGamesVerifier` for the same two-step exchange:

```go
pg := &verify.PlayGamesVerifier{
	ClientID:     os.Getenv("PLAY_GAMES_CLIENT_ID"),
	ClientSecret: os.Getenv("PLAY_GAMES_CLIENT_SECRET"),
}
player, err := pg.Verify(ctx, req.ServerAuthCode)
```
