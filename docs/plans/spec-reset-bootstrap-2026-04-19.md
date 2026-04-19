# 스펙 재정리 부트스트랩 계획

- 날짜: 2026-04-19
- 기준 문서: `spec-reset-proposal-2026-04-19.md`
- 상태: 진행 중

## 목표

- 제안서의 `v1beta1` 입력 스펙을 기준으로 `RoleSpec` / `PermissionBundle` 파서를 만든다.
- 사용자 입력과 내부 canonical model을 분리한다.
- AWS 중심의 정규화 Role YAML 렌더러와 Terraform HCL 렌더러를 만든다.
- 레거시 AWS manifest를 새 `RoleSpec`으로 변환하는 `migrate` 명령을 만든다.
- 예시와 테스트를 함께 추가해 동작을 고정한다.

## 구현 범위

- 포함:
  - Bun 기반 TypeScript CLI 초기화
  - `RoleSpec`, `PermissionBundle`, `Role` 모델
  - AWS provider parser / planner / renderer
  - bundle include 해석
  - 레거시 AWS manifest 마이그레이션
  - GitHub Actions / GitLab CI 기반 품질 게이트와 standalone build 검증
  - 예시, 테스트, 품질 게이트 설정
- 제외:
  - Azure / Grafana renderer
  - `saml` 외 trust type의 Terraform 세부 구현
  - 실제 IdP assignment 동기화 리소스 생성

## 작업 순서

1. 프로젝트 도구 설정과 CLI 골격을 만든다.
2. YAML 입력 로더와 런타임 검증을 만든다.
3. canonical planner와 AWS renderer를 만든다.
4. 레거시 manifest migration을 추가한다.
5. 예시와 테스트를 고정하고 품질 게이트를 실행한다.
6. GitHub Actions / GitLab CI에서 format, lint, typecheck, test, standalone build를 재현한다.

## 검증 기준

- 잘못된 입력은 파일 경로와 문맥을 포함한 오류를 반환해야 한다.
- 같은 입력은 바이트 단위로 동일한 YAML/HCL을 생성해야 한다.
- bundle include는 순환 참조를 탐지해야 한다.
- 예시 입력 하나로 `Role` YAML, Terraform HCL, migrate 결과를 재현해야 한다.
