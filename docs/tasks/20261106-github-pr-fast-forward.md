# pkg/github PR fast-forward 병합

## 배경

요구(사람 원문, go-platform-cli 계획자 경유, 그대로): 「병합은 ff 가 필수일텐데 왜 머지 커밋으로 병합하는 거지?」

- 원문: go-platform-cli `#ecda2ded`(github-cli·gitlab-cli 병합에 ff 방식) → SDK 몫 `#7d9bef86`. 그쪽 작업 계획은 go-platform-cli `docs/tasks/20261106-merge-ff-unguard.md`.
- GitHub 병합 API(`PUT /repos/{o}/{r}/pulls/{n}/merge`)의 `merge_method`는 merge·squash·rebase뿐이고 ff가 없다. rebase는 커밋을 새로 써서 SHA가 바뀐다. 그래서 ff는 base 브랜치 ref를 PR head SHA로 옮기는 방식(`PATCH /repos/{o}/{r}/git/refs/heads/{base}`, `force:false`)으로 한다. ff가 아니면 GitHub이 422 「Update is not a fast forward」로 거부한다. base가 head를 담게 되면 GitHub이 PR을 merged로 표시한다.

## 결정(계획자 판단)

1. `pr.go`에 함수 하나를 더한다:
   `FastForwardPullRequest(ctx context.Context, client *github.Client, owner, repo string, number int, expectedHeadSHA string) (*github.Reference, error)`
   - `PullRequests.Get`으로 PR을 읽는다. 상태가 open이 아니거나 이미 merged면 `ErrPullRequestNotOpen`.
   - `expectedHeadSHA`가 비어 있지 않고 PR head SHA와 다르면 `ErrHeadSHAMismatch`(병합하는 동안 head가 바뀌는 것을 막는다. `MergePullRequestInput.SHA`와 같은 역할).
   - `Git.UpdateRef(ctx, owner, repo, &github.Reference{Ref: "refs/heads/<base>", Object: {SHA: head}}, false)`. 반환은 갱신된 ref.
2. 오류는 sentinel로 가른다(`errors.Is`로 구분):
   - `ErrNotFastForward` — UpdateRef가 422이고 메시지가 fast forward 거부일 때. 「소스 브랜치를 리베이스해야 한다」가 보이는 문구로 감싼다.
   - `ErrPullRequestNotOpen` · `ErrHeadSHAMismatch` — 위 1.
   - 그 밖(보호 브랜치 거부, 권한 없음 등)은 GitHub의 응답 메시지가 오류 문자열에 남도록 `%w`로 감싼다. 메시지 원문은 `*github.ErrorResponse`에서 얻는다.
   - 기존 오류 문구 형식(`"… (%s/%s !%d): %w"`)을 따른다.
3. 포크에서 온 PR(head repo ≠ base repo)도 막지 않는다 — PR head 커밋은 base 저장소에 있다(`refs/pull/N/head`).
4. 기존 `MergePullRequest`는 고치지 않는다. ff를 기본으로 쓸지는 CLI 몫이다.
5. 삭제 계열 메서드는 만들지 않는다(저장소 지침). 병합 뒤 head 브랜치 삭제도 하지 않는다.

## 소유 파일

`pkg/github/pr.go` · `pkg/github/pr_test.go`(새로) · `pkg/github/README.md` 「Pull Request (pr.go)」 표 · `CHANGELOG.md` · `changelog/20261106.md`(새로)

## 브랜치

`feat/github-pr-fast-forward`(계획자가 `github/main` 9c60692 위에 만들고 이 문서를 커밋해 push했다). 작업자는 이 브랜치에 커밋하고 push한다. PR·머지·`pkg/github` 다음 태그(현재 최신 `pkg/github/v0.9.0`)는 사람 결정 뒤 계획자가 한다.

## 완료 기준

- `pkg/github`에서 `go build ./...`·`go vet ./...`·`go test ./...` 통과, 실 GitHub 호출 없음(`httptest`, `repo_test.go` 패턴).
- 검증되면 끝인 것: 성공 시 `PATCH …/git/refs/heads/<base>` 본문에 head SHA와 `force:false`가 실린다 / 422 fast forward 거부가 `ErrNotFastForward`로 구분된다 / 닫힌·병합된 PR은 ref를 건드리지 않고 `ErrPullRequestNotOpen` / `expectedHeadSHA` 불일치는 ref를 건드리지 않고 `ErrHeadSHAMismatch` / 그 밖의 422·403은 GitHub 메시지가 오류 문자열에 남는다.
- README 표·CHANGELOG가 코드와 같은 커밋에 있다.

## 남은 것

- [ ] 구현·테스트 커밋(작업자) — `#7d9bef86`
- [ ] PR·머지·태그(사람 결정) → go-platform-cli 계획자(`#ecda2ded` 스레드)에 태그 전달
