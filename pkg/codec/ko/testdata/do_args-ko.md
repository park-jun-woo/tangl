# do 입력·출력 — ctx 키 주소

do 문장은 ctx 키 이름을 입력과 출력으로 싣는다. 키는 값이 아니라 host 함수가
ctx에서 읽고 쓸 곳의 주소다.

## tangl:주제
- 이 문서는 `ledger` 이다

## tangl:참조
- `calc` 는 `app/calc` 에서 참조한다
- `log` 는 `app/log` 에서 참조한다

## tangl:사안
- `합계 가능` 의 경우에
  - `list` 는 필수다
  - `목록 있음` 은 `calc`.`hasList` 쓰는 일반 규칙이다
  - `목록 있음` 이면 한 번만 "list", "money" 로 `calc`.`Sum` 해서 "total" 에 쓴다
  - `목록 있음` 이면 "금액" 으로 `calc`.`Check` 한다
  - `목록 있음` 확신 75% 이상이면 `calc`.`Now` 해서 "now" 에 쓴다
  - `목록 있음` 이면 `calc`.`Reset` 로 되돌린다
  - `목록 있음` 확신 75% 이상이면 한 번만 `log`.`Done` 한다

## tangl:업무
- `합계` 를 한다면
  - `list` 는 필수다
  - `합계 가능` 진행한다
