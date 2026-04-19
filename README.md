# rolegen

`rolegen`은 팀의 클라우드 직무 역할 스펙을 읽어 정규화된 역할 문서와 Terraform 산출물을 생성하는 Bun 기반 TypeScript CLI다.

현재 구현 범위:

- `RoleSpec` / `PermissionBundle` `v1beta1` 입력 검증
- AWS `RoleSpec` 정규화와 Terraform HCL 렌더링
- 레거시 AWS manifest를 새 `RoleSpec`으로 마이그레이션

주요 명령:

```bash
bun run src/main.ts render role --spec examples/aws/role-spec.yaml --bundle examples/aws/permission-bundles/common-read.yaml --bundle examples/aws/permission-bundles/s3-readonly.yaml
bun run src/main.ts render terraform --spec examples/aws/role-spec.yaml --bundle examples/aws/permission-bundles/common-read.yaml --bundle examples/aws/permission-bundles/s3-readonly.yaml
bun run src/main.ts migrate aws-legacy --input examples/aws/legacy-manifest.yaml
```

검증:

```bash
bun run format
bun run lint
bun run typecheck
bun run test
bun run build
```

macOS에서는 `bun run build`가 standalone executable을 만든 뒤 ad-hoc 서명과 검증까지 수행한다.
현재 Bun `--compile` 산출물은 내장된 코드 시그니처 데이터를 먼저 제거한 뒤 다시 ad-hoc 서명한다.
서명 없이 compile 결과만 확인하려면 `bun run build:unsigned`를 사용한다.
Linux / Windows cross-compile을 처음 수행할 때는 Bun 타깃 런타임 다운로드가 필요할 수 있다.

기본 출력:

- `dist/rolegen-linux-amd64`
- `dist/rolegen-linux-arm64`
- `dist/rolegen-windows-amd64.exe`
- `dist/rolegen-macos-arm64`
  - Apple Silicon 기본값. Intel Mac에서는 `dist/rolegen-macos-x64`
- `dist/rolegen`
  - 현재 호스트용 macOS 산출물의 편의 alias

환경 변수:

- `ROLEGEN_CODESIGN_IDENTITY`: macOS codesign identity. 기본값은 ad-hoc identity인 `-`
- `ROLEGEN_CODESIGN_ENTITLEMENTS`: entitlements plist 경로. 기본값은 루트의 `entitlements.plist`
- `ROLEGEN_SKIP_CODESIGN=1`: macOS codesign 단계를 건너뛴다
- `ROLEGEN_BUILD_TARGETS`: 빌드할 logical target 목록. 쉼표 구분. 기본값은 `linux-amd64,linux-arm64,windows-amd64,macos`
- `ROLEGEN_MAC_TARGET`: macOS Bun target override. 기본값은 Apple Silicon에서 `bun-darwin-arm64`, Intel mac에서 `bun-darwin-x64`
- `ROLEGEN_WINDOWS_TARGET`: Windows Bun target override. 기본값은 `bun-windows-x64`

CI:

- GitHub Actions는 `.github/workflows/ci.yml`에서 `bun ci`, format, lint, typecheck, test를 실행한 뒤 unsigned standalone binary를 matrix로 빌드한다.
- GitLab CI는 `.gitlab-ci.yml`에서 같은 검증 단계를 수행하고 Linux musl / Windows / macOS cross-compile 산출물을 job artifact로 보관한다.
- CI의 macOS 산출물은 unsigned 상태다. Developer ID 서명과 notarization은 별도 release 파이프라인에서 처리하는 것을 전제로 한다.
