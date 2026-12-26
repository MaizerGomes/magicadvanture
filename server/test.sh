#!/bin/sh
# Checks a running service: npx wrangler dev, then ./test.sh
B=${1:-http://127.0.0.1:8787}; A='X-Player: aaaaaaaaaaaaaaaaaaaa'; C='X-Player: cccccccccccccccccccc'; fail=0
check() { case "$2" in *"$3"*) echo "ok   $1";; *) echo "FAIL $1: $2"; fail=1;; esac; }
post() { curl -s -X POST "$B$1" -H "$2" -d "$3"; }
check health "$(curl -s $B/v1/health)" '"ok":true'
check "needs player" "$(curl -s $B/v1/scores)" 'no player'
post /v1/beat "$A" '{"name":"Ana <b>","room":"village"}' >/dev/null
check "sees others" "$(post /v1/beat "$C" '{"name":"Rui","room":"village"}')" '"name":"Ana b"'
check "preset chat" "$(post /v1/say "$A" '{"name":"Ana","room":"village","phrase":1}')" '"ok":true'
check "no free text" "$(post /v1/say "$A" '{"name":"Ana","room":"village","phrase":"hi there"}')" 'bad message'
check "chat arrives" "$(post /v1/beat "$C" '{"name":"Rui","room":"village"}')" '"phrase":1'
check score "$(post /v1/score "$A" '{"name":"Ana"}')" '"score":'
post /v1/answer "$A" '{"qid":"t:sun","choice":2}' >/dev/null
check audience "$(curl -s "$B/v1/audience?qid=t:sun" -H "$A")" '"votes":[0,0,1,0]'
exit $fail
