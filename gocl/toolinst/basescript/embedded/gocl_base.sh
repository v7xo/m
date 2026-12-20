# this script is part of GoCL (https://github.com/v7xo).
# DO NOT MODIFY IT.
# ------------------------------------------------

set -o errexit
set -o nounset
set -o pipefail

export COLOR_CYAN="${COLOR_CYAN:-\033[0;36m}"
export COLOR_GREEN="${COLOR_GREEN:-\033[0;32m}"
export COLOR_NONE="${COLOR_NONE:-\033[0m}"
export COLOR_ORANGE="${COLOR_ORANGE:-\033[38;5;208m}"
export COLOR_RED="${COLOR_RED:-\033[1;31m}"
export COLOR_WHITE_REGULAR="${COLOR_WHITE_REGULAR:-\033[0;37m}"
export COLOR_WHITE="${COLOR_WHITE:-\033[3;37m}"
export COLOR_YELLOW="${COLOR_YELLOW:-\033[0;33m}"

export COLOR_DEBUG="${COLOR_DEBUG:-\033[0;34m}"
export COLOR_ERR="${COLOR_ERR:-$COLOR_RED}"
export COLOR_WARN="${COLOR_WARN:-$COLOR_ORANGE}"

export COLOR_VALUE="${COLOR_VALUE:-$COLOR_WHITE}"
export COLOR_CMD="${COLOR_CMD:-$COLOR_YELLOW}"

export SPLITTER_COLOR="${SPLITTER_COLOR:-\033[38;5;63m}"
export SPLITTER="${SPLITTER:--~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~-~}"
export SPLITTER_SHORT="${SPLITTER_SHORT:---------}"

export OP_PROGRESS="${COLOR_WHITE}...${COLOR_NONE}"

export OP_FAIL="${OP_PROGRESS} ${COLOR_RED}FAIL${COLOR_NONE}"
export OP_OK="${OP_PROGRESS} ${COLOR_GREEN}OK${COLOR_NONE}"
export OP_UNKNOWN="${OP_PROGRESS} ${COLOR_RED}UNKNOWN${COLOR_NONE}"
export OP_WARN="${OP_PROGRESS} ${COLOR_ORANGE}WARN${COLOR_NONE}"

export MSG_VERBOSITY='info'

function msg_err() {
    echo -e "${COLOR_ERR}[${COLOR_WHITE_REGULAR}${COLOR_NONE}${COLOR_ERR} $(date +'%H:%M:%S %d.%m')] ERR:${COLOR_NONE} $*" >&2
    if [ "$(echo "$*" | wc -l)" -gt 1 ]; then
        echo -e "${COLOR_ERR}${SPLITTER_SHORT}${COLOR_NONE}" >&2
    fi

    return 0
}

function msg_warn() {
    if [[ ! "$MSG_VERBOSITY" =~ '(warn|info|debug)' ]]; then
        return 0
    fi

    echo -e "${COLOR_WARN}[${COLOR_WHITE_REGULAR}${COLOR_NONE}${COLOR_WARN} $(date +'%H:%M:%S %d.%m')] WRN:${COLOR_NONE} $*" >&2
    if [ "$(echo "$*" | wc -l)" -gt 1 ]; then
        echo -e "${COLOR_WARN}${SPLITTER_SHORT}${COLOR_NONE}" >&2
    fi

    return 0
}

function msg_info() {
    if [[ ! "$MSG_VERBOSITY" =~ '(info|debug)' ]]; then
        return 0
    fi

    echo -e "${COLOR_CYAN}[${COLOR_WHITE_REGULAR}${COLOR_NONE}${COLOR_CYAN} $(date +'%H:%M:%S %d.%m')] INF:${COLOR_NONE} $*" >&2
    if [ "$(echo "$*" | wc -l)" -gt 1 ]; then
        echo -e "${COLOR_CYAN}${SPLITTER_SHORT}${COLOR_NONE}" >&2
    fi

    return 0
}

function func_flag_parse() {
    set +o nounset

    # func expects variable 'func_flag_def' of associated array type where:
    # key - flag name
    # value - definition of flag; syntax: <is-bool>,<default-value>,<is-required>
    #   is-bool - 'y' or 'n'; indicates whether flag represents bool flag
    #   default-value - default value of flag
    #   is-required - 'y' or 'n'; indicates whether flag is required
    local all_specified_flags="$@"
    local flag_def_bool=''
    local flag_def_default=''
    local flag_def=''
    local flag_name_hyphen=''
    local flag_name_original=''
    local flag_name_underscore=''
    local flag_name=''
    local flag_value=''

    local -A func_flag_def_underscore
    for flag_name in $(eval 'echo ${(Qk)func_flag_def}'); do
        flag_name_underscore="$(echo -n "$flag_name" | tr '-' '_')"
        func_flag_def_underscore[$flag_name_underscore]="$func_flag_def[$flag_name]"
    done

    flag_name_original=''
    flag_name_underscore=''

    # read/parse func params
    #
    while [ ! $# -eq 0 ]; do
        case $1 in
        --?*)
            if [ -n "$flag_name_underscore" ]; then
                # at this point the current flag name must be empty (see code below).
                #
                msg_err "unexpected flag name '${COLOR_VALUE}${1:2}${COLOR_NONE}' wherein value of flag '${COLOR_VALUE}${flag_name_original}${COLOR_NONE}' expected; flags: '${COLOR_YELLOW}${all_specified_flags}${COLOR_NONE}'"

                set -o nounset
                return 1
            fi

            flag_name_original="${1:2}"
            flag_name_underscore="$(echo -n "$flag_name_original" | tr '-' '_')"
            flag_def="$func_flag_def_underscore[$flag_name_underscore]"

            if [ -z "$flag_def" ]; then
                # current flag name is unknown - not defined.
                #
                msg_err "unknown func flag '${COLOR_VALUE}${flag_name_original}${COLOR_NONE}'; func flags: '${COLOR_YELLOW}${all_specified_flags}${COLOR_NONE}'"

                set -o nounset
                return 1
            fi

            if [ "$(echo -n "$flag_def" | cut -d, -f1)" = "y" ]; then
                # current flag is bool flag.
                #
                if [[ $# -eq 1 ]] ||
                    [[ "$2" =~ "^--" ]]; then
                    func_flag_value[$flag_name_underscore]="y"

                    flag_name_underscore=''
                    shift 1
                    continue
                elif [[ "$2" =~ "^(y|yes|1|t|true)$" ]]; then
                    func_flag_value[$flag_name_underscore]="y"

                    flag_name_underscore=''
                    shift 2
                    continue
                elif [[ "$2" =~ "^(n|no|0|f|false)$" ]]; then
                    func_flag_value[$flag_name_underscore]="n"

                    flag_name_underscore=''
                    shift 2
                    continue
                fi

                # invalid value of bool flag.
                #
                msg_err "invalid value '${COLOR_VALUE}${2}${COLOR_NONE}' of bool flag '${COLOR_VALUE}${flag_name_original}${COLOR_NONE}'; func flags: '${COLOR_YELLOW}${all_specified_flags}${COLOR_NONE}'"

                set -o nounset
                return 1
            fi

            if [ $# -ge 2 ]; then
                shift 1
                continue
            fi
            # no expected flag value - message about it and return.
            #
            msg_err "value of func flag '${COLOR_VALUE}${flag_name_original}${COLOR_NONE}' expected; func flags: '${COLOR_YELLOW}${all_specified_flags}${COLOR_NONE}'"

            set -o nounset
            return 1
            ;;
        --)
            shift 1
            break
            ;;
        *)
            if [ -n "$flag_name_underscore" ]; then
                func_flag_value[$flag_name_underscore]="$1"

                flag_name_underscore=''
                shift 1
                continue
            fi

            msg_err "unable to parse func flags; unknown term '${COLOR_VALUE}$1${COLOR_NONE}'; func flags: '${COLOR_YELLOW}${all_specified_flags}${COLOR_NONE}'"

            set -o nounset
            return 1
            ;;
        esac
    done

    for flag_name_underscore in $(eval 'echo ${(Qk)func_flag_def_underscore}'); do
        flag_name_hyphen="$(echo "$flag_name_underscore" | tr '_' '-')"
        flag_value="$func_flag_value[$flag_name_underscore]"

        if [ -z "$flag_value" ]; then
            if [ "$(echo $func_flag_def_underscore[$flag_name_underscore] | cut -d , -f 3)" = "y" ]; then
                msg_err "missing func flag '${COLOR_VALUE}$flag_name_hyphen${COLOR_NONE}'; func flags: '${COLOR_YELLOW}${all_specified_flags}${COLOR_NONE}'"

                set -o nounset
                return 1
            fi

            flag_value="$(echo $func_flag_def_underscore[$flag_name_underscore] | cut -d , -f 2)"

            func_flag_value[$flag_name_underscore]="$flag_value"
        fi

        func_flag_value[$flag_name_hyphen]="$flag_value"
    done

    set -o nounset
    return 0
}

function func_flag_parse_test() {
    local -A func_flag_def
    local -A func_flag_value

    # <bool>,<default-value>,<required>
    #
    func_flag_def[flag1]="n,,y"
    func_flag_def[flag2]="y,n,n"
    func_flag_def[flag3]="n,flag3-default-value,n"
    func_flag_def[flag4]="n,,y"
    func_flag_def[flag5]="y,y,n"
    func_flag_def[flag6_special]="y,y,n"

    if ! func_flag_parse --flag4 flag4-value --flag1 'flag1-value' --flag2; then
        msg_err "func flag test failed (see msgs above)"

        return 1
    fi

    msg_info "func flag test passed; flags: ${COLOR_VALUE}$(eval 'echo ${(Qkv)func_flag_value}')${COLOR_NONE}"

    return 0
}

function os_machine() {
    local x86_format=''
    local arm_format='arm64'

    # {{{ read/parse params.
    #
    while [[ ! $# -eq 0 ]]; do
        case $1 in
        --amd)
            if [[ -n "$x86_format" ]]; then
                msg_err "either '${COLOR_WHITE}--amd${COLOR_NONE}' or '${COLOR_WHITE}--x64${COLOR_NONE}' or '${COLOR_WHITE}--x86${COLOR_NONE}' flag should be only specified"

                return 1
            fi
            x86_format='amd64'
            ;;
        --x64)
            if [[ -n "$x86_format" ]]; then
                msg_err "either '${COLOR_WHITE}--amd${COLOR_NONE}' or '${COLOR_WHITE}--x64${COLOR_NONE}' or '${COLOR_WHITE}--x86${COLOR_NONE}' flag should be only specified"

                return 1
            fi
            x86_format='x64'
            ;;
        --x86)
            if [[ -n "$x86_format" ]]; then
                msg_err "either '${COLOR_WHITE}--amd${COLOR_NONE}' or '${COLOR_WHITE}--x64${COLOR_NONE}' or '${COLOR_WHITE}--x86${COLOR_NONE}' flag should be only specified"

                return 1
            fi
            x86_format='x86_64'
            ;;
        --aarch)
            arm_format='aarch_64'
            ;;
        --)
            shift
            break
            ;;
        -*)
            msg_err "unknown flag '${COLOR_WHITE}$1${COLOR_NONE}'"

            return 1
            ;;
        *)
            break
            ;;
        esac
        shift
    done
    # }}}

    if [ -z "$x86_format" ]; then
        msg_err "either '${COLOR_WHITE}--amd${COLOR_NONE}' or '${COLOR_WHITE}--x64${COLOR_NONE}' or '${COLOR_WHITE}--x86${COLOR_NONE}' flag must be specified"

        return 1
    fi

    local machine=''
    if ! machine="$(uname -m)"; then
        msg_err "failed to get machine architecture (see msgs above)"

        return 1
    fi

    case "$machine" in
    arm64)
        echo "$arm_format"
        ;;
    x86_64)
        echo "$x86_format"
        ;;
    x64)
        echo "$x86_format"
        ;;
    amd64)
        echo "$x86_format"
        ;;
    *)
        msg_err "it seems that current machine architecture '${COLOR_WHITE}$machine${COLOR_NONE}' is not x64-compatible"

        return 1
        ;;
    esac

    return 0
}

function os_kernel() {
    local osx_format=''
    local linux_format='Linux'
    local lower_case='n'

    # {{{ read/parse params.
    #
    while [[ ! $# -eq 0 ]]; do
        case $1 in
        --osx)
            if [[ -n "$osx_format" ]]; then
                msg_err "either '${COLOR_WHITE}--osx${COLOR_NONE}' or '${COLOR_WHITE}--darwin${COLOR_NONE}' flag should be only specified"

                return 1
            fi
            osx_format='osx'
            ;;
        --darwin)
            if [[ -n "$osx_format" ]]; then
                msg_err "either '${COLOR_WHITE}--osx${COLOR_NONE}' or '${COLOR_WHITE}--darwin${COLOR_NONE}' flag should be only specified"

                return 1
            fi
            osx_format='Darwin'
            ;;
        --lower-case)
            lower_case='y'
            ;;
        --)
            shift
            break
            ;;
        -*)
            msg_err "unknown flag '${COLOR_WHITE}$1${COLOR_NONE}'"

            return 1
            ;;
        *)
            break
            ;;
        esac
        shift
    done
    # }}}

    if [[ -z "$osx_format" ]]; then
        msg_err "either '${COLOR_WHITE}--osx${COLOR_NONE}' or '${COLOR_WHITE}--darwin${COLOR_NONE}' flag must be specified"

        return 1
    fi

    local kernel=''
    if ! kernel="$(uname -s)"; then
        msg_err "failed to get kernel name (see msgs above)"

        return 1
    fi

    local result=''

    case "$kernel" in
    Darwin)
        result="$osx_format"
        ;;
    Linux)
        result="$linux_format"
        ;;
    *)
        msg_err "unknown kernel name '${COLOR_WHITE}$kernel${COLOR_NONE}'"

        return 1
        ;;
    esac

    if [[ "$lower_case" = "y" ]]; then
        echo "$(echo "$result" | tr '[:upper:]' '[:lower:]')"
    else
        echo "$result"
    fi

    return 0
}
