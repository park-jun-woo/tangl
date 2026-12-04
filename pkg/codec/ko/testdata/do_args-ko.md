# do 인자 — ctx 키 주소

do 실행문에 ctx 키 이름을 인자로 넘긴다. 인자는 값이 아니라 host 함수가
ctx에서 읽을 곳의 주소다.

## tangl:주제
- 이 문서는 `ledger` 이다

## tangl:참조
- `calc` 는 `app/calc` 에서 참조한다
- `fixed` 는 `app/fixed` 에서 참조한다
- `log` 는 `app/log` 에서 참조한다

## tangl:사안
- `합계 가능` 의 경우에
  - `list` 는 필수다
  - `목록 있음` 은 `calc`.`hasList` 쓰는 일반 규칙이다
  - `목록 있음` 이면 `calc`.`Sum`을 `list`, `money` 로 실행한다
  - `목록 있음` 이면 `fixed`.`Pair` 를 `list`, `금액` 으로 한 번만 실행한다
  - `목록 있음` 확신 75% 이상이면 `calc`.`Avg`을 `list` 로 실행한다
  - `목록 있음` 이면 `calc`.`Reset` 로 되돌린다
  - `목록 있음` 이면 `calc`.`Flush` 실행한다
  - `목록 있음` 이면 `log`.`Done` 실행한다

## tangl:업무
- `합계` 를 한다면
  - `list` 는 필수다
  - `합계 가능` 진행한다
