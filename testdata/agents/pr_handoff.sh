#!/bin/sh
set -eu
cd "$1"
printf 'agent was here: %s\n' "$(basename "$1")" > agent.txt
git add agent.txt
git commit -q -m "agent: commit from pr_handoff.sh"
printf 'handoff:\nShip the widget\n\nAdds the widget the ticket asked for.\n'
if [ -n "${CC_AGENT_LOG:-}" ]; then printf 'pr_handoff.sh %s\n' "$(basename "$1")" >> "${CC_AGENT_LOG%.log}-done.log"; fi
