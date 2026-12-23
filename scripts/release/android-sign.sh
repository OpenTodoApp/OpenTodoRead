#!/usr/bin/env bash
# The Android app of a release, signed: scripts/release/android-sign.sh VERSION FOLDER writes the APK and the AAB there.
# The key comes from KEYSTORE_BASE64 (a PKCS12 or JKS file, base64), KEYSTORE_PASSWORD, KEY_ALIAS and KEY_PASSWORD, and
# is deleted after. release.yml runs it with the real key, and ci.yml with one made for the run.
set -euo pipefail
version=$1
mkdir -p "$2"
out=$(cd "$2" && pwd)
cd "$(dirname "$0")/../../mobile/android"
umask 077
store=$(mktemp)
trap 'rm -f keystore.properties "$store"' EXIT
base64 -di <<<"$KEYSTORE_BASE64" >"$store"
# Says what is wrong in one line, before the build: a file that is no key, a password, an alias.
keytool -list -keystore "$store" -storepass:env KEYSTORE_PASSWORD -alias "$KEY_ALIAS" >/dev/null || {
  echo "::error::the keystore does not open with KEYSTORE_PASSWORD, or has no key named KEY_ALIAS"; exit 1; }
# A backslash is an escape in a properties file.
printf 'storeFile=%s\nstorePassword=%s\nkeyAlias=%s\nkeyPassword=%s\n' "$store" \
  "${KEYSTORE_PASSWORD//\\/\\\\}" "${KEY_ALIAS//\\/\\\\}" "${KEY_PASSWORD//\\/\\\\}" >keystore.properties
OTR_VERSION="$version" ./gradlew --no-daemon :app:assembleRelease :app:bundleRelease
umask 022
apk=$out/opentodo-read-android-$version.apk
install -m 644 app/build/outputs/apk/release/app-release.apk "$apk"
install -m 644 app/build/outputs/bundle/release/app-release.aab "$out/opentodo-read-android-$version.aab"
certs=$("$ANDROID_HOME/build-tools/36.0.0/apksigner" verify --print-certs "$apk")
cert=$(sed -n 's/^.*certificate SHA-256 digest: //p' <<<"$certs" | head -1)
[ -n "$cert" ] || { echo "::error::the APK is not signed"; echo "$certs"; exit 1; }
echo "signed with the certificate $cert"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  printf '### Android release certificate\n\nSHA-256 `%s`\n' "$cert" >>"$GITHUB_STEP_SUMMARY"
fi
