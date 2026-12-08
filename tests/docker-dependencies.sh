#!/usr/bin/env bash
# Test dependency decisions with fakes only. No package or service changes.
set -Eeuo pipefail
cd "$(dirname "$0")/.."
source <(sed -n '/^# BEGIN dependency functions/,/^# END dependency functions/p' docker-install.sh)
run_case(){
 local name="$1" want="$2" rc=0
 local work; work=$(mktemp -d)
 (
  set -Eeuo pipefail
  die(){ printf 'ERROR: %s\n' "$*" >&2; exit 1; }
  ACTION=install
  missing='' ca=1 cli=1 daemon=1 supported=1 partial=0 fail_apt=0 split_cli=0
  case "$name" in
   complete) ;;
   clean) cli=0; daemon=0; ca=0; missing='curl ss flock';;
   split) cli=0; daemon=0; split_cli=1;;
   utility) missing='ss';;
   unavailable) daemon=0;;
   partial) cli=0; daemon=0; partial=1;;
   unsupported) cli=0; supported=0;;
   apt_failure) cli=0; fail_apt=1;;
   remove_missing) cli=0; ACTION=remove;;
   remove_ok) ACTION=remove; ca=0; missing='curl ss';;
  esac
  has_ca_bundle(){ ((ca)); }
  has_docker_cli(){ ((cli)); }
  apt_supported(){ ((supported)); }
  has_partial_docker(){ ((partial)); }
  docker(){ ((daemon)); }
  command(){
   if [[ "$1" == -v ]]; then
    case "$2" in
     dockerd) return 1;;
     dpkg-query) return 0;;
    esac
    [[ " $missing " != *" $2 "* ]]
   else builtin command "$@"; fi
  }
  dpkg-query(){ if ((partial)); then echo installed; fi; return 1; }
  apt-cache(){
   [[ "$*" == "depends docker.io" ]] || return 1
   if ((split_cli)); then printf "%s\n" "docker.io" "  Recommends: docker-cli"; fi
  }
  apt-get(){
   printf 'apt %s\n' "$*" >>"$work/actions"
   (( !fail_apt )) || return 1
   if [[ " $* " == *' install '* ]]; then
    missing=''; ca=1
    if [[ " $* " == *' docker.io '* ]]; then
    if ((!split_cli)) || [[ " $* " == *' docker-cli '* ]]; then cli=1; fi
   fi
   fi
  }
  start_new_docker(){ echo start >>"$work/actions"; daemon=1; }
  ensure_dependencies
 ) >"$work/output" 2>&1 || rc=$?
 # Assert decisions even if a command unexpectedly returned success.
 case "$want" in
  ok) [[ $rc == 0 ]] || { cat "$work/output"; exit 1; };;
  fail) [[ $rc != 0 ]] || { cat "$work/output"; exit 1; };;
 esac
 case "$name" in
  complete|unavailable|partial|unsupported|remove_missing|remove_ok) test ! -e "$work/actions";;
  clean) grep -q 'install .*curl .*util-linux .*iproute2 .*ca-certificates .*docker.io' "$work/actions"; grep -qx start "$work/actions";;
  split) grep -q 'install .*docker.io docker-cli' "$work/actions"; grep -qx start "$work/actions";;
  utility) grep -q 'install .*iproute2' "$work/actions"; ! grep -Eq 'docker.io|^start$' "$work/actions";;
  apt_failure) grep -q 'update' "$work/actions"; ! grep -q 'install' "$work/actions";;
 esac
 rm -f "$work/actions" "$work/output"; rmdir "$work"
 printf 'PASS %s\n' "$name"
}
run_case complete ok
run_case clean ok
run_case split ok
run_case utility ok
run_case unavailable fail
run_case partial fail
run_case unsupported fail
run_case apt_failure fail
run_case remove_missing fail
run_case remove_ok ok
echo 'PASS: dependency decisions (mock package manager and daemon)'
