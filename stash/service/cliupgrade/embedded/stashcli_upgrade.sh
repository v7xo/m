#!/usr/bin/env zsh

# this script is part of Stash CLI (https://github.com/v7xo).
# DO NOT MODIFY IT.
# ------------------------------------------------

if ! source "./gocl_toolinst_prereq.sh"; then
    echo "failed to sourcing './gocl_toolinst_prereq.sh'" 1>&2

    exit 1
fi

msg_info "install '${COLOR_WHITE}${INST_TOOL_NAME_ID} (version ${COLOR_YELLOW}${INST_TOOL_VERSION_SPEC}${COLOR_WHITE})${COLOR_NONE}' ..."

if ! toolinst_prereq; then
    msg_err "install '${COLOR_WHITE}${INST_TOOL_NAME_ID} (version ${COLOR_YELLOW}${INST_TOOL_VERSION_SPEC}${COLOR_WHITE})${COLOR_NONE}' ${OP_FAIL}"

    exit 1
fi

TOOL_BINARY_NAME="stashcli"

if [[ -r "${INST_CACHE_DIR}/${TOOL_BINARY_NAME}" ]] &&
    [[ ! "${INST_NO_CACHE:-}" =~ '^1|true|TRUE|yes|YES$' ]] &&
    [[ ! "${INST_TOOL_VERSION_SPEC}" =~ '^latest|LATEST$' ]]; then
    msg_info "'${TOOL_BINARY_NAME}' already downloaded (exists in cache '${INST_CACHE_DIR}')"
else
    GOBIN="${INST_CACHE_DIR}"
    export GOBIN

    if ! go \
        install \
        "rn.m.vo7.io/vo7io/m/stash/cmd/${TOOL_BINARY_NAME}@${INST_TOOL_VERSION_SPEC}"; then
        msg_err "failed to download '${TOOL_BINARY_NAME}'"
        msg_err "install '${COLOR_WHITE}${INST_TOOL_NAME_ID} (version ${COLOR_YELLOW}${INST_TOOL_VERSION_SPEC}${COLOR_WHITE})${COLOR_NONE}' ${OP_FAIL}"

        exit 1
    fi

    unset GOBIN

    msg_info "succeeded to download '${TOOL_BINARY_NAME}' (cache '${INST_CACHE_DIR}')"
fi

if ! cp \
    -a \
    -f \
    "${INST_CACHE_DIR}/${TOOL_BINARY_NAME}" \
    "${INST_TARGET_BIN_DIR}/"; then
    msg_err "failed to copy '${INST_CACHE_DIR}/${TOOL_BINARY_NAME}' -> '${INST_TARGET_BIN_DIR}/'"
    msg_err "install '${COLOR_WHITE}${INST_TOOL_NAME_ID} (version ${COLOR_YELLOW}${INST_TOOL_VERSION_SPEC}${COLOR_WHITE})${COLOR_NONE}' ${OP_FAIL}"

    exit 1
else
    msg_info "succeeded to copy '${INST_CACHE_DIR}/${TOOL_BINARY_NAME}' -> '${INST_TARGET_BIN_DIR}/'"
fi

if [[ -d "${HOME}/go/bin" ]] && [[ ! "${HOME}/go/bin" = "${INST_TARGET_BIN_DIR}" ]]; then
    if ! cp \
        -a \
        -f \
        "${INST_CACHE_DIR}/${TOOL_BINARY_NAME}" \
        "${HOME}/go/bin/"; then
        msg_warn "failed to copy '${INST_CACHE_DIR}/${TOOL_BINARY_NAME}' -> '${HOME}/go/bin/'"
    else
        msg_info "succeeded to copy '${INST_CACHE_DIR}/${TOOL_BINARY_NAME}' -> '${HOME}/go/bin/'"
    fi
fi

msg_info "install '${COLOR_WHITE}${INST_TOOL_NAME_ID} (version ${COLOR_YELLOW}${INST_TOOL_VERSION_SPEC}${COLOR_WHITE})${COLOR_NONE}' ${OP_OK}"

exit 0
