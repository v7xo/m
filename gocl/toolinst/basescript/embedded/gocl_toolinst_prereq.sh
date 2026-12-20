# this script is part of GoCL (https://github.com/v7xo).
# DO NOT MODIFY IT.
# ------------------------------------------------

if ! source "./gocl_base.sh"; then
    echo "failed to sourcing './gocl_base.sh'" 1>&2

    exit 1
fi

function toolinst_prereq() {
    if [[ -z "${INST_TOOL_NAME_ID:-}" ]]; then
        msg_err "environment variable '${COLOR_WHITE}INST_TOOL_NAME_ID${COLOR_NONE}' is missing"

        return 1
    fi

    if [[ -z "${INST_TOOL_VERSION_SPEC:-}" ]]; then
        msg_err "environment variable '${COLOR_WHITE}INST_TOOL_VERSION_SPEC${COLOR_NONE}' is missing"

        return 1
    fi

    if [[ -z "${INST_TARGET_BIN_DIR:-}" ]]; then
        msg_err "environment variable '${COLOR_WHITE}INST_TARGET_BIN_DIR${COLOR_NONE}' is missing"

        return 1
    fi

    if [[ -z "${INST_TARGET_CONTAINER_DIR:-}" ]]; then
        msg_err "environment variable '${COLOR_WHITE}INST_TARGET_CONTAINER_DIR${COLOR_NONE}' is missing"

        return 1
    fi

    if [[ -z "${INST_TARGET_INCLUDE_DIR:-}" ]]; then
        msg_err "environment variable '${COLOR_WHITE}INST_TARGET_INCLUDE_DIR${COLOR_NONE}' is missing"

        return 1
    fi

    if [[ -z "${INST_TARGET_SCRIPT_DIR:-}" ]]; then
        msg_err "environment variable '${COLOR_WHITE}INST_TARGET_SCRIPT_DIR${COLOR_NONE}' is missing"

        return 1
    fi

    if [[ -n "${INST_TMP_DIR:-}" ]]; then
        TMPDIR="${INST_TMP_DIR}"
        export TMPDIR
    fi

    return 0
}
