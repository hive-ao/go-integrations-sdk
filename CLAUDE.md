# go-integrations-sdk 프로젝트 지침

이 저장소(`pkg/dooray`, `pkg/gitlab` 등 공유 API 클라이언트 모음)에만 적용되는 지침이다. 공통 지침·언어별 지침은 `~/.claude/CLAUDE.md` 및 `~/.claude/guidelines/`를 따른다.

## 삭제 기능 미제공

이 SDK는 삭제(Delete) 기능을 제공하지 않는다. 소비 프로젝트(cli, agent 등)에서 삭제가 필요하면 각 프로젝트가 자체적으로 처리한다.

- 새 패키지를 추가하거나 기존 패키지를 확장할 때 `Delete*`류 메서드를 만들지 않는다.
- 기존 소스(go-dooray-cli 등)에서 코드를 이관할 때도 삭제 관련 메서드는 가져오지 않는다.
