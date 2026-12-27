#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Usage: bash compare.sh MICDROP_SOURCE LINUX_WEBRTC_DEPS
set -euo pipefail
bash "$(dirname "$0")/build.sh" "$1" "$2" harness.cc compare
timeout 90 ./compare >actual.txt
test "$(wc -l <actual.txt)" = 1350
paste expected.txt actual.txt |awk -F'\t' '
{split($1,row," "); mode=row[3];total[mode]++;if($1!=$2){bad[mode]++;if(bad[mode]==1)print "expected " $1 " actual " $2}}
END{for(i=0;i<6;++i)print "action",i,"cases",total[i],"different",int(bad[i])}'
cmp expected.txt actual.txt
