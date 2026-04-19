# 잔여 이슈

## 2026-04-19

- Azure / Grafana provider parser와 renderer는 아직 구현하지 않았다.
- AWS trust type은 `saml` 기준의 기본 Terraform 스켈레톤만 제공한다.
- assignment를 실제 IAM Identity Center / IdP 리소스로 연결하는 출력은 아직 없다.
- legacy manifest `name`을 `project + function`으로 나누는 migration 규칙은 첫 토큰을 `project`로 보는 휴리스틱에 의존한다.
- 현재 `Darwin 25.4.0 arm64 + Bun 1.3.12` 환경에서는 `bun build --compile` 산출물에 대해 `codesign --remove-signature`를 먼저 수행한 뒤 ad-hoc 서명해야 실행 가능한 standalone executable이 된다.
- Linux / Windows cross-compile의 첫 실행은 Bun 타깃 런타임 다운로드가 필요하므로 네트워크가 차단된 환경에서는 빌드가 실패할 수 있다.
