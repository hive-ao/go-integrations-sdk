# Changelog

## 2026-07-09

저장소 초기화, `pkg/dooray`(go-dooray-cli+agent 병합, `FetchTaskByNumber` 버그 수정 포함) 및 `pkg/gitlab`(xanzy/go-gitlab 기반, go-gitlab-cli+agent 병합) 이관 완료. 삭제 미제공 정책 도입. 버전 태그(`pkg/dooray/v0.1.0`, `pkg/gitlab/v0.1.0`) 발행, README 재작성. go-dooray-cli, go-gitlab-cli, go-dooray-agent를 SDK로 전환 및 CI 검증 완료(go-dooray-cli는 CI 신설도 포함). 이 저장소 자체의 CI도 신설. 세 소비 프로젝트 모두 실제 API 대상 읽기 전용 회귀 확인 완료. `pkg/dooray`에 Dooray 프로젝트 웹훅 등록·수신 파싱(`CreateProjectHook`/`ParseWebhook`) 신규 추가. 상세 내용은 `changelog/20260709.md` 참고.
