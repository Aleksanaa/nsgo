#!/bin/sh
# Rebuilds classes.dex, classes.jar and source.sha256 from the Java runtime in ../java after changing it: the dex goes in apps' APKs, the jar in the libraries nsgo build -embed makes for host apps, and source.sha256 (also embedded in classes.jar at META-INF/nsgo-runtime.sha256) records the canonical SHA-256 of the Java sources so nsgo dev/build can detect drift between releases.
#
# These are the artifacts NSGo cannot build with Go, so they are committed, but never by a pull request that changes ../java or the runtime's build inputs. `go run ./tools/changelog release X.Y.Z` rebuilds them when those changed since the last rebuild, by dispatching .github/workflows/android-runtime.yml, which runs this script on main's tip, and puts them in the release's changelog pull request; between releases, or for a release made with -no-runtime, a maintainer runs it on main and commits them in a bot/android-runtime pull request.
# It needs a JDK 17+ (CI and the committed files use 21) and a recent d8: the SDK's cmdline-tools, or build-tools 36+. Set ANDROID_HOME to the SDK that holds them.
set -eu

dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)

sha256_stdin() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum | awk '{print $1}'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 | awk '{print $1}'
	else
		echo "need sha256sum or shasum to hash the Android Java sources" >&2
		exit 1
	fi
}

# Canonical SHA-256 of all *.java files under java_dir:
# sorted POSIX relative paths (LC_ALL=C), each serialized as:
#   <posix-rel-path>\0<raw-file-bytes>\0
# Keep this algorithm identical to SourceHash in hash.go.
compute_source_hash() {
	java_dir=$1
	if [ ! -d "$java_dir" ]; then
		echo "Java source directory not found: $java_dir" >&2
		exit 1
	fi
	list=$(cd "$java_dir" && find . -type f -name '*.java' | sed 's|^\./||' | LC_ALL=C sort)
	if [ -z "$list" ]; then
		echo "no Java source files found under $java_dir" >&2
		exit 1
	fi
	(
		cd "$java_dir"
		printf '%s\n' "$list" | while IFS= read -r rel; do
			printf '%s\0' "$rel"
			cat "$rel"
			printf '\0'
		done
	) | sha256_stdin
}

if [ "${1:-}" = "--print-source-hash" ]; then
	compute_source_hash "${2:-$dir/../java}"
	exit 0
fi

sdk=${ANDROID_HOME:-$HOME/Android}
jar=$sdk/platforms/android-36/android.jar
d8=$sdk/cmdline-tools/latest/bin/d8
if [ ! -x "$d8" ]; then
	d8=$(ls "$sdk"/build-tools/*/d8 2>/dev/null | sort | tail -1)
fi
if ! command -v javac >/dev/null || [ -z "$d8" ] || [ ! -f "$jar" ]; then
	echo "set PATH to a JDK 17+ and ANDROID_HOME to an SDK with platform-36 and a recent d8" >&2
	exit 1
fi

source_hash=$(compute_source_hash "$dir/../java")

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/classes"

# The runtime uses lambdas, so it compiles against the JDK's own java.*
# classes; d8 then reads the result with android.jar's stubs. Both classes.dex
# and classes.jar contain only NSGo's own runtime classes; Google Play SDKs
# (Review, In-App Updates, Billing, Play Games, FCM) are supplied by -embed
# Gradle hosts under the app author's own license acceptance (#3111, #3634).
javac -nowarn -Xlint:-options --release 17 -classpath "$jar" \
	-d "$tmp/classes" "$dir"/../java/dev/oneo/nsgo/*.java
"$d8" --lib "$jar" --min-api 28 --output "$tmp" \
	$(find "$tmp/classes" -name '*.class')
cp "$tmp/classes.dex" "$dir/classes.dex"
# Embed the canonical Java source hash into classes.jar with fixed timestamps
# so a rebuild of the same code produces identical entries.
mkdir -p "$tmp/classes/META-INF"
printf '%s\n' "$source_hash" > "$tmp/classes/META-INF/nsgo-runtime.sha256"
# A host's build compiles against the jar and dexes it itself; no
# timestamps, so a rebuild of the same code is the same jar.
(cd "$tmp/classes" && find . -type f | LC_ALL=C sort > ../list && \
	touch -t 200001010000.00 $(cat ../list) && \
	jar --create --file "$dir/classes.jar" --no-manifest --date=2000-01-01T00:00:02Z @../list)
printf '%s\n' "$source_hash" > "$dir/source.sha256"
echo "wrote $dir/classes.dex, $dir/classes.jar and $dir/source.sha256 ($source_hash)"
