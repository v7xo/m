#!/usr/bin/env zsh

# this script is part of GoCL (https://github.com/v7xo).
# DO NOT MODIFY IT.
# ------------------------------------------------

if ! source "./gocl_toolinst_prereq.sh"; then
    echo "failed to sourcing './gocl_toolinst_prereq.sh'" 1>&2

    exit 1
fi

msg_info "install '${COLOR_WHITE}${INST_TOOL_NAME_ID} (v${INST_TOOL_VERSION_SPEC})${COLOR_NONE}' ..."

if ! toolinst_prereq; then
    exit 1
fi

msg_info "simulation ..."

printf "OK|$INST_TOOL_NAME_ID|$INST_TOOL_VERSION_SPEC"

exit 0
