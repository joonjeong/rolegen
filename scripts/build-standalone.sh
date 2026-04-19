#!/usr/bin/env bash

set -euo pipefail

ENTRYPOINT_PATH="${ROLEGEN_ENTRYPOINT:-./src/main.ts}"
DIST_DIR="${ROLEGEN_DIST_DIR:-./dist}"
APP_NAME="${ROLEGEN_APP_NAME:-rolegen}"
ENTITLEMENTS_PATH="${ROLEGEN_CODESIGN_ENTITLEMENTS:-./entitlements.plist}"
CODESIGN_IDENTITY="${ROLEGEN_CODESIGN_IDENTITY:--}"
BUILD_TARGETS_CSV="${ROLEGEN_BUILD_TARGETS:-linux-amd64,linux-arm64,windows-amd64,macos}"
SKIP_CODESIGN=0

while (($# > 0)); do
  case "$1" in
    --unsigned)
      SKIP_CODESIGN=1
      shift
      ;;
    *)
      printf 'Unknown argument: %s\n' "$1" >&2
      exit 1
      ;;
  esac
done

if [[ "${ROLEGEN_SKIP_CODESIGN:-0}" == "1" ]]; then
  SKIP_CODESIGN=1
fi

if [[ ! -f "$ENTRYPOINT_PATH" ]]; then
  printf 'Missing entrypoint: %s\n' "$ENTRYPOINT_PATH" >&2
  exit 1
fi

mkdir -p "$DIST_DIR"

MAC_TARGET_DEFAULT='bun-darwin-x64'
case "$(uname -m)" in
  arm64|aarch64)
    MAC_TARGET_DEFAULT='bun-darwin-arm64'
    ;;
esac

MAC_TARGET="${ROLEGEN_MAC_TARGET:-$MAC_TARGET_DEFAULT}"
WINDOWS_TARGET="${ROLEGEN_WINDOWS_TARGET:-bun-windows-x64}"
LINUX_AMD64_TARGET="${ROLEGEN_LINUX_AMD64_TARGET:-bun-linux-x64}"
LINUX_ARM64_TARGET="${ROLEGEN_LINUX_ARM64_TARGET:-bun-linux-arm64}"

compile_target() {
  local logical_target="$1"
  local bun_target="$2"
  local output_path="$3"

  printf 'Compiling %s -> %s (%s)\n' "$logical_target" "$output_path" "$bun_target"
  bun build "$ENTRYPOINT_PATH" --compile --target="$bun_target" --outfile "$output_path"
}

sign_macos_binary() {
  local binary_path="$1"

  if [[ "$SKIP_CODESIGN" == "1" ]]; then
    printf 'Skipping codesign for %s because unsigned mode is enabled.\n' "$binary_path"
    return
  fi

  if [[ "$(uname -s)" != 'Darwin' ]]; then
    printf 'Skipping codesign for %s because host platform is not macOS.\n' "$binary_path"
    return
  fi

  if [[ ! -f "$ENTITLEMENTS_PATH" ]]; then
    printf 'Missing entitlements file: %s\n' "$ENTITLEMENTS_PATH" >&2
    exit 1
  fi

  printf 'Removing embedded code signature data from %s\n' "$binary_path"
  codesign --remove-signature "$binary_path"

  printf 'Applying ad-hoc codesign to %s\n' "$binary_path"
  codesign --force --sign "$CODESIGN_IDENTITY" --entitlements "$ENTITLEMENTS_PATH" -vvvv --deep "$binary_path"

  printf 'Verifying code signature for %s\n' "$binary_path"
  codesign -vvv --verify "$binary_path"
}

create_host_alias() {
  local source_path="$1"
  local alias_path="$DIST_DIR/$APP_NAME"

  cp "$source_path" "$alias_path"
  printf 'Updated host alias %s -> %s\n' "$alias_path" "$source_path"
}

IFS=',' read -r -a BUILD_TARGETS <<< "$BUILD_TARGETS_CSV"

for logical_target in "${BUILD_TARGETS[@]}"; do
  case "$logical_target" in
    linux-amd64)
      compile_target "$logical_target" "$LINUX_AMD64_TARGET" "$DIST_DIR/$APP_NAME-linux-amd64"
      ;;
    linux-arm64)
      compile_target "$logical_target" "$LINUX_ARM64_TARGET" "$DIST_DIR/$APP_NAME-linux-arm64"
      ;;
    windows-amd64)
      compile_target "$logical_target" "$WINDOWS_TARGET" "$DIST_DIR/$APP_NAME-windows-amd64.exe"
      ;;
    macos)
      MAC_OUTPUT_PATH="$DIST_DIR/$APP_NAME-macos-${MAC_TARGET#bun-darwin-}"
      compile_target "$logical_target" "$MAC_TARGET" "$MAC_OUTPUT_PATH"
      sign_macos_binary "$MAC_OUTPUT_PATH"
      create_host_alias "$MAC_OUTPUT_PATH"
      ;;
    *)
      printf 'Unsupported logical target: %s\n' "$logical_target" >&2
      exit 1
      ;;
  esac
done
