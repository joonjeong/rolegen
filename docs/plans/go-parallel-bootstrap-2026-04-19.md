# Go 병행 구현 부트스트랩 계획

- 날짜: 2026-04-19
- 상태: 진행 중

## 목표

- 기존 Bun 기반 TypeScript CLI와 같은 입력 스펙과 출력 형태를 유지하는 Go 기반 병행 CLI를 추가한다.
- `render role`, `render terraform`, `migrate aws-legacy` 세 경로를 Go 구현으로 재현한다.
- 기존 fixture와 golden output을 재사용해 바이트 단위 호환성을 검증한다.

## 구현 범위

- 포함:
  - `go.mod` 기반 Go 모듈 초기화
  - YAML 입력 파싱과 런타임 검증
  - AWS planner / renderer / migration 구현
  - Go golden test 및 validation test
  - 저장소의 `mise` 도구 체인에 Go 추가
- 제외:
  - 기존 TypeScript 구현 제거 또는 교체
  - Azure / Grafana 등 신규 provider 추가
  - 기존 CI 파이프라인 전면 재설계

## 설계 원칙

- 기존 TypeScript 모듈 경계를 가능한 한 그대로 반영한다.
- 출력 YAML은 generic marshal에 의존하지 않고 결정적인 문자열 렌더링으로 고정한다.
- 외부 의존성은 YAML 파싱을 위한 최소 범위로 제한한다.
- 테스트 입력과 expected output은 기존 `test/fixtures/`를 그대로 재사용한다.

## 작업 순서

1. `mise`에 Go 버전을 추가하고 로컬 도구 체인을 준비한다.
2. Go 모듈과 CLI 진입점을 만든다.
3. 모델, 파서, planner, renderer, migrate 경로를 구현한다.
4. 기존 fixture 기반 golden test와 validation test를 추가한다.
5. `gofmt`, `go test`, 기존 Bun test를 실행해 병행 구현이 기존 동작을 깨지 않는지 확인한다.

## 검증 기준

- 같은 fixture 입력에서 Go 구현이 기존 expected YAML/HCL과 정확히 일치해야 한다.
- 잘못된 입력은 파일 경로와 포인터 문맥을 포함한 오류를 반환해야 한다.
- bundle include cycle을 탐지해야 한다.
- 기존 TypeScript 테스트도 계속 통과해야 한다.
