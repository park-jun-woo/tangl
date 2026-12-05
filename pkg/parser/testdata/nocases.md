## tangl:Subject
- this document is `heartbeat` of `testdata`

## tangl:See
- see `audit` from `example.com/audit`

## tangl:Provides
- provides `ping`
  1. `id` is required
  2. do `audit`.`Log` with {id: ctx["id"]}

## tangl:Internal
- on start
  1. do `audit`.`Log` once
- every 1m
  1. do `audit`.`Log` once
