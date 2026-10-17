# pkg/coverage

커버리지 보고서 파서 4종(JaCoCo XML·Cobertura XML·lcov·Go coverprofile)과 **바뀐 줄 ∩ 실행 안 된 줄** 교차. 외부 의존성 없음(표준 라이브러리만). 테스트를 실행하거나 `git`을 호출하지 않는다 — 보고서 바이트와 diff 텍스트를 입력으로 받는다.

```go
import "github.com/hive-ao/go-integrations-sdk/pkg/coverage"

rep, err := coverage.Parse(data, coverage.ParseOptions{Root: "/abs/repo", ModulePath: "github.com/acme/repo", ModuleDir: ""}) // 형식은 자동 판별
rep = coverage.Merge(rep1, rep2)          // 모듈별 보고서 합치기
rep = rep.Relocate(repoFiles)             // 선택: git ls-files 결과로 경로를 저장소 기준으로 맞춤

sum := rep.Summary()                      // 전체·파일별 줄 커버리지, 낮은 순
changed := coverage.ParseDiff(diffText)   // git diff --unified=0 출력
res := rep.UncoveredChanges(changed)      // 바뀐 줄 중 실행 안 된 줄
for _, f := range res.Files { fmt.Println(f.Path, f.Ranges) } // "12-15, 40"
```

| 함수 | 설명 |
|---|---|
| `Detect(data)` / `Parse(data, ParseOptions)` | 내용으로 형식 판별(`mode:`→go, `<report`→jacoco, `<coverage`→cobertura, `SF:`/`TN:`→lcov). `ParseOptions.Format`으로 강제 |
| `Merge(reports...)` | 같은 줄은 실행 횟수를 더하고 분기는 가장 좋은 쪽을 남긴다 |
| `(*Report).Summary()` | `Executable`·`Covered`·`Percent`와 파일별 값(낮은 순) |
| `(*Report).Relocate(repoFiles)` | 보고서 경로를 저장소 파일 목록의 경로로 바꾼다. 모호하거나 없으면 그대로 |
| `ParseDiff(diff)` | 추가·변경된 줄(새 파일 줄 번호). 삭제만 있는 묶음·삭제된 파일은 빈다 |
| `(*Report).UncoveredChanges(ChangedLines)` | 파일별 `UncoveredLines`·`Ranges`, 전체 `Coverage`(바뀐 실행 가능 줄 대비), 보고서에 없는 `UnmatchedFiles` |
| `Ranges(lines)` / `FormatRanges(lines)` | 줄 번호를 구간 / `"12-15, 40"` 문자열로 |

## 경로 정규화

- **JaCoCo**: `<package>/<sourcefile>`(`com/foo/Bar.java`) — 소스 루트(`src/main/java`)가 보고서에 없다.
- **Cobertura**: `<source>` 하나면 그 경로(`Root` 기준 상대)를 파일명 앞에 붙인다.
- **lcov**: `SF:`의 절대 경로는 `Root` 아래이면 상대 경로로 바꾼다.
- **Go**: `<모듈 경로>/<디렉터리>/<파일>.go`에서 `ModulePath` 접두를 떼고 `ModuleDir`(go.mod 위치)을 붙인다.
- `UncoveredChanges`는 바뀐 파일과 보고서 파일을 **경로 끝(디렉터리 경계 기준)이 같은 것**끼리 맞춘다 — 그래서 위 정규화로 다 못 맞춘 경로(JaCoCo의 소스 루트, 모듈 하위 경로)도 대부분 풀린다. 같은 강도로 맞는 후보가 여럿이면(예: 서로 다른 모듈의 `A.java`) 맞추지 않고 `UnmatchedFiles`에 넣는다.
- 줄의 `Hits`는 JaCoCo에서 실행된 명령어 수다. 한 줄이 여러 Go 블록에 걸치면 하나라도 실행됐을 때 실행된 줄로 본다.

## 바뀐 줄 계산 주의

커밋된 변경과 미커밋 변경을 함께 보려면 diff 두 개를 합치지 말고 **기준과의 병합 기점을 작업 폴더와 비교**한다: `git diff --unified=0 $(git merge-base origin/main HEAD)`. 두 diff의 줄 번호는 서로 기준이 달라 합칠 수 없다. 새로 만든(추적 전) 파일은 diff에 나오지 않는다.
